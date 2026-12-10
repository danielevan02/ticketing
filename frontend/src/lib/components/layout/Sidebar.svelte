<script lang="ts">
	import { onMount, type Component } from 'svelte';
	import { fade } from 'svelte/transition';
	import { Kanban, LayoutGrid, List, Moon, Sun, Ticket, X } from '@lucide/svelte';
	import { afterNavigate } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import Button from '#lib/components/ui/Button.svelte';
	import { TICKET_STATUS_OPTIONS } from '#lib/constants.ts';
	import { applyTheme, getCurrentTheme, type Theme } from '#lib/theme.ts';
	import type { TicketCounts, TicketStatus } from '#lib/types.ts';
	import type { RouteIdWithSearchOrHash } from '$app/types';

	type Props = {
		counts?: TicketCounts;
		isOpen?: boolean;
		isApiHealth?: boolean;
	};

	type NavItem = {
		label: string;
		path: RouteIdWithSearchOrHash;
		isActive: boolean;
		icon?: Component<{ class?: string }>;
		dotClass?: string;
		count?: number;
	};

	type NavSection = {
		title: string;
		items: NavItem[];
	};

	const STATUS_DOT_CLASSES: Record<TicketStatus, string> = {
		open: 'text-(--st-open) bg-current ring-[2.5px] ring-current/20',
		in_progress: 'text-(--st-progress) bg-current ring-[2.5px] ring-current/20',
		in_review: 'text-(--st-review) bg-current ring-[2.5px] ring-current/20',
		done: 'text-(--st-done) bg-current'
	};

	let {
		counts = { all: 0, open: 0, in_progress: 0, in_review: 0, done: 0 },
		isOpen = $bindable(false),
		isApiHealth = false
	}: Props = $props();

	let theme = $state<Theme>('light');

	onMount(() => {
		theme = getCurrentTheme();
	});

	afterNavigate(() => {
		isOpen = false;
	});

	function handleToggleTheme() {
		theme = theme === 'dark' ? 'light' : 'dark';
		applyTheme(theme);
	}

	// Match on route id, not pathname: resolve() returns relative paths during SSR.
	let routeId = $derived(page.route.id);
	let statusParam = $derived(page.url.searchParams.get('status'));
	let isTicketsPage = $derived(routeId === '/tickets');
	let isBoardView = $derived(isTicketsPage && page.url.searchParams.get('view') === 'board');
	let isListView = $derived(isTicketsPage && !isBoardView);

	let menuSections: NavSection[] = $derived([
		{
			title: 'Workspace',
			items: [
				{
					label: 'Overview',
					path: '/',
					isActive: routeId === '/',
					icon: LayoutGrid
				},
				{
					label: 'All Tickets',
					path: '/tickets',
					isActive: isListView && !statusParam,
					icon: List,
					count: counts.all
				},
				{
					label: 'Board',
					path: '/tickets?view=board',
					isActive: isBoardView,
					icon: Kanban
				}
			]
		},
		{
			title: 'Status',
			items: TICKET_STATUS_OPTIONS.map((option) => ({
				label: option.label,
				path: `/tickets?status=${option.value}` as const,
				isActive: isListView && statusParam === option.value,
				dotClass: STATUS_DOT_CLASSES[option.value],
				count: counts[option.value]
			}))
		}
	]);
</script>

{#if isOpen}
	<div
		transition:fade={{ duration: 200 }}
		onclick={() => (isOpen = false)}
		aria-hidden="true"
		class="fixed inset-0 z-40 bg-black/40 backdrop-blur-[3px] lg:hidden"
	></div>
{/if}

<aside
	class={[
		'fixed z-50 flex min-h-dvh w-62 flex-col gap-2 border-r border-border bg-surface-2 px-4.5 py-4 transition-transform lg:sticky lg:top-0 lg:translate-x-0',
		isOpen ? 'translate-x-0' : '-translate-x-62'
	]}
>
	<Button
		icon={X}
		variant="ghost"
		aria-label="Close menu"
		class="absolute top-1 right-1 lg:hidden"
		onclick={() => (isOpen = false)}
	/>

	<a href={resolve('/')} class="inline-flex items-center gap-2 px-2 pt-1 pb-4.5">
		<Ticket class="size-10 fill-accent stroke-surface-2" strokeWidth={1} aria-hidden="true" />
		<span class="font-mono text-xl font-extrabold tracking-tighter">
			Dev<span class="text-accent">Ticketing</span>
		</span>
	</a>

	<nav aria-label="Main">
		{#each menuSections as section (section.title)}
			{@render navSection(section)}
		{/each}
	</nav>

	<div class="mt-auto flex border-t border-dashed border-border-strong pt-3.5">
		<span
			class={[
				'inline-flex items-center gap-2 rounded-md border px-2.5 py-2',
				isApiHealth ? 'border-border bg-surface' : 'border-danger/30 bg-danger-soft/40'
			]}
		>
			<span class={['relative size-2 rounded-full', isApiHealth ? 'bg-success' : 'bg-danger']}>
				{#if isApiHealth}
					<span class="absolute size-2 animate-ping rounded-full bg-success/85"></span>
				{/if}
			</span>

			<span class="text-xs font-semibold">
				API
				<span class={['text-[11px] font-normal', isApiHealth ? 'text-text-2' : 'text-danger']}>
					{isApiHealth ? 'connected' : 'disconnected'}
				</span>
			</span>

			<span class="font-mono text-[11px] text-text-3">/health</span>
		</span>

		<Button
			class="ml-auto"
			icon={theme === 'dark' ? Sun : Moon}
			aria-label={theme === 'dark' ? 'Switch to light mode' : 'Switch to dark mode'}
			onclick={handleToggleTheme}
		/>
	</div>
</aside>

{#snippet navSection(section: NavSection)}
	<div class="mb-3.5 flex flex-col gap-0.5">
		<span class="px-2.5 pt-1.5 pb-1 font-mono text-xs text-text-3 uppercase">{section.title}</span>
		<ul class="flex flex-col gap-0.5">
			{#each section.items as item (item.path)}
				<li
					class={[
						'rounded-md transition-colors',
						item.isActive
							? 'bg-surface text-text shadow ring-1 ring-border'
							: 'text-text-2 hover:bg-sunken hover:text-text'
					]}
				>
					<a
						href={resolve(item.path)}
						aria-current={item.isActive ? 'page' : undefined}
						class="relative inline-flex w-full items-center gap-1.75 px-2.5 py-2 font-semibold"
					>
						{#if item.isActive}
							<span class="absolute inset-y-2 -left-4.5 w-0.75 rounded-r bg-accent"></span>
						{/if}
						{#if item.icon}
							<item.icon class="size-4 shrink-0" />
						{:else if item.dotClass}
							<span class={['size-1.75 shrink-0 rounded-full', item.dotClass]}></span>
						{/if}

						<span>{item.label}</span>

						{#if item.count !== undefined}
							<span class="ml-auto font-mono text-xs text-text-3">{item.count}</span>
						{/if}
					</a>
				</li>
			{/each}
		</ul>
	</div>
{/snippet}
