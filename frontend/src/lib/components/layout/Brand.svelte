<script lang="ts">
	import { cn } from '../../design/cn';
	import Icon from '../icons/Icon.svelte';

	/**
	 * Marca de SCISIE (icono en bloque primario + nombre + subtítulo).
	 * Se usa en la barra lateral y en las pantallas de acceso para que la
	 * identidad visual sea una sola pieza reutilizable.
	 */
	let {
		size = 'md',
		subtitle = 'Inventario de equipos',
		class: className = ''
	}: {
		size?: 'md' | 'lg';
		subtitle?: string | null;
		class?: string;
	} = $props();

	const large = $derived(size === 'lg');
</script>

<div class={cn('flex items-center gap-2', className)}>
	<span
		class={cn(
			'flex shrink-0 items-center justify-center rounded-lg bg-primary text-emphasis-foreground',
			large ? 'h-11 w-11' : 'h-8 w-8'
		)}
	>
		<Icon name="boxes" size={large ? 'lg' : 'sm'} />
	</span>
	<span class="min-w-0">
		<span
			class={cn(
				'block font-semibold tracking-tight text-foreground',
				large ? 'text-lg' : 'text-sm'
			)}
		>
			SCISIE
		</span>
		{#if subtitle}
			<span class="block text-xs text-muted-foreground">{subtitle}</span>
		{/if}
	</span>
</div>
