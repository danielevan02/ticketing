<script lang="ts">
	import type { Component } from 'svelte';
	import { Kanban, List } from '@lucide/svelte';
	import type { PageProps } from './$types';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import type {  TicketView } from '#lib/types.ts';
	import { updateSearch } from '#lib/url.ts';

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

	/** Same URL with another view; filters are kept, and "list" (the default) is left out. */
	function getViewSearch(view: TicketView) {
		return updateSearch(page.url.search, { view: view === 'list' ? null : view });
	}
</script>

<svelte:head>
	<title>{title} • DevTicketing</title>
</svelte:head>

<div class="flex flex-col">
	<div class="flex items-center justify-between mb-5.5">
		<h1 class="font-mono text-3xl font-semibold">{title}</h1>

		<nav
			aria-label="Ticket view"
			class="inline-flex rounded-md border border-border bg-surface p-0.75 h-9"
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
		<!-- TODO: <TicketList tickets={data.tickets} /> -->
		<p class="text-text-2">List view is not built yet.</p>
	{/if}
</div>
