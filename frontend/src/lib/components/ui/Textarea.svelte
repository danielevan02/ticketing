<script lang="ts">
	import type { HTMLTextareaAttributes } from 'svelte/elements';

	type Props = Omit<HTMLTextareaAttributes, 'value'> & {
		value?: string;
		hasError?: boolean;
	};

	let {
		value = $bindable(''),
		hasError = false,
		rows = 4,
		class: className,
		...restProps
	}: Props = $props();
</script>

<textarea
	bind:value
	{rows}
	aria-invalid={hasError || undefined}
	class={[
		'min-h-28 w-full min-w-0 resize-y rounded-md border bg-surface px-3 py-2.5 text-sm leading-relaxed text-text shadow-xs transition-colors placeholder:text-text-3 focus:outline-none disabled:cursor-not-allowed disabled:opacity-50',
		hasError
			? 'border-danger focus:border-danger focus:ring-3 focus:ring-danger-soft'
			: 'border-border hover:border-border-strong focus:border-accent focus:ring-3 focus:ring-accent/30',
		className
	]}
	{...restProps}></textarea>
