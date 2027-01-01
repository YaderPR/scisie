<script lang="ts">
	import { onMount } from 'svelte';
	import { ApiError } from '#lib/api/client';
	import {
		fetchPreferencias,
		listNotificaciones,
		setNotificacionLeida,
		updatePreferencias,
		type Notificacion,
		type NotificacionPage,
		type Preferencias
	} from '#lib/api/client';
	import { countersStore } from '#lib/communications/counters.svelte';
	import {
		NOTIFICATION_TYPE_OPTIONS,
		notificationTypeMeta
	} from '#lib/communications/labels';
	import FormField from '#lib/components/domain/FormField.svelte';
	import PageHeader from '#lib/components/domain/PageHeader.svelte';
	import Icon from '#lib/components/icons/Icon.svelte';
	import Alert from '#lib/components/ui/Alert.svelte';
	import Badge from '#lib/components/ui/Badge.svelte';
	import Button from '#lib/components/ui/Button.svelte';
	import Card from '#lib/components/ui/Card.svelte';
	import Checkbox from '#lib/components/ui/Checkbox.svelte';
	import EmptyState from '#lib/components/ui/EmptyState.svelte';
	import Input from '#lib/components/ui/Input.svelte';
	import Pagination from '#lib/components/ui/Pagination.svelte';
	import Select from '#lib/components/ui/Select.svelte';
	import Skeleton from '#lib/components/ui/Skeleton.svelte';
	import Tabs from '#lib/components/ui/Tabs.svelte';
	import { toast } from '#lib/design/toast.svelte';
	import { formatDateTime } from '#lib/utils/format';

	type TabKey = 'centro' | 'preferencias';

	let tab = $state<TabKey>('centro');
	let loading = $state(true);
	let pageError = $state('');
	let data = $state<NotificacionPage | null>(null);
	let pagina = $state(1);
	let filtroTipo = $state('');
	let filtroDesde = $state('');
	let filtroHasta = $state('');
	let updatingId = $state<string | null>(null);
	let markingAll = $state(false);

	let prefs = $state<Preferencias | null>(null);
	let prefsLoading = $state(false);
	let prefsSaving = $state(false);
	let prefsError = $state('');
	let prefsCorreoMensajes = $state(true);
	let prefsCorreoAlertas = $state(true);
	let prefsCorreoComunicados = $state(true);

	const notificaciones = $derived(data?.notificaciones ?? []);
	const hayFiltros = $derived(Boolean(filtroTipo || filtroDesde || filtroHasta));
	const hayNoLeidasEnPagina = $derived(notificaciones.some((item) => !item.leida));

	onMount(() => {
		void cargar(1);
	});

	async function cargar(nuevaPagina = pagina) {
		loading = true;
		pageError = '';
		try {
			data = await listNotificaciones({
				pagina: nuevaPagina,
				por_pagina: 10,
				tipo: filtroTipo || undefined,
				desde: filtroDesde || undefined,
				hasta: filtroHasta || undefined
			});
			pagina = data.pagina;
			await countersStore.refresh();
		} catch (error) {
			pageError = mensajeDe(error, 'No se pudieron cargar las notificaciones.');
		} finally {
			loading = false;
		}
	}

	async function aplicarFiltros() {
		await cargar(1);
	}

	async function limpiarFiltros() {
		filtroTipo = '';
		filtroDesde = '';
		filtroHasta = '';
		await cargar(1);
	}

	async function alternarLeida(item: Notificacion) {
		updatingId = item.id;
		try {
			const updated = await setNotificacionLeida(item.id, !item.leida);
			if (data) {
				data = {
					...data,
					notificaciones: data.notificaciones.map((entry) =>
						entry.id === updated.id ? updated : entry
					),
					no_leidas: Math.max(0, data.no_leidas + (updated.leida ? -1 : 1))
				};
			}
			await countersStore.refresh();
		} catch (error) {
			toast.danger(mensajeDe(error, 'No se pudo actualizar la notificación.'));
		} finally {
			updatingId = null;
		}
	}

	async function marcarVisiblesComoLeidas() {
		const pendientes = notificaciones.filter((item) => !item.leida);
		if (pendientes.length === 0) return;
		markingAll = true;
		let actualizadas = 0;
		try {
			for (const item of pendientes) {
				await setNotificacionLeida(item.id, true);
				actualizadas += 1;
			}
			toast.success(
				actualizadas === 1
					? 'Se marcó 1 notificación como leída.'
					: `Se marcaron ${actualizadas} notificaciones como leídas.`
			);
			await cargar(pagina);
		} catch (error) {
			toast.danger(mensajeDe(error, 'No se pudieron marcar todas las notificaciones.'));
			await cargar(pagina);
		} finally {
			markingAll = false;
		}
	}

	async function abrirPreferencias() {
		if (prefs) return;
		prefsLoading = true;
		prefsError = '';
		try {
			const cargadas = await fetchPreferencias();
			aplicarPreferencias(cargadas);
		} catch (error) {
			prefsError = mensajeDe(error, 'No se pudieron cargar las preferencias.');
		} finally {
			prefsLoading = false;
		}
	}

	function aplicarPreferencias(cargadas: Preferencias) {
		prefs = cargadas;
		prefsCorreoMensajes = cargadas.correo_mensajes;
		prefsCorreoAlertas = cargadas.correo_alertas;
		prefsCorreoComunicados = cargadas.correo_comunicados;
	}

	function cambiarTab(key: string) {
		tab = key as TabKey;
		if (tab === 'preferencias') void abrirPreferencias();
	}

	async function guardarPreferencias() {
		prefsSaving = true;
		prefsError = '';
		try {
			const guardadas = await updatePreferencias({
				correo_mensajes: prefsCorreoMensajes,
				correo_alertas: prefsCorreoAlertas,
				correo_comunicados: prefsCorreoComunicados
			});
			aplicarPreferencias(guardadas);
			toast.success('Preferencias de correo guardadas.');
		} catch (error) {
			prefsError = mensajeDe(error, 'No se pudieron guardar las preferencias.');
		} finally {
			prefsSaving = false;
		}
	}

	function mensajeDe(error: unknown, fallback: string): string {
		if (error instanceof ApiError) return error.message;
		return fallback;
	}
</script>

<svelte:head>
	<title>Notificaciones — SCISIE</title>
</svelte:head>

<PageHeader
	title="Notificaciones"
	description="Centro de alertas de inventario, comunicados internos y avisos de mensajes nuevos. Las notificaciones se leen siempre desde tu propia cuenta."
/>

<div class="mt-6">
	<Tabs
		label="Secciones de notificaciones"
		value={tab}
		items={[
			{ key: 'centro', label: 'Centro de notificaciones', count: data?.no_leidas },
			{ key: 'preferencias', label: 'Preferencias de correo' }
		]}
		onchange={cambiarTab}
	/>
</div>

{#if tab === 'centro'}
	<Card class="mt-4" padding="sm">
		<form
			onsubmit={(event) => {
				event.preventDefault();
				void aplicarFiltros();
			}}
			class="grid gap-4 sm:grid-cols-2 lg:grid-cols-4"
		>
			<FormField label="Tipo" htmlFor="notif-filtro-tipo">
				<Select
					inputId="notif-filtro-tipo"
					bind:value={filtroTipo}
					options={NOTIFICATION_TYPE_OPTIONS}
					placeholder={null}
				/>
			</FormField>
			<FormField label="Desde" htmlFor="notif-filtro-desde">
				<Input inputId="notif-filtro-desde" type="date" bind:value={filtroDesde} />
			</FormField>
			<FormField label="Hasta" htmlFor="notif-filtro-hasta">
				<Input inputId="notif-filtro-hasta" type="date" bind:value={filtroHasta} />
			</FormField>
			<div class="flex flex-wrap items-end gap-2">
				<Button type="submit" size="sm" loading={loading}>Aplicar</Button>
				<Button variant="outline" size="sm" disabled={loading || !hayFiltros} onclick={limpiarFiltros}>
					Limpiar
				</Button>
			</div>
		</form>
	</Card>

	{#if pageError}
		<div class="mt-4">
			<Alert variant="danger">{pageError}</Alert>
		</div>
	{/if}

	<div class="mt-4 flex flex-wrap items-center justify-between gap-3">
		<p class="text-sm text-muted-foreground" data-testid="notificaciones-resumen">
			{#if data}
				{data.total} notificaciones · {data.no_leidas} sin leer
			{:else}
				—
			{/if}
		</p>
		{#if hayNoLeidasEnPagina}
			<Button
				variant="outline"
				size="sm"
				loading={markingAll}
				disabled={loading}
				onclick={marcarVisiblesComoLeidas}
			>
				Marcar visibles como leídas
			</Button>
		{/if}
	</div>

	{#if loading}
		<Card class="mt-4">
			<Skeleton count={5} />
		</Card>
	{:else if notificaciones.length === 0}
		<div class="mt-4">
			<EmptyState
				icon="bell"
				title={hayFiltros ? 'Sin notificaciones con esos filtros' : 'No tienes notificaciones'}
				description={hayFiltros
					? 'Prueba a ampliar el rango de fechas o a quitar el filtro de tipo.'
					: 'Cuando venza una garantía, se programe un mantenimiento o se publique un comunicado, aparecerá aquí.'}
			/>
		</div>
	{:else}
		<ul class="mt-4 space-y-3" data-testid="lista-notificaciones">
			{#each notificaciones as item (item.id)}
				<li
					class={item.leida
						? 'rounded-xl border border-border bg-surface p-4'
						: 'rounded-xl border border-primary-border bg-primary-muted/40 p-4'}
					data-testid={`notificacion-${item.id}`}
					data-leida={item.leida ? 'true' : 'false'}
				>
					<div class="flex flex-wrap items-start gap-3">
						<span
							class="mt-0.5 flex h-9 w-9 shrink-0 items-center justify-center rounded-lg bg-surface text-primary ring-1 ring-border"
						>
							<Icon name={notificationTypeMeta(item.tipo).icon} size="md" />
						</span>
						<div class="min-w-0 flex-1">
							<div class="flex flex-wrap items-center gap-2">
								<Badge variant={notificationTypeMeta(item.tipo).badge}>{notificationTypeMeta(item.tipo).label}</Badge>
								{#if !item.leida}
									<Badge variant="danger">Sin leer</Badge>
								{/if}
								<span class="text-xs text-muted-foreground">{formatDateTime(item.creado_en)}</span>
							</div>
							<h2 class="mt-1 text-sm font-semibold text-foreground">{item.titulo}</h2>
							<p class="mt-1 whitespace-pre-line text-sm text-muted-foreground">{item.cuerpo}</p>
							{#if item.enlace}
								<div class="mt-2">
									<Button href={item.enlace} variant="ghost" size="sm">
										Abrir detalle
									</Button>
								</div>
							{/if}
						</div>
						<Button
							variant={item.leida ? 'outline' : 'primary'}
							size="sm"
							loading={updatingId === item.id}
							disabled={updatingId !== null}
							onclick={() => alternarLeida(item)}
						>
							{item.leida ? 'Marcar como no leída' : 'Marcar como leída'}
						</Button>
					</div>
				</li>
			{/each}
		</ul>

		{#if data && data.total_paginas > 1}
			<Pagination
				class="mt-4"
				page={data.pagina}
				totalPages={data.total_paginas}
				total={data.total}
				itemLabel="notificación"
				loading={loading}
				onchange={(p) => void cargar(p)}
			/>
		{/if}
	{/if}
{:else}
	<Card class="mt-4" title="Preferencias de notificaciones por correo" padding="lg">
		<p class="text-sm text-muted-foreground">
			Las notificaciones dentro de la aplicación siempre se registran. Aquí decides cuáles
			también quieres recibir por correo electrónico.
		</p>

		{#if prefsLoading}
			<div class="mt-4"><Skeleton count={3} /></div>
		{:else if prefsError && !prefs}
			<div class="mt-4"><Alert variant="danger">{prefsError}</Alert></div>
		{:else}
			<form
				class="mt-5 space-y-4"
				onsubmit={(event) => {
					event.preventDefault();
					void guardarPreferencias();
				}}
			>
				<Checkbox
					inputId="pref-mensajes"
					bind:checked={prefsCorreoMensajes}
					label="Avisarme por correo cuando reciba un mensaje interno"
				/>
				<Checkbox
					inputId="pref-alertas"
					bind:checked={prefsCorreoAlertas}
					label="Avisarme por correo de alertas de garantía, mantenimiento o equipos sin movimiento"
				/>
				<Checkbox
					inputId="pref-comunicados"
					bind:checked={prefsCorreoComunicados}
					label="Avisarme por correo de los comunicados internos"
				/>

				{#if prefsError}
					<Alert variant="danger">{prefsError}</Alert>
				{/if}

				<div class="flex flex-wrap items-center gap-3">
					<Button type="submit" loading={prefsSaving}>Guardar preferencias</Button>
					{#if prefs?.actualizado_en}
						<span class="text-xs text-muted-foreground">
							Actualizadas: {formatDateTime(prefs.actualizado_en)}
						</span>
					{/if}
				</div>
			</form>
		{/if}
	</Card>
{/if}
