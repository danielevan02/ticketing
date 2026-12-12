<script lang="ts">
	import { TICKET_STATUS_OPTIONS } from '#lib/constants.ts';
	import type { TicketStatus } from '#lib/types.ts';

	type Props = {
		status: TicketStatus;
		class?: string;
	};

	const STATUS_CLASSES: Record<TicketStatus, { pill: string; dotRing: string }> = {
		open: {
			pill: 'text-(--st-open) bg-(--st-open-bg)',
			dotRing: 'ring-[2.5px] ring-current/22'
		},
		in_progress: {
			pill: 'text-(--st-progress) bg-(--st-progress-bg)',
			dotRing: 'ring-[2.5px] ring-current/22'
		},
		in_review: {
			pill: 'text-(--st-review) bg-(--st-review-bg)',
			dotRing: 'ring-[2.5px] ring-current/22'
		},
		done: {
			pill: 'text-(--st-done) bg-(--st-done-bg)',
			dotRing: ''
		}
	};

	const STATUS_LABELS = Object.fromEntries(
		TICKET_STATUS_OPTIONS.map((option) => [option.value, option.label])
	) as Record<TicketStatus, string>;

	let { status, class: className }: Props = $props();

	let styles = $derived(STATUS_CLASSES[status]);
	let label = $derived(STATUS_LABELS[status]);
</script>

<span
	class={[
		'inline-flex h-6 items-center gap-1.5 rounded-full pr-2.25 pl-2 text-xs font-semibold whitespace-nowrap',
		styles.pill,
		className
	]}
>
	<span class={['size-1.75 shrink-0 rounded-full bg-current', styles.dotRing]}></span>
	{label}
</span>
