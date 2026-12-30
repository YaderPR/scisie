<script lang="ts">
	import type { Snippet } from 'svelte';
	import { cn } from '../../design/cn';

	let {
		title,
		description,
		padding = 'md',
		class: className = '',
		children
	}: {
		title?: string;
		description?: string;
		padding?: 'none' | 'sm' | 'md' | 'lg';
		class?: string;
		children?: Snippet;
	} = $props();

	const paddings = $derived(
		{
			none: '',
			sm: 'p-4',
			md: 'p-5',
			lg: 'p-6'
		}[padding]
	);
</script>

<section class={cn('rounded-xl border border-border bg-surface shadow-card', paddings, className)}>
	{#if title}
		<h2 class="text-lg font-semibold text-foreground">{title}</h2>
	{/if}
	{#if description}
		<p class="mt-1 text-sm text-muted-foreground">{description}</p>
	{/if}
	{#if children}
		{@render children()}
	{/if}
</section>
