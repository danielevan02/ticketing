<script lang="ts">
	import { ChevronRight, Menu, Plus, Search } from '@lucide/svelte';
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import Button from '#lib/components/ui/Button.svelte';
	import Kbd from '#lib/components/ui/Kbd.svelte';
	import { formatTicketCode } from '#lib/format.ts';
	import type { RouteIdWithSearchOrHash } from '$app/types';

	type Props = {
		onOpenSidebar: () => void;
		onCreateTicket: () => void;
	};

	type Breadcrumb = {
		parent: string;
		parentPath?: RouteIdWithSearchOrHash;
		current: string;
	};

	let { onOpenSidebar, onCreateTicket }: Props = $props();

	let searchInput: HTMLInputElement | undefined = $state();

	// Follows ?q= in the URL, but stays editable while the user types.
	let searchQuery = $derived(page.url.searchParams.get('q') ?? '');

	let breadcrumb: Breadcrumb = $derived.by(() => {
		// Widened to string: /tickets/[id] does not exist yet, so TS would narrow it to `never`.
		const routeId: string | null = page.route.id;

		if (routeId === '/') return { parent: 'Workspace', current: 'Overview' };
		if (routeId === '/tickets') return { parent: 'Workspace', current: 'All Tickets' };
		if (routeId === '/board') return { parent: 'Workspace', current: 'Board' };
		if (routeId?.startsWith('/tickets/')) {
			const ticketId = page.url.pathname.split('/').at(-1) ?? '';
			return { parent: 'All Tickets', parentPath: '/tickets', current: formatTicketCode(ticketId) };
		}
		return { parent: 'Workspace', current: 'DevTicketing' };
	});

	/** "/" focuses the search box, unless the user is already typing somewhere. */
	function handleWindowKeydown(event: KeyboardEvent) {
		if (event.key !== '/') return;

		const target = event.target as HTMLElement | null;
		const isTyping =
			target?.isContentEditable || ['INPUT', 'TEXTAREA', 'SELECT'].includes(target?.tagName ?? '');
		if (isTyping) return;

		event.preventDefault();
		searchInput?.focus();
	}

	function handleSearchSubmit(event: SubmitEvent) {
		event.preventDefault();

		const target = page.route.id === '/board' ? '/board' : '/tickets';
		const isSamePage = page.route.id === target;
		// One-off local builder, no reactivity needed.
		// eslint-disable-next-line svelte/prefer-svelte-reactivity
		const params = new URLSearchParams(isSamePage ? page.url.search : '');

		const query = searchQuery.trim();
		if (query) params.set('q', query);
		else params.delete('q');

		const qs = params.toString();
		void goto(resolve(qs ? (`${target}?${qs}` as const) : target));
	}
</script>

<svelte:window onkeydown={handleWindowKeydown} />

<header
	class="sticky top-0 z-20 flex items-center gap-3 border-b border-border bg-bg/85 px-4 py-3 backdrop-blur-md sm:px-7"
>
	<Button
		variant="ghost"
		size="sm"
		icon={Menu}
		aria-label="Open menu"
		class="lg:hidden"
		onclick={onOpenSidebar}
	/>

	<nav aria-label="Breadcrumb" class="flex min-w-0 items-center gap-1.5 text-[13px] text-text-3">
		{#if breadcrumb.parentPath}
			<a href={resolve(breadcrumb.parentPath)} class="transition-colors hover:text-text">
				{breadcrumb.parent}
			</a>
		{:else}
			<span>{breadcrumb.parent}</span>
		{/if}
		<ChevronRight class="size-3.5 shrink-0" aria-hidden="true" />
		<span class="truncate font-semibold text-text" aria-current="page">{breadcrumb.current}</span>
	</nav>

	<div class="ml-auto flex items-center gap-2">
		<form
			role="search"
			onsubmit={handleSearchSubmit}
			class="relative hidden w-65 items-center sm:flex"
		>
			<Search class="pointer-events-none absolute left-2.5 size-4 text-text-3" aria-hidden="true" />
			<input
				bind:this={searchInput}
				bind:value={searchQuery}
				type="search"
				aria-label="Search tickets"
				placeholder="Search tickets, IDs, or people…"
				class="h-8.5 w-full rounded-md border border-border bg-surface pr-8 pl-8 text-sm text-text shadow-xs transition-colors placeholder:text-text-3 hover:border-border-strong focus:border-accent focus:ring-2 focus:ring-accent/30 focus:outline-none"
			/>
			<Kbd class="pointer-events-none absolute right-2 bg-surface-2" aria-hidden="true">/</Kbd>
		</form>

		<Button variant="accent" icon={Plus} aria-label="New ticket" onclick={onCreateTicket}>
			<span class="hidden sm:inline">New ticket</span>
		</Button>
	</div>
</header>
