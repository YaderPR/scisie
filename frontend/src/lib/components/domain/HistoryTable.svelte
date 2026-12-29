<script lang="ts">
	import { TIPO_MOVIMIENTO_LABELS, type Movimiento, type MovimientoTipo } from '../../api/client';
	import { formatDateTime } from '../../utils/format';
	import Table from '../ui/Table.svelte';

	const COLUMNS = [
		{ key: 'creado_en', label: 'Fecha y hora' },
		{ key: 'tipo', label: 'Tipo' },
		{ key: 'cambio', label: 'Cambio u observación' },
		{ key: 'usuario', label: 'Usuario' }
	] as const;

	let {
		movimientos,
		loading = false
	}: {
		movimientos: Movimiento[];
		loading?: boolean;
	} = $props();

	function cambio(item: Movimiento): string {
		if (item.tipo === 'observacion') return item.observaciones || '—';
		return `${item.valor_anterior || '—'} → ${item.valor_nuevo || '—'}`;
	}
</script>

<Table columns={[...COLUMNS]}>
	{#if loading}
		<tr>
			<td colspan="4" class="px-3 py-8 text-center text-muted-foreground">Cargando historial…</td>
		</tr>
	{:else}
		{#each movimientos as movimiento (movimiento.id)}
			<tr class="border-b border-border align-top last:border-b-0">
				<td class="px-3 py-3 text-muted-foreground">{formatDateTime(movimiento.creado_en)}</td>
				<td class="px-3 py-3">
					<span
						class="inline-block rounded-full bg-surface-muted px-2 py-0.5 text-xs font-medium text-muted-foreground ring-1 ring-border"
					>
						{TIPO_MOVIMIENTO_LABELS[movimiento.tipo as MovimientoTipo] ?? movimiento.tipo}
					</span>
				</td>
				<td class="px-3 py-3 text-foreground">{cambio(movimiento)}</td>
				<td class="px-3 py-3 font-mono text-xs break-all text-muted-foreground">
					{movimiento.usuario_sub}
				</td>
			</tr>
		{:else}
			<tr>
				<td colspan="4" class="px-3 py-8 text-center text-muted-foreground">
					Sin movimientos registrados.
				</td>
			</tr>
		{/each}
	{/if}
</Table>
