<script lang="ts">
	import type { Snippet } from 'svelte';
	import { cn } from '../../design/cn';
	import { variants } from '../../design/variants';
	import Icon from '../icons/Icon.svelte';
	import type { IconName } from '../icons/icons';

	const alert = variants({
		base: 'flex items-start gap-2 rounded-lg border px-3 py-2 text-sm',
		variants: {
			variant: {
				info: 'bg-info-muted text-info-foreground border-info-border',
				success: 'bg-success-muted text-success-foreground border-success-border',
				warning: 'bg-warning-muted text-warning-foreground border-warning-border',
				danger: 'bg-danger-muted text-danger-foreground border-danger-border'
			}
		},
		defaultVariants: { variant: 'info' }
	});

	const ICONS: Record<'info' | 'success' | 'warning' | 'danger', IconName> = {
		info: 'info',
		success: 'check',
		warning: 'alert-triangle',
		danger: 'alert-triangle'
	};

	let {
		variant = 'info',
		title,
		class: className = '',
		children
	}: {
		variant?: 'info' | 'success' | 'warning' | 'danger';
		title?: string;
		class?: string;
		children?: Snippet;
	} = $props();
</script>

<div class={alert({ variant, class: className })} role={variant === 'danger' ? 'alert' : 'status'}>
	<Icon name={ICONS[variant]} size="sm" class="mt-0.5" />
	<div>
		{#if title}
			<p class="font-medium">{title}</p>
		{/if}
		{#if children}
			<div>{@render children()}</div>
		{/if}
	</div>
</div>
