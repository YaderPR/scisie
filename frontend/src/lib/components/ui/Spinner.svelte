<script lang="ts">
	import { cn } from '../../design/cn';
	import Icon from '../icons/Icon.svelte';

	let {
		size = 'md',
		label = 'Cargando',
		class: className = ''
	}: {
		size?: 'sm' | 'md' | 'lg';
		label?: string;
		class?: string;
	} = $props();

	const sizeClass = $derived({ sm: 'h-3.5 w-3.5', md: 'h-4 w-4', lg: 'h-6 w-6' }[size]);
</script>

<span role="status" aria-label={label} class={cn('inline-flex', className)}>
	<Icon name="loader-2" size={size} class={cn(sizeClass, 'animate-spin')} />
</span>
