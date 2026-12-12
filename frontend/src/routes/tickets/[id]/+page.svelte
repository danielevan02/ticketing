<script lang="ts">
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import { formatTicketCode } from '#lib/format.ts';

	let ticketCode = $derived(formatTicketCode(page.params.id ?? ''));
</script>

<svelte:head>
	<title>{ticketCode} • DevTicketing</title>
</svelte:head>

<div class="flex flex-col gap-2">
	<h1 class="font-mono text-2xl font-semibold">{ticketCode}</h1>
	<p class="text-sm text-text-2">Ticket detail page is not built yet.</p>
	<a href={resolve('/tickets')} class="text-sm font-medium text-accent hover:underline">
		Back to All Tickets
	</a>
</div>
