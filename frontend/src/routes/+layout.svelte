<script lang="ts">
	import './layout.css';
	import favicon from '#lib/assets/favicon.svg';
	import type { LayoutProps } from './$types';
	import Sidebar from '#lib/components/layout/Sidebar.svelte';
	import Topbar from '#lib/components/layout/Topbar.svelte';
	import TicketFormDrawer from '#lib/components/ticket/TicketFormDrawer.svelte';

	let { children, data }: LayoutProps = $props();

	let isSidebarOpen = $state(false);
	let isCreateFormOpen = $state(false);
</script>

<svelte:head>
	<link rel="icon" href={favicon} />
</svelte:head>

<div class="flex min-h-dvh">
	<Sidebar bind:isOpen={isSidebarOpen} counts={data.counts} isApiHealth={data.isApiHealth} />

	<div class="relative flex min-w-0 flex-1 flex-col">
		<Topbar
			onOpenSidebar={() => (isSidebarOpen = true)}
			onCreateTicket={() => (isCreateFormOpen = true)}
		/>
		<main class="mx-auto w-full max-w-7xl px-4 py-5 sm:p-7">
			{@render children()}
		</main>
	</div>
</div>

<TicketFormDrawer bind:isOpen={isCreateFormOpen} />
