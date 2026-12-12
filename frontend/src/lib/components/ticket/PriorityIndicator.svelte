<script lang="ts">
	import { TICKET_PRIORITY_OPTIONS } from '#lib/constants.ts';
	import type { TicketPriority } from '#lib/types.ts';

	type Props = {
		priority: TicketPriority;
		class?: string;
	};

	const BAR_HEIGHTS = ['h-1', 'h-[7px]', 'h-2.5', 'h-3'] as const;

	const PRIORITY_META: Record<
		TicketPriority,
		{ activeBars: number; barColor: string; textClass: string }
	> = {
		low: { activeBars: 1, barColor: 'bg-(--pr-low)', textClass: 'font-medium text-text-2' },
		medium: { activeBars: 2, barColor: 'bg-(--pr-medium)', textClass: 'font-medium text-text-2' },
		high: { activeBars: 3, barColor: 'bg-(--pr-high)', textClass: 'font-medium text-text-2' },
		urgent: {
			activeBars: 4,
			barColor: 'bg-(--pr-urgent)',
			textClass: 'font-semibold text-(--pr-urgent)'
		}
	};

	const PRIORITY_LABELS = Object.fromEntries(
		TICKET_PRIORITY_OPTIONS.map((option) => [option.value, option.label])
	) as Record<TicketPriority, string>;

	let { priority, class: className }: Props = $props();

	let meta = $derived(PRIORITY_META[priority]);
	let label = $derived(PRIORITY_LABELS[priority]);
</script>

<span
	class={[
		'inline-flex items-center gap-1.75 text-[12.5px] whitespace-nowrap',
		meta.textClass,
		className
	]}
>
	<span class="inline-flex h-3 items-end gap-0.5" aria-hidden="true">
		{#each BAR_HEIGHTS as heightClass, index (heightClass)}
			<span
				class={[
					'w-0.75 rounded-[1px]',
					heightClass,
					index < meta.activeBars ? meta.barColor : 'bg-border-strong'
				]}
			></span>
		{/each}
	</span>
	{label}
</span>
