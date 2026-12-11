<script lang="ts">
	import { updateSearch } from '#lib/url.ts';
	import { afterNavigate } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import { Check, ChevronDown } from '@lucide/svelte';

	type Props = {
		name: 'type' | 'priority';
		placeholder: string;
		options: readonly {
			value: string;
			label: string;
		}[];
		value?: string;
	};

	const id = $props.id();

	let { name, options, placeholder, value }: Props = $props();
	let panel = $state<HTMLDivElement>();

	let selectedLabel = $derived.by(() => {
		const matchedOption = options.find((item) => item.value === value);
		return matchedOption ? matchedOption.label : placeholder;
	});

	let items = $derived([{ value: null, label: placeholder }, ...options]);

	function getHref(optionValue: string | null) {
		return updateSearch(page.url.search, { [name]: optionValue });
	}

	afterNavigate(() => {
		if (panel?.matches(':popover-open')) {
			panel.hidePopover();
		}
	});
</script>

<button
	style:anchor-name={`--${id}`}
	type="button"
	popovertarget={id}
	class="inline-flex h-7.5 min-w-32 items-center justify-between gap-1.5 rounded-md border border-border bg-surface px-3 text-[12.5px] text-text shadow-xs ring-accent hover:border-border-strong focus-visible:border-accent focus-visible:ring-1"
>
	<span>{selectedLabel}</span>
	<ChevronDown class="size-3.5 text-text-3" />
</button>

<div
	{id}
	popover
	bind:this={panel}
	style:position-anchor={`--${id}`}
	style:position-area="bottom span-left"
	class="inset-auto mt-1.5 min-w-45 rounded-[10px] border border-border bg-surface p-1.25 shadow-lg"
>
	{#each items as item (item.value)}
		{@const isActive = (value ?? null) === item.value}
		<a
			href={resolve(`/tickets${getHref(item.value)}`)}
			class="flex w-full items-center gap-2.5 rounded-md px-2.5 py-2 text-[13px] text-text hover:bg-sunken"
			aria-current={isActive ? 'true' : undefined}
		>
			{item.label}
			{#if isActive}
				<Check class="ml-auto size-3.5" />
			{/if}
		</a>
	{/each}
</div>
