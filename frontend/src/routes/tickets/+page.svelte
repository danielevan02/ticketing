<script lang="ts">
	import type { Component } from 'svelte';
	import { Kanban, List } from '@lucide/svelte';
	import type { PageProps } from './$types';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import type { TicketStatus, TicketView } from '#lib/types.ts';
	import { updateSearch } from '#lib/url.ts';
	import {
		TICKET_PRIORITY_OPTIONS,
		TICKET_STATUS_OPTIONS,
		TICKET_TYPE_OPTIONS
	} from '#lib/constants.ts';
	import FilterDropdown from '#lib/components/ui/FilterDropdown.svelte';

	type ViewOption = {
		value: TicketView;
		label: string;
		icon: Component<{ class?: string }>;
	};

	const VIEW_OPTIONS: ViewOption[] = [
		{ value: 'list', label: 'List', icon: List },
		{ value: 'board', label: 'Board', icon: Kanban }
	];

	let { data }: PageProps = $props();

	let title = $derived(data.view === 'board' ? 'Board' : 'All Tickets');

	/** "All" (no status) first, then one tab per status. */
	const STATUS_FILTERS: { value: TicketStatus | null; label: string }[] = [
		{ value: null, label: 'All' },
		...TICKET_STATUS_OPTIONS
	];

	/** Same URL with another view; filters are kept, and "list" (the default) is left out. */
	function getViewSearch(view: TicketView) {
		return updateSearch(page.url.search, { view: view === 'list' ? null : view });
	}
</script>

<svelte:head>
	<title>{title} • DevTicketing</title>
</svelte:head>

<div class="flex flex-col">
	<div class="mb-5.5 flex items-center justify-between">
		<h1 class="font-mono text-3xl font-semibold">{title}</h1>

		<nav
			aria-label="Ticket view"
			class="inline-flex h-9 rounded-md border border-border bg-surface p-0.75"
		>
			{#each VIEW_OPTIONS as option (option.value)}
				{@const isActive = data.view === option.value}
				<a
					href={resolve(`/tickets${getViewSearch(option.value)}`)}
					aria-current={isActive ? 'page' : undefined}
					class={[
						'inline-flex items-center gap-1.5 rounded px-2.5 py-1 text-xs font-semibold transition-colors',
						isActive ? 'bg-sunken text-text' : 'text-text-2 hover:text-text'
					]}
				>
					<option.icon class="size-3.5 shrink-0" />
					{option.label}
				</a>
			{/each}
		</nav>
	</div>

	{#if data.view === 'board'}
		<!-- TODO: <TicketBoard tickets={data.tickets} /> -->
		<p class="text-text-2">Kanban board is not built yet.</p>
	{:else}
		<div class="mb-4 flex items-center justify-between">
			<nav aria-label="Filter by status" class="flex gap-1">
				{#each STATUS_FILTERS as filter (filter.value ?? 'all')}
					{@const isActive = (data.filters.status ?? null) === filter.value}
					{@const count = filter.value ? data.counts[filter.value] : data.counts.all}
					<a
						href={resolve(`/tickets${updateSearch(page.url.search, { status: filter.value })}`)}
						aria-current={isActive ? 'page' : undefined}
						class={[
							'inline-flex h-7.5 items-center gap-1.5 rounded-full border px-2.75 text-xs font-semibold transition-colors',
							isActive
								? 'border-text bg-text text-surface'
								: 'border-border bg-surface text-text-2 hover:bg-sunken hover:text-text'
						]}
					>
						{filter.label}
						<span class="tabular-nums opacity-60">{count}</span>
					</a>
				{/each}
			</nav>

			<div class="flex items-center gap-2.5">
				<FilterDropdown
					name="type"
					options={TICKET_TYPE_OPTIONS}
					placeholder="All types"
					value={data.filters.type}
				/>
				<FilterDropdown
					name="priority"
					options={TICKET_PRIORITY_OPTIONS}
					placeholder="All priorities"
					value={data.filters.priority}
				/>
			</div>
		</div>

		<!-- TODO: <TicketList tickets={data.tickets} /> -->
		<p class="text-text-2">{data.tickets.length} tickets</p>
	{/if}
</div>
