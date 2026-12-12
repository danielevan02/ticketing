<script lang="ts">
	import PriorityIndicator from '#lib/components/ticket/PriorityIndicator.svelte';
	import StatusBadge from '#lib/components/ticket/StatusBadge.svelte';
	import TypeTag from '#lib/components/ticket/TypeTag.svelte';
	import Button from '#lib/components/ui/Button.svelte';
	import UserChip from '#lib/components/ui/UserChip.svelte';
	import { formatDateTime, formatRelativeTime, formatTicketCode } from '#lib/format.ts';
	import type { Ticket } from '#lib/types.ts';
	import { resolve } from '$app/paths';
	import { Ellipsis } from '@lucide/svelte';

	type Props = {
		tickets: Ticket[];
	};

	let { tickets }: Props = $props();

	const TABLE_HEADERS: { label: string; class?: string }[] = [
		{ label: 'Ticket' },
		{ label: 'Status', class: 'w-32' },
		{ label: 'Priority', class: 'w-28' },
		{ label: 'Assignee', class: 'hidden w-40 md:table-cell' },
		{ label: 'Reporter', class: 'hidden w-40 md:table-cell' },
		{ label: 'Updated', class: 'hidden w-32 md:table-cell' },
		{ label: '', class: 'w-20' }
	];

	const DATA_STYLE = 'px-3.5 py-3 align-middle border-b border-border group-last:border-b-0';
</script>

<div class="overflow-hidden rounded-xl bg-surface shadow-xs">
	<div class="overflow-x-auto">
		<table class="w-full table-fixed border-separate border-spacing-0">
			<thead>
				<tr>
					{#each TABLE_HEADERS as header (header.label)}
						<th
							class={[
								'border-b border-border bg-surface-2 px-3.5 py-2.5 text-left font-mono text-[11px] font-medium tracking-wider whitespace-nowrap text-text-3 uppercase',
								header.class
							]}
						>
							{header.label}
						</th>
					{/each}
				</tr>
			</thead>
			<tbody>
				{#each tickets as ticket (ticket.id)}
					<tr class="group transition-colors hover:bg-surface-2">
						<td class={DATA_STYLE}>
							<div class="flex min-w-0 flex-col gap-1">
								<a
									href={resolve(`/tickets/[id]`, { id: String(ticket.id) })}
									class="block truncate text-sm font-semibold text-text hover:text-accent"
								>
									{ticket.title}
								</a>

								<div class="flex items-center gap-2 font-mono text-xs text-text-3">
									<span>{formatTicketCode(ticket.id)}</span>
									<TypeTag type={ticket.type} />
								</div>
							</div>
						</td>

						<td class={DATA_STYLE}>
							<StatusBadge status={ticket.status} />
						</td>
						<td class={DATA_STYLE}>
							<PriorityIndicator priority={ticket.priority} />
						</td>
						<td class={[DATA_STYLE, 'hidden md:table-cell']}>
							<UserChip name={ticket.assignee} class="max-w-full" />
						</td>
						<td class={[DATA_STYLE, 'hidden md:table-cell']}>
							<UserChip name={ticket.reporter} class="max-w-full" />
						</td>
						<td class={[DATA_STYLE, 'hidden md:table-cell']}>
							<span
								class="text-xs whitespace-nowrap text-text-3"
								title={formatDateTime(ticket.updatedAt)}
							>
								{formatRelativeTime(ticket.updatedAt)}
							</span>
						</td>
						<td class={DATA_STYLE}>
							<Button
								class="opacity-0 transition-opacity group-hover:opacity-100 focus-visible:opacity-100"
								aria-label="Ticket actions"
								icon={Ellipsis}
								variant="ghost"
							/>
						</td>
					</tr>
				{:else}
					<tr>
						<td colspan={TABLE_HEADERS.length} class="px-3.5 py-10 text-center text-sm text-text-3">
							No tickets found.
						</td>
					</tr>
				{/each}
			</tbody>
		</table>
	</div>
</div>
