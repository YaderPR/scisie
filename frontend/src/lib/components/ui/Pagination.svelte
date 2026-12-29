<script lang="ts">
	import { cn } from '../../design/cn';
	import Button from './Button.svelte';

	let {
		page,
		totalPages,
		total,
		itemLabel = 'registro',
		loading = false,
		onchange,
		class: className = ''
	}: {
		page: number;
		totalPages: number;
		total: number;
		itemLabel?: string;
		/** Etiqueta en singular; el plural se forma añadiendo «s». */
		loading?: boolean;
		onchange?: (page: number) => void;
		class?: string;
	} = $props();

	const canPrevious = $derived(page > 1 && !loading);
	const canNext = $derived(totalPages > 0 && page < totalPages && !loading);
</script>

<div class={cn('flex flex-wrap items-center justify-between gap-3 text-sm', className)}>
	<p class="text-muted-foreground">
		{total} {total === 1 ? itemLabel : `${itemLabel}s`}{totalPages > 0
			? ` · Página ${page} de ${totalPages}`
			: ''}
	</p>
	<div class="flex gap-2">
		<Button variant="outline" size="sm" disabled={!canPrevious} onclick={() => onchange?.(page - 1)}>
			Anterior
		</Button>
		<Button variant="outline" size="sm" disabled={!canNext} onclick={() => onchange?.(page + 1)}>
			Siguiente
		</Button>
	</div>
</div>
