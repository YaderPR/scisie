<script lang="ts">
	import { ESTADO_LABELS, type EquipoEstado } from '../../api/client';
	import Badge from '../ui/Badge.svelte';

	const VARIANTS: Record<EquipoEstado, 'success' | 'warning' | 'info' | 'danger'> = {
		operativo: 'success',
		en_reparacion: 'warning',
		en_almacen: 'info',
		dado_de_baja: 'danger'
	};

	let { estado }: { estado: EquipoEstado } = $props();
</script>

<Badge variant={VARIANTS[estado] ?? 'neutral'}>
	{ESTADO_LABELS[estado] ?? estado}
</Badge>
