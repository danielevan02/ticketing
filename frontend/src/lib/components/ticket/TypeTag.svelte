<script lang="ts">
	import type { Component } from 'svelte';
	import { Bug, Palette, Sparkles, TrendingUp } from '@lucide/svelte';
	import { TICKET_TYPE_OPTIONS } from '#lib/constants.ts';
	import type { TicketType } from '#lib/types.ts';

	type Props = {
		type: TicketType;
		class?: string;
	};

	const TYPE_META: Record<TicketType, { icon: Component<{ class?: string }>; colorClass: string }> =
		{
			bug: { icon: Bug, colorClass: 'text-(--ty-bug)' },
			ui_ux: { icon: Palette, colorClass: 'text-(--ty-ui_ux)' },
			feature: { icon: Sparkles, colorClass: 'text-(--ty-feature)' },
			improvement: { icon: TrendingUp, colorClass: 'text-(--ty-improvement)' }
		};

	const TYPE_LABELS = Object.fromEntries(
		TICKET_TYPE_OPTIONS.map((option) => [option.value, option.label])
	) as Record<TicketType, string>;

	let { type, class: className }: Props = $props();

	let meta = $derived(TYPE_META[type]);
	let label = $derived(TYPE_LABELS[type]);
</script>

<span
	class={[
		'inline-flex h-6 items-center gap-1.5 rounded-[5px] border border-border bg-surface-2 px-2 text-xs font-medium whitespace-nowrap text-text-2',
		className
	]}
>
	<meta.icon class={`size-3.25 shrink-0 ${meta.colorClass}`} />
	{label}
</span>
