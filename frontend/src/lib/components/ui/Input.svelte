<script lang="ts">
	import type { HTMLInputAttributes } from 'svelte/elements';

	type Props = Omit<HTMLInputAttributes, 'value'> & {
		value?: string | number;
		hasError?: boolean;
	};

	let { value = $bindable(''), hasError = false, class: className, ...restProps }: Props = $props();
</script>

<input
	bind:value
	aria-invalid={hasError || undefined}
	class={[
		'h-9.5 w-full min-w-0 rounded-md border bg-surface px-3 text-sm text-text shadow-xs transition-colors placeholder:text-text-3 read-only:cursor-not-allowed read-only:bg-surface-2 read-only:text-text-2 focus:outline-none disabled:cursor-not-allowed disabled:opacity-50',
		hasError
			? 'border-danger focus:border-danger focus:ring-3 focus:ring-danger-soft'
			: 'border-border hover:border-border-strong focus:border-accent focus:ring-3 focus:ring-accent/30',
		className
	]}
	{...restProps}
/>
