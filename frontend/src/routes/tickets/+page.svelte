<script lang="ts">
	import type { PageProps } from './$types';
	import { enhance } from '$app/forms';
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import type { TicketFilter } from '#lib/types.ts';

	let { data, form }: PageProps = $props();
	let isSubmitting = $state(false);

	
</script>

<svelte:head>
	<title>All Tickets • DevTicketing</title>
</svelte:head>

<div class="flex flex-col">
	<div >

	</div>
</div>