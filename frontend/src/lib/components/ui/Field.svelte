<script lang="ts">
	import { CircleAlert } from '@lucide/svelte';
	import type { Snippet } from 'svelte';

	type Props = {
		label: string;
		forId?: string;
		isRequired?: boolean;
		isOptional?: boolean;
		hint?: string;
		counter?: string;
		error?: string;
		class?: string;
		children: Snippet;
	};

	let {
		label,
		forId,
		isRequired = false,
		isOptional = false,
		hint,
		counter,
		error,
		class: className,
		children
	}: Props = $props();

	const LABEL_CLASS = 'flex items-center gap-1.5 text-[13px] font-semibold text-text';
</script>

{#snippet labelContent()}
	<span>{label}</span>
	{#if isRequired}
		<span class="text-accent" aria-hidden="true">*</span>
	{:else if isOptional}
		<span class="ml-auto text-xs font-normal text-text-3">optional</span>
	{/if}
{/snippet}

<div class={['flex w-full min-w-0 flex-col gap-1.5', className]}>
	{#if forId}
		<label for={forId} class={LABEL_CLASS}>{@render labelContent()}</label>
	{:else}
		<span class={LABEL_CLASS}>{@render labelContent()}</span>
	{/if}

	{@render children()}

	{#if error}
		<p class="flex items-center gap-1.5 text-xs text-danger" role="alert">
			<CircleAlert class="size-3.5 shrink-0" />
			<span>{error}</span>
		</p>
	{:else if hint || counter}
		<div class="flex items-center justify-between gap-2 text-xs text-text-3">
			<span>{hint ?? ''}</span>
			{#if counter}
				<span class="font-mono">{counter}</span>
			{/if}
		</div>
	{/if}
</div>
