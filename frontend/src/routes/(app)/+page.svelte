<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { ApiError, getDashboardResumen, type DashboardResumen } from '#lib/api/client';
	import { clearLocalSession } from '#lib/auth/oidc';
	import { rememberCurrentLocation } from '#lib/auth/return-to';
	import { hasPermission, sessionStore } from '#lib/auth/session.svelte';
	import DonutChart from '#lib/components/charts/DonutChart.svelte';
	import HorizontalBarChart from '#lib/components/charts/HorizontalBarChart.svelte';
	import type { ChartDatum, ChartTone } from '#lib/components/charts/types';
	import ActivityList from '#lib/components/domain/ActivityList.svelte';
	import PageHeader from '#lib/components/domain/PageHeader.svelte';
	import RecentEquiposList from '#lib/components/domain/RecentEquiposList.svelte';
	import StatCard from '#lib/components/domain/StatCard.svelte';
	import Icon from '#lib/components/icons/Icon.svelte';
	import type { IconName } from '#lib/components/icons/icons';
	import { NAV_ITEMS, canAccessNavItem } from '#lib/components/layout/navigation';
	import Alert from '#lib/components/ui/Alert.svelte';
	import Button from '#lib/components/ui/Button.svelte';
	import Card from '#lib/components/ui/Card.svelte';
	import EmptyState from '#lib/components/ui/EmptyState.svelte';
	import Skeleton from '#lib/components/ui/Skeleton.svelte';

	type KpiTone = 'primary' | 'success' | 'warning' | 'info' | 'danger';

	interface KpiItem {
		key: string;
		label: string;
		value: number;
		icon: IconName;
		tone: KpiTone;
		hint?: string;
	}

	const ESTADO_TONES: Record<string, ChartTone> = {
		operativo: 'success',
		en_reparacion: 'warning',
		en_almacen: 'info',
		dado_de_baja: 'danger'
	};

	let resumen = $state<DashboardResumen | null>(null);
	let loading = $state(true);
	let error = $state('');
	let forbidden = $state(false);

	const canViewDashboard = $derived(hasPermission('dashboard.ver'));
	const canViewEquipos = $derived(hasPermission('equipos.ver'));
	const shortcuts = $derived(
		NAV_ITEMS.filter(
			(item) =>
				item.href !== '/' &&
				canAccessNavItem(item, sessionStore.session?.permisos)
		)
	);
	const hasInventory = $derived((resumen?.indicadores.total ?? 0) > 0);

	const kpis = $derived<KpiItem[]>(
		resumen
			? [
					{
						key: 'total',
						label: 'Total de equipos',
						value: resumen.indicadores.total,
						icon: 'boxes',
						tone: 'primary',
						hint: 'Incluye dados de baja'
					},
					{
						key: 'operativo',
						label: 'Operativos',
						value: resumen.indicadores.operativo,
						icon: 'check',
						tone: 'success'
					},
					{
						key: 'en_reparacion',
						label: 'En reparación',
						value: resumen.indicadores.en_reparacion,
						icon: 'wrench',
						tone: 'warning'
					},
					{
						key: 'en_almacen',
						label: 'En almacén',
						value: resumen.indicadores.en_almacen,
						icon: 'package',
						tone: 'info'
					},
					{
						key: 'dado_de_baja',
						label: 'Dados de baja',
						value: resumen.indicadores.dado_de_baja,
						icon: 'archive',
						tone: 'danger'
					}
				]
			: []
	);

	const estadoChartItems = $derived<ChartDatum[]>(
		(resumen?.por_estado ?? []).map((item) => ({
			key: item.clave,
			label: item.nombre,
			value: item.cantidad,
			tone: ESTADO_TONES[item.clave] ?? 'primary'
		}))
	);

	const categoriaChartItems = $derived<ChartDatum[]>(
		(resumen?.por_categoria ?? []).map((item) => ({
			key: item.clave,
			label: item.nombre,
			value: item.cantidad,
			tone: 'primary'
		}))
	);

	const ubicacionChartItems = $derived<ChartDatum[]>(
		(resumen?.por_ubicacion ?? []).map((item) => ({
			key: item.clave,
			label: item.nombre,
			detail: item.detalle,
			value: item.cantidad,
			tone: 'primary'
		}))
	);

	onMount(() => {
		void loadDashboard();
	});

	async function loadDashboard() {
		if (!canViewDashboard) {
			loading = false;
			return;
		}
		loading = true;
		error = '';
		forbidden = false;
		try {
			resumen = await getDashboardResumen();
		} catch (err) {
			if (err instanceof ApiError && err.status === 401) {
				rememberCurrentLocation();
				await clearLocalSession();
				sessionStore.clear();
				await goto('/login?error=1', { replace: true });
				return;
			}
			if (err instanceof ApiError && err.status === 403) {
				resumen = null;
				forbidden = true;
				return;
			}
			error = err instanceof Error ? err.message : 'No se pudo cargar el panel. Inténtalo de nuevo.';
		} finally {
			loading = false;
		}
	}
</script>

<svelte:head>
	<title>Panel — SCISIE</title>
</svelte:head>

<PageHeader
	title="Panel"
	description="Indicadores del inventario, distribución por estado, categoría y ubicación, y actividad reciente."
>
	{#if canViewEquipos}
		<Button href="/equipos" variant="outline">Ver inventario</Button>
	{/if}
</PageHeader>

{#if !canViewDashboard}
	<Alert variant="danger" class="mt-6">
		No tienes permiso para consultar el panel (dashboard.ver).
	</Alert>
{:else if forbidden}
	<Alert variant="danger" title="Acceso denegado" class="mt-6">
		Tu usuario no tiene permiso para consultar el panel (dashboard.ver).
	</Alert>
{:else if loading}
	<div class="mt-6 grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-5" aria-hidden="true">
		{#each Array.from({ length: 5 }) as _, index (index)}
			<Card padding="md">
				<Skeleton variant="text" count={2} />
			</Card>
		{/each}
	</div>
	<div class="mt-4 grid grid-cols-1 gap-4 lg:grid-cols-3" aria-hidden="true">
		{#each Array.from({ length: 3 }) as _, index (index)}
			<Card padding="md">
				<Skeleton variant="text" count={5} />
			</Card>
		{/each}
	</div>
	<p class="sr-only" role="status">Cargando el panel…</p>
{:else if error}
	<Alert variant="danger" title="No se pudo cargar el panel" class="mt-6">{error}</Alert>
	<Button variant="outline" class="mt-3" onclick={() => loadDashboard()}>Reintentar</Button>
{:else if resumen}
	<section class="mt-6" aria-label="Indicadores del inventario">
		<div class="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-5">
			{#each kpis as kpi (kpi.key)}
				<StatCard
					label={kpi.label}
					value={kpi.value}
					icon={kpi.icon}
					tone={kpi.tone}
					hint={kpi.hint}
				/>
			{/each}
		</div>
	</section>

	<section class="mt-6 grid grid-cols-1 gap-4 lg:grid-cols-3" aria-label="Distribuciones del inventario">
		<Card title="Distribución por estado" description="Proporción de equipos en cada estado.">
			{#if hasInventory}
				<DonutChart
					class="mt-4"
					items={estadoChartItems}
					total={resumen.indicadores.total}
					ariaLabel="Equipos por estado"
				/>
			{:else}
				<EmptyState
					icon="layout-dashboard"
					title="Sin equipos registrados"
					description="Cuando registres equipos verás aquí su distribución por estado."
					class="mt-4"
				/>
			{/if}
		</Card>

		<Card title="Equipos por categoría" description="Cantidad de equipos por categoría.">
			{#if hasInventory}
				<HorizontalBarChart
					class="mt-4"
					items={categoriaChartItems}
					total={resumen.indicadores.total}
					ariaLabel="Equipos por categoría"
				/>
			{:else}
				<EmptyState
					icon="layers"
					title="Sin categorías con equipos"
					description="La distribución por categoría aparecerá al registrar el primer equipo."
					class="mt-4"
				/>
			{/if}
		</Card>

		<Card title="Equipos por ubicación" description="Distribución de equipos por ubicación.">
			{#if hasInventory}
				<HorizontalBarChart
					class="mt-4"
					items={ubicacionChartItems}
					total={resumen.indicadores.total}
					ariaLabel="Equipos por ubicación"
				/>
			{:else}
				<EmptyState
					icon="building-2"
					title="Sin ubicaciones con equipos"
					description="La distribución por ubicación aparecerá al registrar el primer equipo."
					class="mt-4"
				/>
			{/if}
		</Card>
	</section>

	<section class="mt-6 grid grid-cols-1 gap-4 lg:grid-cols-5" aria-label="Actividad reciente">
		<Card
			class="lg:col-span-3"
			title="Actividad reciente"
			description="Últimos movimientos registrados en el inventario."
		>
			{#if resumen.ultimos_movimientos.length === 0}
				<EmptyState
					icon="history"
					title="Sin movimientos"
					description="Los cambios de estado, ubicación o responsable aparecerán aquí."
					class="mt-4"
				/>
			{:else}
				<ActivityList class="mt-4" movimientos={resumen.ultimos_movimientos} />
			{/if}
		</Card>

		<Card
			class="lg:col-span-2"
			title="Altas recientes"
			description="Equipos incorporados más recientemente."
		>
			{#if resumen.altas_recientes.length === 0}
				<EmptyState
					icon="laptop"
					title="Sin equipos registrados"
					description="Los equipos dados de alta aparecerán en esta lista."
					class="mt-4"
				/>
			{:else}
				<RecentEquiposList class="mt-4" equipos={resumen.altas_recientes} />
			{/if}
		</Card>
	</section>
{/if}

{#if shortcuts.length > 0}
	<section class="mt-8" aria-label="Módulos disponibles">
		<h2 class="text-lg font-semibold text-foreground">Módulos disponibles</h2>
		<div class="mt-3 grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
			{#each shortcuts as item (item.href)}
				<a
					href={item.href}
					class="group flex items-start gap-3 rounded-xl border border-border bg-surface p-4 shadow-card transition hover:border-primary-border hover:bg-surface-muted"
				>
					<span
						class="rounded-lg bg-primary-muted p-2 text-primary transition group-hover:bg-primary group-hover:text-emphasis-foreground"
					>
						<Icon name={item.icon} size="md" />
					</span>
					<span>
						<span class="block text-sm font-semibold text-foreground">{item.label}</span>
						<span class="mt-0.5 block text-xs text-muted-foreground">{item.description}</span>
					</span>
				</a>
			{/each}
		</div>
	</section>
{/if}
