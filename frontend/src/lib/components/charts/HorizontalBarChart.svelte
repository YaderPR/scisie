<script lang="ts">
	import { cn } from '../../design/cn';
	import type { ChartDatum } from './types';

	/**
	 * Barras horizontales en CSS puro para comparar cantidades entre categorías
	 * o ubicaciones (RF-28, RF-29).
	 *
	 * La barra es una ayuda visual (`aria-hidden`): la etiqueta, la cantidad y
	 * el porcentaje del total están siempre como texto accesible. La longitud
	 * de cada barra es relativa al valor máximo para que las diferencias se
	 * lean bien aunque el total sea grande.
	 */
	let {
		items,
		total,
		unit = 'equipos',
		ariaLabel = 'Distribución',
		class: className = ''
	}: {
		items: ChartDatum[];
		total?: number;
		unit?: string;
		ariaLabel?: string;
		class?: string;
	} = $props();

	const totalValue = $derived(total ?? items.reduce((sum, item) => sum + item.value, 0));
	const maxValue = $derived(Math.max(...items.map((item) => item.value), 1));

	function percentOfTotal(value: number): number {
		return totalValue > 0 ? Math.round((value / totalValue) * 100) : 0;
	}

	function barWidth(value: number): string {
		return `${Math.min(100, (value / maxValue) * 100)}%`;
	}
</script>

{#if items.length === 0}
	<p class="text-sm text-muted-foreground">Sin datos para mostrar.</p>
{:else}
	<ul class={cn('space-y-3', className)} aria-label={ariaLabel}>
		{#each items as item (item.key)}
			<li>
				<div class="flex items-baseline justify-between gap-3">
					<span class="min-w-0 truncate text-sm text-foreground" title={item.label}>
						{item.label}
					</span>
					<span class="shrink-0 text-xs tabular-nums text-muted-foreground">
						<span class="font-semibold text-foreground">{item.value}</span>
						{unit} · {percentOfTotal(item.value)}%
					</span>
				</div>
				{#if item.detail}
					<p class="truncate text-xs text-muted-foreground" title={item.detail}>{item.detail}</p>
				{/if}
				<div class="mt-1.5 h-2 overflow-hidden rounded-full bg-surface-muted" aria-hidden="true">
					<div
						class="h-full rounded-full"
						style={`width: ${barWidth(item.value)}; background-color: var(--${item.tone ?? 'primary'})`}
					></div>
				</div>
			</li>
		{/each}
	</ul>
{/if}
