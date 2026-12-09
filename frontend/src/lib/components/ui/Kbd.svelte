<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { HTMLAttributes } from 'svelte/elements';

	type Props = HTMLAttributes<HTMLElement> & {
		children: Snippet;
	};

	let { class: className, children, ...restProps }: Props = $props();
</script>

<kbd
	class={[
		'rounded border border-border px-1.5 py-0.5 font-mono text-[11px] text-text-3',
		className
	]}
	{...restProps}
>
	{@render children()}
</kbd>
