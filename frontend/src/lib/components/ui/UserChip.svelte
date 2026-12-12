<script lang="ts">
	import Avatar from './Avatar.svelte';

	type Props = {
		name?: string | null;
		size?: 'sm' | 'md' | 'lg';
		emptyLabel?: string;
		class?: string;
	};

	let { name, size = 'md', emptyLabel = 'Unassigned', class: className }: Props = $props();

	let trimmedName = $derived(name?.trim() ?? '');
</script>

<span class={['inline-flex min-w-0 items-center gap-2 text-[13px] whitespace-nowrap', className]}>
	<Avatar name={trimmedName} {size} emptyTitle={emptyLabel} />
	<span class={['truncate', !trimmedName && 'text-text-3']}>
		{trimmedName || emptyLabel}
	</span>
</span>
