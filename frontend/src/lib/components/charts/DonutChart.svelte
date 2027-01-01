<script lang="ts">
	import { cn } from '../../design/cn';
	import type { ChartDatum } from './types';

	/**
	 * Gráfico de anillo en SVG puro para proporciones de un total (RF-27).
	 *
	 * El SVG es decorativo (`aria-hidden`) porque la misma información está en
	 * la lista de leyenda que lo acompaña: etiqueta, cantidad y porcentaje. No
	 * usa librerías externas ni colores arbitrarios; cada serie aporta un token
	 * semántico (`tone`).
	 */
	let {
		items,
		total,
		unit = 'equipos',
		ariaLabel = 'Distribución por categoría',
		class: className = ''
	}: {
		items: ChartDatum[];
		total?: number;
		unit?: string;
		ariaLabel?: string;
		class?: string;
	} = $props();

	const RADIUS = 46;
	const CIRCUMFERENCE = 2 * Math.PI * RADIUS;

	const totalValue = $derived(total ?? items.reduce((sum, item) => sum + item.value, 0));
	const unitLabel = $derived(
		totalValue === 1 ? (unit.endsWith('s') ? unit.slice(0, -1) : unit) : unit
	);

	const segments = $derived.by(() => {
		let offset = 0;
		return items.map((item) => {
			const fraction = totalValue > 0 ? item.value / totalValue : 0;
			const length = fraction * CIRCUMFERENCE;
			const segment = {
				...item,
				length,
				offset,
				percent: Math.round(fraction * 100),
				color: `var(--${item.tone ?? 'primary'})`
			};
			offset += length;
			return segment;
		});
	});
</script>

<div class={cn('grid gap-4 sm:grid-cols-[10rem_1fr] sm:items-center', className)}>
	<div class="relative mx-auto h-40 w-40">
		<svg viewBox="0 0 120 120" class="h-full w-full" aria-hidden="true" focusable="false">
			<circle
				cx="60"
				cy="60"
				r={RADIUS}
				fill="none"
				stroke="var(--surface-muted)"
				stroke-width="14"
			/>
			{#each segments as segment (segment.key)}
				{#if segment.value > 0}
					<circle
						cx="60"
						cy="60"
						r={RADIUS}
						fill="none"
						stroke={segment.color}
						stroke-width="14"
						stroke-dasharray={`${segment.length} ${CIRCUMFERENCE - segment.length}`}
						stroke-dashoffset={-segment.offset}
						transform="rotate(-90 60 60)"
					/>
				{/if}
			{/each}
		</svg>
		<div class="absolute inset-0 flex flex-col items-center justify-center">
			<span class="text-3xl font-bold tabular-nums text-foreground">{totalValue}</span>
			<span class="mt-0.5 text-xs text-muted-foreground">{unitLabel}</span>
		</div>
	</div>

	<ul class="space-y-2.5" aria-label={ariaLabel}>
		{#each segments as segment (segment.key)}
			<li class="flex items-center gap-2 text-sm">
				<span
					class="h-2.5 w-2.5 shrink-0 rounded-full"
					style={`background-color: ${segment.color}`}
					aria-hidden="true"
				></span>
				<span class="min-w-0 flex-1 truncate text-foreground" title={segment.label}>
					{segment.label}
				</span>
				<span class="shrink-0 text-xs tabular-nums text-muted-foreground">
					<span class="font-semibold text-foreground">{segment.value}</span>
					· {segment.percent}%
				</span>
			</li>
		{/each}
	</ul>
</div>
