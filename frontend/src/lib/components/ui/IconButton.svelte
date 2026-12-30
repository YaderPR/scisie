<script lang="ts">
	import { cn } from '../../design/cn';
	import { variants } from '../../design/variants';
	import Icon from '../icons/Icon.svelte';
	import type { IconName } from '../icons/icons';

	const iconButton = variants({
		base: 'inline-flex items-center justify-center rounded-lg transition disabled:cursor-not-allowed disabled:opacity-60',
		variants: {
			variant: {
				primary: 'bg-primary text-emphasis-foreground hover:bg-primary/90',
				secondary: 'bg-surface-muted text-foreground hover:bg-border',
				outline: 'border border-input bg-surface text-foreground hover:bg-surface-muted',
				ghost: 'text-muted-foreground hover:bg-surface-muted hover:text-foreground',
				danger: 'text-danger hover:bg-danger-muted'
			},
			size: {
				sm: 'h-8 w-8',
				md: 'h-9 w-9'
			}
		},
		defaultVariants: { variant: 'ghost', size: 'md' }
	});

	let {
		icon,
		label,
		variant = 'ghost',
		size = 'md',
		disabled = false,
		class: className = '',
		onclick
	}: {
		icon: IconName;
		label: string;
		variant?: 'primary' | 'secondary' | 'outline' | 'ghost' | 'danger';
		size?: 'sm' | 'md';
		disabled?: boolean;
		class?: string;
		onclick?: (event: MouseEvent) => void;
	} = $props();
</script>

<button
	type="button"
	aria-label={label}
	title={label}
	{disabled}
	{onclick}
	class={iconButton({ variant, size, class: className })}
>
	<Icon name={icon} size={size === 'sm' ? 'sm' : 'md'} />
</button>
