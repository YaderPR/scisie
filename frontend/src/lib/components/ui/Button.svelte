<script lang="ts">
	import type { Snippet } from 'svelte';
	import { cn } from '../../design/cn';
	import { variants } from '../../design/variants';
	import Spinner from './Spinner.svelte';

	const button = variants({
		base: 'inline-flex items-center justify-center gap-2 rounded-lg font-medium transition disabled:cursor-not-allowed disabled:opacity-60',
		variants: {
			variant: {
				primary: 'bg-primary text-emphasis-foreground hover:bg-primary/90',
				secondary: 'bg-surface-muted text-foreground hover:bg-border',
				outline: 'border border-input bg-surface text-foreground hover:bg-surface-muted',
				ghost: 'text-foreground hover:bg-surface-muted',
				danger: 'bg-danger text-emphasis-foreground hover:bg-danger/90'
			},
			size: {
				sm: 'h-8 px-3 text-xs',
				md: 'h-10 px-4 text-sm'
			}
		},
		defaultVariants: { variant: 'primary', size: 'md' }
	});

	let {
		variant = 'primary',
		size = 'md',
		loading = false,
		disabled = false,
		href,
		type = 'button',
		class: className = '',
		onclick,
		children
	}: {
		variant?: 'primary' | 'secondary' | 'outline' | 'ghost' | 'danger';
		size?: 'sm' | 'md';
		loading?: boolean;
		disabled?: boolean;
		href?: string;
		type?: 'button' | 'submit' | 'reset';
		class?: string;
		onclick?: (event: MouseEvent) => void;
		children?: Snippet;
	} = $props();

	const isDisabled = $derived(disabled || loading);
	const classes = $derived(button({ variant, size, class: className }));
</script>

{#if href !== undefined && !isDisabled}
	<a {href} class={classes} aria-busy={loading || undefined}>
		{#if loading}
			<Spinner size="sm" />
		{/if}
		{@render children?.()}
	</a>
{:else}
	<button {type} class={classes} disabled={isDisabled} aria-busy={loading || undefined} {onclick}>
		{#if loading}
			<Spinner size="sm" />
		{/if}
		{@render children?.()}
	</button>
{/if}
