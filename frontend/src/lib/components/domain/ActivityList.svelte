<script lang="ts">
	import {
		TIPO_MOVIMIENTO_LABELS,
		type DashboardMovimiento,
		type MovimientoTipo
	} from '../../api/client';
	import { formatDateTime } from '../../utils/format';
	import Badge from '../ui/Badge.svelte';

	/**
	 * Actividad reciente del inventario (RF-30): últimos movimientos globales
	 * con enlace al equipo correspondiente. Se usa como lista (no tabla) para
	 * que quepa en el panel y se lea bien en móvil.
	 */
	let {
		movimientos,
		class: className = ''
	}: {
		movimientos: DashboardMovimiento[];
		class?: string;
	} = $props();

	function cambio(item: DashboardMovimiento): string {
		if (item.tipo === 'observacion') return item.observaciones || '—';
		return `${item.valor_anterior || '—'} → ${item.valor_nuevo || '—'}`;
	}
</script>

<ol class={className}>
	{#each movimientos as movimiento (movimiento.id)}
		<li class="border-b border-border py-3 first:pt-0 last:border-b-0 last:pb-0">
			<div class="flex flex-wrap items-center gap-2">
				<a
					href={`/equipos/${movimiento.equipo_id}`}
					class="min-w-0 truncate text-sm font-medium text-primary hover:underline"
					title={`${movimiento.equipo_codigo} · ${movimiento.equipo_nombre}`}
				>
					{movimiento.equipo_codigo} · {movimiento.equipo_nombre}
				</a>
				<Badge>
					{TIPO_MOVIMIENTO_LABELS[movimiento.tipo as MovimientoTipo] ?? movimiento.tipo}
				</Badge>
			</div>
			<p class="mt-1 text-sm break-words text-foreground">{cambio(movimiento)}</p>
			<p class="mt-1 text-xs text-muted-foreground">{formatDateTime(movimiento.creado_en)}</p>
		</li>
	{/each}
</ol>
