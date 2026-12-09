<script lang="ts">
	import { LoaderCircle } from '@lucide/svelte';
	import type { Component, Snippet } from 'svelte';
	import type { HTMLButtonAttributes } from 'svelte/elements';

	type ButtonVariant = 'primary' | 'accent' | 'secondary' | 'ghost' | 'danger';
	type ButtonSize = 'sm' | 'md' | 'lg';

	type Props = HTMLButtonAttributes & {
		variant?: ButtonVariant;
		size?: ButtonSize;
		isLoading?: boolean;
		icon?: Component<{ class?: string }>;
		children?: Snippet;
	};

	const VARIANT_CLASSES: Record<ButtonVariant, string> = {
		primary: 'bg-ink text-ink-fg hover:bg-ink-hover',
		accent: 'bg-accent text-accent-fg hover:bg-accent-hover',
		secondary:
			'bg-surface text-text border border-border hover:border-border-strong hover:bg-surface-2',
		ghost: 'bg-transparent text-text-2 hover:bg-sunken hover:text-text',
		danger: 'bg-danger text-white hover:bg-danger-hover'
	};

	const SIZE_CLASSES: Record<ButtonSize, string> = {
		sm: 'h-[30px] px-2.5 text-xs gap-1.5',
		md: 'h-9 px-3.5 text-[13.5px] gap-2',
		lg: 'h-[42px] px-4.5 text-sm gap-2'
	};

	const ICON_ONLY_SIZE_CLASSES: Record<ButtonSize, string> = {
		sm: 'size-[30px] p-0',
		md: 'size-9 p-0',
		lg: 'size-[42px] p-0'
	};

	let {
		variant = 'secondary',
		size = 'md',
		isLoading = false,
		icon: Icon,
		type = 'button',
		disabled,
		class: className,
		children,
		...restProps
	}: Props = $props();
</script>

<button
	{type}
	disabled={isLoading || disabled}
	class={[
		'inline-flex cursor-pointer items-center justify-center rounded-md font-semibold whitespace-nowrap transition-colors disabled:cursor-not-allowed disabled:opacity-50',
		VARIANT_CLASSES[variant],
		children ? SIZE_CLASSES[size] : ICON_ONLY_SIZE_CLASSES[size],
		className
	]}
	{...restProps}
>
	{#if isLoading}
		<LoaderCircle class="size-4 shrink-0 animate-spin" />
	{:else if Icon}
		<Icon class="size-4 shrink-0" />
	{/if}
	{#if children}
		{@render children()}
	{/if}
</button>
