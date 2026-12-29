<script lang="ts">
	import type { Snippet } from 'svelte';
	import { cn } from '../../design/cn';
	import { variants } from '../../design/variants';

	const badge = variants({
		base: 'inline-flex items-center gap-1 rounded-full border px-2 py-0.5 text-xs font-medium',
		variants: {
			variant: {
				neutral: 'bg-surface-muted text-muted-foreground border-border',
				success: 'bg-success-muted text-success-foreground border-success-border',
				warning: 'bg-warning-muted text-warning-foreground border-warning-border',
				danger: 'bg-danger-muted text-danger-foreground border-danger-border',
				info: 'bg-info-muted text-info-foreground border-info-border',
				primary: 'bg-primary-muted text-primary border-primary-border'
			}
		},
		defaultVariants: { variant: 'neutral' }
	});

	let {
		variant = 'neutral',
		class: className = '',
		children
	}: {
		variant?: 'neutral' | 'success' | 'warning' | 'danger' | 'info' | 'primary';
		class?: string;
		children: Snippet;
	} = $props();
</script>

<span class={badge({ variant, class: className })}>{@render children()}</span>
