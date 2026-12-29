<script lang="ts">
	import { cn } from '../../design/cn';

	let {
		variant = 'text',
		count = 1,
		class: className = ''
	}: {
		variant?: 'text' | 'row' | 'card';
		count?: number;
		class?: string;
	} = $props();

	const shapes = $derived(
		{
			text: 'h-4 w-full',
			row: 'h-12 w-full',
			card: 'h-24 w-full'
		}[variant]
	);
</script>

<div class={cn('space-y-2', className)} aria-hidden="true">
	{#each Array.from({ length: count }) as _, index (index)}
		<div class={cn('animate-pulse rounded-lg bg-surface-muted', shapes)}></div>
	{/each}
</div>
