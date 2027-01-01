<script lang="ts">
	import { goto } from '$app/navigation';
	import Button from '#lib/components/ui/Button.svelte';
	import Card from '#lib/components/ui/Card.svelte';
	import Badge from '#lib/components/ui/Badge.svelte';
	import Alert from '#lib/components/ui/Alert.svelte';
	import Input from '#lib/components/ui/Input.svelte';
	import PasswordInput from '#lib/components/ui/PasswordInput.svelte';
	import Textarea from '#lib/components/ui/Textarea.svelte';
	import Select from '#lib/components/ui/Select.svelte';
	import Checkbox from '#lib/components/ui/Checkbox.svelte';
	import FileInput from '#lib/components/ui/FileInput.svelte';
	import Tabs from '#lib/components/ui/Tabs.svelte';
	import Table, { type TableColumn } from '#lib/components/ui/Table.svelte';
	import Pagination from '#lib/components/ui/Pagination.svelte';
	import EmptyState from '#lib/components/ui/EmptyState.svelte';
	import Skeleton from '#lib/components/ui/Skeleton.svelte';
	import Spinner from '#lib/components/ui/Spinner.svelte';
	import Dialog from '#lib/components/ui/Dialog.svelte';
	import ConfirmDialog from '#lib/components/domain/ConfirmDialog.svelte';
	import FormField from '#lib/components/domain/FormField.svelte';
	import PageHeader from '#lib/components/domain/PageHeader.svelte';
	import StatusBadge from '#lib/components/domain/StatusBadge.svelte';
	import Brand from '#lib/components/layout/Brand.svelte';
	import ActivityList from '#lib/components/domain/ActivityList.svelte';
	import RecentEquiposList from '#lib/components/domain/RecentEquiposList.svelte';
	import StatCard from '#lib/components/domain/StatCard.svelte';
	import DonutChart from '#lib/components/charts/DonutChart.svelte';
	import HorizontalBarChart from '#lib/components/charts/HorizontalBarChart.svelte';
	import type { ChartDatum } from '#lib/components/charts/types';
	import type { DashboardEquipo, DashboardMovimiento } from '#lib/api/client';
	import Icon from '#lib/components/icons/Icon.svelte';
	import { ICON_NAMES } from '#lib/components/icons/icons';
	import { toast } from '#lib/design/toast.svelte';

	/** Catálogo visual disponible solo en desarrollo (docs/03-diseno/sistema-componentes.md §13). */
	const isDev = import.meta.env.DEV;
	if (!isDev) {
		void goto('/', { replace: true });
	}

	const COLUMNS: TableColumn[] = [
		{ key: 'codigo', label: 'Código', sortable: true },
		{ key: 'nombre', label: 'Nombre' },
		{ key: 'estado', label: 'Estado' }
	];

	const ROWS = [
		{ codigo: 'EQ-0001', nombre: 'Laptop de laboratorio', estado: 'operativo' as const },
		{ codigo: 'EQ-0002', nombre: 'Proyector del aula', estado: 'en_reparacion' as const }
	];

	const CHART_ESTADO: ChartDatum[] = [
		{ key: 'operativo', label: 'Operativo', value: 12, tone: 'success' },
		{ key: 'en_reparacion', label: 'En reparación', value: 3, tone: 'warning' },
		{ key: 'en_almacen', label: 'En almacén', value: 2, tone: 'info' },
		{ key: 'dado_de_baja', label: 'Dado de baja', value: 1, tone: 'danger' }
	];

	const CHART_BARRAS: ChartDatum[] = [
		{ key: 'laptops', label: 'Laptops', value: 9, tone: 'primary' },
		{ key: 'proyectores', label: 'Proyectores', value: 5, tone: 'primary' },
		{ key: 'servidores', label: 'Servidores', value: 4, tone: 'primary' }
	];

	const DEMO_MOVIMIENTOS: DashboardMovimiento[] = [
		{
			id: 'mov-1',
			equipo_id: '11111111-1111-4111-8111-111111111111',
			equipo_codigo: 'EQ-0001',
			equipo_nombre: 'Laptop de laboratorio',
			tipo: 'estado',
			valor_anterior: 'Operativo',
			valor_nuevo: 'En reparación',
			observaciones: '',
			usuario_sub: 'demo',
			creado_en: new Date().toISOString()
		},
		{
			id: 'mov-2',
			equipo_id: '11111111-1111-4111-8111-111111111111',
			equipo_codigo: 'EQ-0002',
			equipo_nombre: 'Proyector del aula',
			tipo: 'observacion',
			valor_anterior: '',
			valor_nuevo: '',
			observaciones: 'Se revisó la lámpara y se solicitó repuesto.',
			usuario_sub: 'demo',
			creado_en: new Date().toISOString()
		}
	];

	const DEMO_ALTAS: DashboardEquipo[] = [
		{
			id: '11111111-1111-4111-8111-111111111111',
			codigo_patrimonial: 'EQ-0001',
			nombre: 'Laptop de laboratorio',
			estado: 'operativo',
			categoria_nombre: 'Laptops',
			ubicacion_nombre: 'Laboratorio',
			ubicacion_edificio: 'Edificio A',
			creado_en: new Date().toISOString()
		}
	];

	let dialogOpen = $state(false);
	let confirmOpen = $state(false);
	let checked = $state(false);
	let texto = $state('');
	let seleccion = $state('operativo');
	let pagina = $state(2);
	let sort = $state('codigo');
	let direction = $state<'asc' | 'desc'>('asc');
	let tab = $state('general');
</script>

<svelte:head>
	<title>Sistema de componentes — SCISIE</title>
</svelte:head>

{#if isDev}
	<PageHeader
		title="Sistema de componentes"
		eyebrow="Solo desarrollo"
		description="Catálogo visual de las primitivas, los componentes de layout y de dominio. No forma parte de la navegación ni del build de producción."
	/>

	<div class="mt-6 space-y-6">
		<Card title="Marca">
			<div class="flex flex-wrap items-center gap-8">
				<Brand />
				<Brand size="lg" />
				<Brand subtitle={null} />
			</div>
		</Card>

		<Card title="Botones">
			<div class="flex flex-wrap items-center gap-3">
				<Button>Primario</Button>
				<Button variant="secondary">Secundario</Button>
				<Button variant="outline">Contorno</Button>
				<Button variant="ghost">Fantasma</Button>
				<Button variant="danger">Peligro</Button>
				<Button size="sm">Pequeño</Button>
				<Button loading>Cargando</Button>
				<Button disabled>Deshabilitado</Button>
			</div>
		</Card>

		<Card title="Campos de formulario">
			<div class="grid gap-4 sm:grid-cols-2">
				<FormField label="Texto" htmlFor="ui-input" hint="ejemplo" required>
					<Input inputId="ui-input" placeholder="Escribe algo" />
				</FormField>
				<FormField label="Texto con error" htmlFor="ui-input-error" error="El campo es obligatorio.">
					<Input inputId="ui-input-error" invalid value={texto} />
				</FormField>
				<FormField label="Contraseña" htmlFor="ui-password" hint="mostrar u ocultar">
					<PasswordInput inputId="ui-password" placeholder="••••••••" />
				</FormField>
				<FormField label="Selección" htmlFor="ui-select">
					<Select
						inputId="ui-select"
						bind:value={seleccion}
						placeholder={null}
						options={[
							{ value: 'operativo', label: 'Operativo' },
							{ value: 'en_reparacion', label: 'En reparación' }
						]}
					/>
				</FormField>
				<FormField label="Casilla" htmlFor="ui-checkbox">
					<Checkbox inputId="ui-checkbox" bind:checked label="Acepto continuar" />
				</FormField>
				<FormField label="Archivo" htmlFor="ui-file" hint="PNG o JPEG">
					<FileInput inputId="ui-file" accept="image/png,image/jpeg" />
				</FormField>
				<FormField label="Área de texto" htmlFor="ui-textarea" class="sm:col-span-2">
					<Textarea inputId="ui-textarea" bind:value={texto} rows={2} />
				</FormField>
			</div>
		</Card>

		<Card title="Pestañas">
			<Tabs
				class="mt-4"
				label="Secciones de ejemplo"
				panelId="ui-tabs"
				value={tab}
				onchange={(key) => (tab = key)}
				items={[
					{ key: 'general', label: 'General', count: 3 },
					{ key: 'historial', label: 'Historial' }
				]}
			/>
			<div
				id="ui-tabs"
				role="tabpanel"
				aria-labelledby={`ui-tabs-tab-${tab}`}
				class="mt-4 text-sm text-muted-foreground"
			>
				Panel activo: {tab}
			</div>
		</Card>

		<Card title="Insignias y alertas">
			<div class="flex flex-wrap gap-2">
				<Badge>Neutra</Badge>
				<Badge variant="success">Éxito</Badge>
				<Badge variant="warning">Aviso</Badge>
				<Badge variant="danger">Error</Badge>
				<Badge variant="info">Información</Badge>
				<StatusBadge estado="operativo" />
				<StatusBadge estado="en_reparacion" />
				<StatusBadge estado="en_almacen" />
				<StatusBadge estado="dado_de_baja" />
			</div>
			<div class="mt-4 space-y-2">
				<Alert variant="info">Mensaje informativo.</Alert>
				<Alert variant="success" title="Guardado">Mensaje de éxito.</Alert>
				<Alert variant="warning">Mensaje de aviso.</Alert>
				<Alert variant="danger">Mensaje de error.</Alert>
			</div>
		</Card>

		<Card title="Tabla y paginación">
			<Table columns={COLUMNS} {sort} {direction} onsort={(key) => (sort = key)}>
				{#each ROWS as row (row.codigo)}
					<tr class="border-b border-border last:border-b-0">
						<td class="px-3 py-3 font-mono text-xs">{row.codigo}</td>
						<td class="px-3 py-3">{row.nombre}</td>
						<td class="px-3 py-3"><StatusBadge estado={row.estado} /></td>
					</tr>
				{/each}
			</Table>
			<Pagination
				class="mt-4"
				page={pagina}
				totalPages={4}
				total={38}
				itemLabel="equipo"
				onchange={(next) => (pagina = next)}
			/>
		</Card>

		<Card title="Estados">
			<div class="space-y-4">
				<EmptyState
					icon="search"
					title="Sin resultados"
					description="No hay equipos que coincidan con los filtros aplicados."
					actionLabel="Limpiar filtros"
				/>
				<Skeleton variant="row" count={2} />
				<span class="inline-flex items-center gap-2 text-sm text-muted-foreground">
					<Spinner /> Cargando…
				</span>
			</div>
		</Card>

		<Card title="Diálogos y avisos">
			<div class="flex flex-wrap gap-3">
				<Button variant="outline" onclick={() => (dialogOpen = true)}>Abrir diálogo</Button>
				<Button variant="danger" onclick={() => (confirmOpen = true)}>
					Abrir confirmación
				</Button>
				<Button variant="secondary" onclick={() => toast.success('Operación correcta.')}>
					Aviso de éxito
				</Button>
				<Button variant="secondary" onclick={() => toast.danger('Algo salió mal.')}>
					Aviso de error
				</Button>
			</div>
		</Card>

		<Card title="Indicadores y gráficos">
			<div class="grid gap-4 sm:grid-cols-3">
				<StatCard label="Total de equipos" value={18} icon="boxes" tone="primary" hint="Incluye dados de baja" />
				<StatCard label="Operativos" value={12} icon="check" tone="success" />
				<StatCard label="En reparación" value={3} icon="wrench" tone="warning" />
			</div>
			<div class="mt-6 grid gap-6 lg:grid-cols-2">
				<DonutChart items={CHART_ESTADO} total={18} ariaLabel="Equipos por estado" />
				<HorizontalBarChart items={CHART_BARRAS} total={18} ariaLabel="Equipos por categoría" />
			</div>
		</Card>

		<Card title="Actividad y altas recientes">
			<div class="grid gap-6 lg:grid-cols-2">
				<ActivityList movimientos={DEMO_MOVIMIENTOS} />
				<RecentEquiposList equipos={DEMO_ALTAS} />
			</div>
		</Card>

		<Card title="Iconos">
			<div class="flex flex-wrap gap-3">
				{#each ICON_NAMES as name (name)}
					<span
						class="flex w-24 flex-col items-center gap-1 rounded-lg border border-border bg-surface-muted p-2 text-[10px] text-muted-foreground"
					>
						<Icon name={name} size="md" class="text-foreground" />
						<span class="truncate">{name}</span>
					</span>
				{/each}
			</div>
		</Card>
	</div>

	<Dialog bind:open={dialogOpen} title="Diálogo" description="Contenido de ejemplo.">
		<p class="text-sm text-muted-foreground">
			El diálogo se cierra con Escape, con el clic en la superposición o con el botón de cierre, y
			devuelve el foco al elemento que lo abrió.
		</p>
	</Dialog>

	<ConfirmDialog
		bind:open={confirmOpen}
		title="Acción de ejemplo"
		message="Este diálogo reproduce el patrón de confirmación usado en la baja de equipos y en la desactivación de catálogos."
		confirmLabel="Confirmar"
		confirmText="Confirmo que deseo continuar"
		onconfirm={() => {
			confirmOpen = false;
			toast.success('Acción confirmada.');
		}}
	/>
{/if}
