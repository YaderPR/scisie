<script lang="ts">
	import type { DashboardEquipo } from '../../api/client';
	import { formatDateTime } from '../../utils/format';
	import StatusBadge from './StatusBadge.svelte';

	/**
	 * Equipos dados de alta recientemente (RF-30), enlazados a su ficha.
	 */
	let {
		equipos,
		class: className = ''
	}: {
		equipos: DashboardEquipo[];
		class?: string;
	} = $props();
</script>

<ul class={className}>
	{#each equipos as equipo (equipo.id)}
		<li class="border-b border-border py-3 first:pt-0 last:border-b-0 last:pb-0">
			<div class="flex items-start justify-between gap-3">
				<div class="min-w-0">
					<a
						href={`/equipos/${equipo.id}`}
						class="block truncate text-sm font-medium text-primary hover:underline"
						title={`${equipo.codigo_patrimonial} · ${equipo.nombre}`}
					>
						{equipo.codigo_patrimonial} · {equipo.nombre}
					</a>
					<p class="mt-1 truncate text-xs text-muted-foreground">
						{equipo.categoria_nombre} · {equipo.ubicacion_nombre}{equipo.ubicacion_edificio
							? ` (${equipo.ubicacion_edificio})`
							: ''}
					</p>
					<p class="mt-1 text-xs text-muted-foreground">
						Alta: {formatDateTime(equipo.creado_en)}
					</p>
				</div>
				<StatusBadge estado={equipo.estado} />
			</div>
		</li>
	{/each}
</ul>
