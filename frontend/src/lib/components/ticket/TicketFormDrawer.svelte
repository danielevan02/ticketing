<script lang="ts">
	import type { Component } from 'svelte';
	import { fade, fly } from 'svelte/transition';
	import { Bug, Palette, Sparkles, TrendingUp, X } from '@lucide/svelte';
	import { applyAction, enhance, type SubmitFunction } from '$app/forms';
	import { resolve } from '$app/paths';
	import Button from '#lib/components/ui/Button.svelte';
	import Field from '#lib/components/ui/Field.svelte';
	import Input from '#lib/components/ui/Input.svelte';
	import Kbd from '#lib/components/ui/Kbd.svelte';
	import Textarea from '#lib/components/ui/Textarea.svelte';
	import {
		TICKET_PRIORITY_OPTIONS,
		TICKET_TITLE_MAX_LENGTH,
		TICKET_TYPE_OPTIONS
	} from '#lib/constants.ts';
	import type { TicketPriority, TicketType } from '#lib/types.ts';

	type Props = {
		isOpen?: boolean;
	};

	type FormValues = {
		title: string;
		type: TicketType;
		priority: TicketPriority;
		description: string;
		reporter: string;
		assignee: string;
	};

	type FieldErrors = Partial<Record<keyof FormValues, string[]>>;

	const INITIAL_VALUES: FormValues = {
		title: '',
		type: 'bug',
		priority: 'medium',
		description: '',
		reporter: '',
		assignee: ''
	};

	const TYPE_META: Record<TicketType, { icon: Component<{ class?: string }>; colorClass: string }> =
		{
			bug: { icon: Bug, colorClass: 'text-(--ty-bug)' },
			ui_ux: { icon: Palette, colorClass: 'text-(--ty-ui_ux)' },
			feature: { icon: Sparkles, colorClass: 'text-(--ty-feature)' },
			improvement: { icon: TrendingUp, colorClass: 'text-(--ty-improvement)' }
		};

	const PRIORITY_BAR_HEIGHTS = ['h-1', 'h-[7px]', 'h-2.5', 'h-3'] as const;

	const PRIORITY_META: Record<
		TicketPriority,
		{ activeBars: number; barColor: string; textClass?: string }
	> = {
		low: { activeBars: 1, barColor: 'bg-(--pr-low)' },
		medium: { activeBars: 2, barColor: 'bg-(--pr-medium)' },
		high: { activeBars: 3, barColor: 'bg-(--pr-high)' },
		urgent: { activeBars: 4, barColor: 'bg-(--pr-urgent)', textClass: 'text-(--pr-urgent)' }
	};

	const OPTION_CARD_CLASS =
		'flex flex-col items-start gap-2 rounded-lg border border-border bg-surface px-3 py-2.5 text-[13px] font-semibold text-text transition-all peer-checked:border-accent peer-checked:bg-surface-2 peer-checked:ring-1 peer-checked:ring-accent peer-focus-visible:ring-3 peer-focus-visible:ring-accent/30 hover:border-border-strong';

	let { isOpen = $bindable(false) }: Props = $props();

	let values = $state<FormValues>({ ...INITIAL_VALUES });
	let fieldErrors = $state<FieldErrors>({});
	let formError = $state('');
	let isSubmitting = $state(false);
	let formEl: HTMLFormElement | undefined = $state();

	function closeDrawer() {
		isOpen = false;
		fieldErrors = {};
		formError = '';
	}

	function focusOnMount(node: HTMLElement) {
		node.focus({ preventScroll: true });
	}

	function handleWindowKeydown(event: KeyboardEvent) {
		if (!isOpen) return;

		if (event.key === 'Escape') {
			closeDrawer();
		} else if (event.key === 'Enter' && (event.metaKey || event.ctrlKey)) {
			event.preventDefault();
			formEl?.requestSubmit();
		}
	}

	const handleEnhance: SubmitFunction = () => {
		isSubmitting = true;
		fieldErrors = {};
		formError = '';

		return async ({ result, update }) => {
			isSubmitting = false;

			if (result.type === 'failure') {
				fieldErrors = (result.data?.fieldErrors as FieldErrors | undefined) ?? {};
				formError = (result.data?.error as string | undefined) ?? '';
			} else if (result.type === 'error') {
				formError = 'Something went wrong. Please try again.';
			} else if (result.type === 'success') {
				values = { ...INITIAL_VALUES };
				closeDrawer();
				await update();
			} else if (result.type === 'redirect') {
				closeDrawer();
				await applyAction(result);
			}
		};
	};
</script>

<svelte:window onkeydown={handleWindowKeydown} />

{#if isOpen}
	<div
		transition:fade={{ duration: 200 }}
		aria-hidden="true"
		class="fixed inset-0 z-50 bg-black/40 backdrop-blur-[3px]"
		onclick={closeDrawer}
	></div>

	<div
		role="dialog"
		aria-modal="true"
		aria-labelledby="ticket-form-title"
		transition:fly={{ x: '100%', duration: 250, opacity: 1 }}
		class="fixed inset-y-0 right-0 z-60 flex w-screen max-w-xl flex-col bg-surface"
	>
		<div class="flex items-center justify-between border-b border-border px-6 py-5 shadow">
			<h2 id="ticket-form-title" class="font-mono text-xl font-bold tracking-tighter">
				Create new ticket
			</h2>
			<Button icon={X} variant="ghost" aria-label="Close" onclick={closeDrawer} />
		</div>

		<form
			id="ticket-create-form"
			method="POST"
			action={resolve('/tickets?/create')}
			bind:this={formEl}
			use:enhance={handleEnhance}
			class="flex flex-1 flex-col gap-4.5 overflow-y-auto px-6 py-5.5"
		>
			{#if formError}
				<p
					role="alert"
					class="rounded-md border border-danger/30 bg-danger-soft px-3 py-2 text-xs text-danger"
				>
					{formError}
				</p>
			{/if}

			<Field
				label="Title"
				forId="f-title"
				isRequired
				hint="Concise & specific, 4-{TICKET_TITLE_MAX_LENGTH} characters"
				counter="{values.title.trim().length}/{TICKET_TITLE_MAX_LENGTH}"
				error={fieldErrors.title?.[0]}
			>
				<Input
					{@attach focusOnMount}
					bind:value={values.title}
					id="f-title"
					name="title"
					maxlength={TICKET_TITLE_MAX_LENGTH}
					placeholder="e.g. Checkout button not responding on Safari"
					hasError={!!fieldErrors.title}
				/>
			</Field>

			<Field label="Type" isRequired error={fieldErrors.type?.[0]}>
				<div role="radiogroup" aria-label="Type" class="grid grid-cols-2 gap-2 sm:grid-cols-4">
					{#each TICKET_TYPE_OPTIONS as option (option.value)}
						{@const meta = TYPE_META[option.value]}
						<label class="relative cursor-pointer">
							<input
								type="radio"
								name="type"
								value={option.value}
								bind:group={values.type}
								class="peer sr-only"
							/>
							<span class={OPTION_CARD_CLASS}>
								<meta.icon class="size-4 shrink-0 {meta.colorClass}" />
								<span>{option.label}</span>
							</span>
						</label>
					{/each}
				</div>
			</Field>

			<Field label="Priority" isRequired error={fieldErrors.priority?.[0]}>
				<div role="radiogroup" aria-label="Priority" class="grid grid-cols-2 gap-2 sm:grid-cols-4">
					{#each TICKET_PRIORITY_OPTIONS as option (option.value)}
						{@const meta = PRIORITY_META[option.value]}
						<label class="relative cursor-pointer">
							<input
								type="radio"
								name="priority"
								value={option.value}
								bind:group={values.priority}
								class="peer sr-only"
							/>
							<span class={OPTION_CARD_CLASS}>
								<span class="inline-flex h-3 items-end gap-0.5" aria-hidden="true">
									{#each PRIORITY_BAR_HEIGHTS as bar, index (bar)}
										<span
											class={[
												'w-0.75 rounded-[1px]',
												bar,
												index < meta.activeBars ? meta.barColor : 'bg-border-strong'
											]}
										></span>
									{/each}
								</span>
								<span class={meta.textClass}>{option.label}</span>
							</span>
						</label>
					{/each}
				</div>
			</Field>

			<Field
				label="Description"
				forId="f-description"
				hint="Min. 10 characters"
				counter="{values.description.trim().length} char"
				error={fieldErrors.description?.[0]}
			>
				<Textarea
					bind:value={values.description}
					id="f-description"
					name="description"
					placeholder="Steps to reproduce, expected result, actual result"
					hasError={!!fieldErrors.description}
				/>
			</Field>

			<div class="flex items-center gap-3.5">
				<Field
					label="Reporter"
					forId="f-reporter"
					isRequired
					hint="2-100 characters"
					error={fieldErrors.reporter?.[0]}
				>
					<Input
						bind:value={values.reporter}
						id="f-reporter"
						name="reporter"
						placeholder="Reporter name"
						hasError={!!fieldErrors.reporter}
					/>
				</Field>
				<Field
					label="Assignee"
					forId="f-assignee"
					isOptional
					hint="Leave blank if none"
					error={fieldErrors.assignee?.[0]}
				>
					<Input
						bind:value={values.assignee}
						id="f-assignee"
						name="assignee"
						hasError={!!fieldErrors.assignee}
					/>
				</Field>
			</div>
		</form>

		<div class="flex items-center gap-2 border-t border-border bg-surface-2 px-6 py-3.5">
			<span class="hidden items-center gap-1.5 text-xs text-text-3 sm:inline-flex">
				<Kbd class="bg-surface">Esc</Kbd>
				<span>close</span>
				<span aria-hidden="true">•</span>
				<Kbd class="bg-surface">⌘ Enter</Kbd>
				<span>save</span>
			</span>

			<div class="ml-auto flex items-center gap-2">
				<Button variant="secondary" onclick={closeDrawer}>Cancel</Button>
				<Button type="submit" form="ticket-create-form" variant="primary" isLoading={isSubmitting}>
					Create ticket
				</Button>
			</div>
		</div>
	</div>
{/if}
