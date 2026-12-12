<script lang="ts">
	import { User } from '@lucide/svelte';

	type AvatarSize = 'sm' | 'md' | 'lg';

	type Props = {
		name?: string | null;
		size?: AvatarSize;
		emptyTitle?: string;
		class?: string;
	};

	const AVATAR_COLORS = [
		'#E4572E',
		'#2F64D1',
		'#2E8550',
		'#7C4DDB',
		'#B26A05',
		'#C2418F',
		'#0E8A8A',
		'#57534B'
	] as const;

	const SIZE_CLASSES: Record<AvatarSize, { box: string; icon: string }> = {
		sm: { box: 'size-5 text-[8.5px]', icon: 'size-2.5' },
		md: { box: 'size-6 text-[10px]', icon: 'size-2.75' },
		lg: { box: 'size-8 text-[13.5px]', icon: 'size-3.5' }
	};

	function getInitials(rawName: string): string {
		return rawName
			.trim()
			.split(/\s+/)
			.map((word) => word[0])
			.slice(0, 2)
			.join('')
			.toUpperCase();
	}

	function getAvatarColor(rawName: string): string {
		const hash = [...rawName].reduce((sum, char) => sum + char.charCodeAt(0), 0);
		return AVATAR_COLORS[hash % AVATAR_COLORS.length];
	}

	let { name, size = 'md', emptyTitle = 'Unassigned', class: className }: Props = $props();

	let trimmedName = $derived(name?.trim() ?? '');
	let sizeClasses = $derived(SIZE_CLASSES[size]);
</script>

{#if trimmedName}
	<span
		title={trimmedName}
		style:background-color={getAvatarColor(trimmedName)}
		class={[
			'inline-grid shrink-0 place-items-center rounded-full font-sans font-semibold tracking-normal text-white',
			sizeClasses.box,
			className
		]}
	>
		{getInitials(trimmedName)}
	</span>
{:else}
	<span
		title={emptyTitle}
		class={[
			'inline-grid shrink-0 place-items-center rounded-full border-[1.5px] border-dashed border-border-strong bg-transparent text-text-3',
			sizeClasses.box,
			className
		]}
	>
		<User class={sizeClasses.icon} />
	</span>
{/if}
