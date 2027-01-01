<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import {
		ApiError,
		EQUIPO_ESTADOS,
		MOVIMIENTO_TIPOS,
		agregarObservacionEquipo,
		darDeBajaEquipo,
		getEquipo,
		listCategorias,
		listDepartamentos,
		listMovimientosEquipo,
		listResponsables,
		listUbicaciones,
		updateEquipo,
		type Categoria,
		type Departamento,
		type Equipo,
		type EquipoEstado,
		type EquipoPayload,
		type Movimiento,
		type Responsable,
		type Ubicacion
	} from '#lib/api/client';
	import { clearLocalSession } from '#lib/auth/oidc';
	import { rememberCurrentLocation } from '#lib/auth/return-to';
	import { hasPermission, sessionStore } from '#lib/auth/session.svelte';
	import ConfirmDialog from '#lib/components/domain/ConfirmDialog.svelte';
	import FormField from '#lib/components/domain/FormField.svelte';
	import HistoryTable from '#lib/components/domain/HistoryTable.svelte';
	import PageHeader from '#lib/components/domain/PageHeader.svelte';
	import StatusBadge from '#lib/components/domain/StatusBadge.svelte';
	import Alert from '#lib/components/ui/Alert.svelte';
	import Button from '#lib/components/ui/Button.svelte';
	import Card from '#lib/components/ui/Card.svelte';
	import Dialog from '#lib/components/ui/Dialog.svelte';
	import Input from '#lib/components/ui/Input.svelte';
	import Pagination from '#lib/components/ui/Pagination.svelte';
	import Select from '#lib/components/ui/Select.svelte';
	import Textarea from '#lib/components/ui/Textarea.svelte';
	import { toast } from '#lib/design/toast.svelte';
	import { formatDate, formatDateTime } from '#lib/utils/format';

	const equipoId = $derived(page.params.id ?? '');
	/** La baja solo se realiza con la acción dedicada; no aparece en el formulario. */
	const EQUIPO_ESTADOS_FORMULARIO = EQUIPO_ESTADOS.filter((item) => item.value !== 'dado_de_baja');

	let equipo = $state<Equipo | null>(null);
	let pageError = $state('');
	let notFound = $state(false);

	let categorias = $state<Categoria[]>([]);
	let ubicaciones = $state<Ubicacion[]>([]);
	let departamentos = $state<Departamento[]>([]);
	let responsables = $state<Responsable[]>([]);

	let movimientos = $state<Movimiento[]>([]);
	let movTotal = $state(0);
	let movPagina = $state(1);
	let movTotalPaginas = $state(0);
	let movFilterTipo = $state('');
	let movFilterDesde = $state('');
	let movFilterHasta = $state('');
	let movError = $state('');
	let loadingMovimientos = $state(false);

	let editOpen = $state(false);
	let saving = $state(false);
	let editError = $state('');
	let formCodigo = $state('');
	let formNombre = $state('');
	let formCategoriaId = $state('');
	let formMarca = $state('');
	let formModelo = $state('');
	let formEstado = $state<EquipoEstado>('operativo');
	let formUbicacionId = $state('');
	let formDepartamentoId = $state('');
	let formResponsableId = $state('');
	let formFechaAdquisicion = $state('');
	let formFechaGarantia = $state('');
	let formFechaMantenimiento = $state('');
	let formObservaciones = $state('');

	let observacionTexto = $state('');
	let guardandoObservacion = $state(false);
	let observacionError = $state('');

	let bajaOpen = $state(false);

	const canEdit = $derived(hasPermission('equipos.editar'));
	const canDarDeBaja = $derived(hasPermission('equipos.dar_baja'));
	const esBaja = $derived(equipo?.estado === 'dado_de_baja');
	const puedeEditarEquipo = $derived(Boolean(canEdit && equipo && !esBaja));
	const puedeDarDeBaja = $derived(Boolean(canDarDeBaja && equipo && !esBaja));

	const categoriasFormulario = $derived(
		categorias.filter((item) => item.activo || item.id === formCategoriaId)
	);
	const ubicacionesFormulario = $derived(
		ubicaciones.filter((item) => item.activo || item.id === formUbicacionId)
	);
	const departamentosFormulario = $derived(
		departamentos.filter((item) => item.activo || item.id === formDepartamentoId)
	);
	const responsablesFormulario = $derived(
		responsables.filter(
			(item) =>
				item.departamento_id === formDepartamentoId &&
				(item.activo || item.id === formResponsableId)
		)
	);

	onMount(() => {
		void load();
	});

	async function load() {
		try {
			if (!equipoId) {
				notFound = true;
				pageError = 'El equipo no existe.';
				return;
			}
			await Promise.all([refreshCatalogs(), refreshEquipo(), refreshMovimientos()]);
		} catch (error) {
			if (error instanceof ApiError && error.status === 404) {
				notFound = true;
				pageError = 'El equipo no existe o fue eliminado.';
				return;
			}
			if (!(await handleActionError(error))) {
				pageError = messageOf(error, 'No se pudo cargar el detalle del equipo.');
			}
		}
	}

	function messageOf(error: unknown, fallback: string): string {
		return error instanceof Error ? error.message : fallback;
	}

	async function handleActionError(error: unknown): Promise<boolean> {
		if (!(error instanceof ApiError)) return false;
		if (error.status === 401) {
			rememberCurrentLocation();
			await clearLocalSession();
			sessionStore.clear();
			await goto('/login?error=1', { replace: true });
			return true;
		}
		if (error.status === 403 && error.message === 'usuario inactivo') {
			sessionStore.setForbidden('Tu usuario está inactivo; no puedes acceder al sistema.');
			return true;
		}
		return false;
	}

	async function refreshCatalogs() {
		const [categoriasData, ubicacionesData, departamentosData, responsablesData] =
			await Promise.all([
				listCategorias(),
				listUbicaciones(),
				listDepartamentos(),
				listResponsables()
			]);
		categorias = categoriasData;
		ubicaciones = ubicacionesData;
		departamentos = departamentosData;
		responsables = responsablesData;
	}

	async function refreshEquipo() {
		equipo = await getEquipo(equipoId);
	}

	async function refreshMovimientos() {
		loadingMovimientos = true;
		movError = '';
		try {
			const result = await listMovimientosEquipo(equipoId, {
				tipo: movFilterTipo,
				desde: movFilterDesde,
				hasta: movFilterHasta,
				pagina: movPagina,
				por_pagina: 10
			});
			movimientos = result.movimientos;
			movTotal = result.total;
			movPagina = result.pagina;
			movTotalPaginas = result.total_paginas;
		} catch (error) {
			if (!(await handleActionError(error))) {
				movError = messageOf(error, 'No se pudo cargar el historial de movimientos.');
			}
		} finally {
			loadingMovimientos = false;
		}
	}

	async function applyHistoryFilters() {
		movPagina = 1;
		await refreshMovimientos();
	}

	async function clearHistoryFilters() {
		movFilterTipo = '';
		movFilterDesde = '';
		movFilterHasta = '';
		movPagina = 1;
		await refreshMovimientos();
	}

	async function goToMovementPage(next: number) {
		if (next < 1 || (movTotalPaginas > 0 && next > movTotalPaginas) || loadingMovimientos) return;
		movPagina = next;
		await refreshMovimientos();
	}

	function openEdit() {
		if (!equipo || !puedeEditarEquipo) return;
		editError = '';
		formCodigo = equipo.codigo_patrimonial;
		formNombre = equipo.nombre;
		formCategoriaId = equipo.categoria_id;
		formMarca = equipo.marca;
		formModelo = equipo.modelo;
		formEstado = equipo.estado === 'dado_de_baja' ? 'operativo' : equipo.estado;
		formUbicacionId = equipo.ubicacion_id;
		formDepartamentoId = equipo.departamento_id;
		formResponsableId = equipo.responsable_id;
		formFechaAdquisicion = equipo.fecha_adquisicion;
		formFechaGarantia = equipo.fecha_fin_garantia;
		formFechaMantenimiento = equipo.fecha_proximo_mantenimiento;
		formObservaciones = equipo.observaciones;
		editOpen = true;
	}

	function handleDepartamentoChange() {
		if (
			formResponsableId &&
			!responsables.some(
				(item) => item.id === formResponsableId && item.departamento_id === formDepartamentoId
			)
		) {
			formResponsableId = '';
		}
	}

	function validateEditForm(): string {
		if (!formCodigo.trim()) return 'El código patrimonial es obligatorio.';
		if (!formNombre.trim()) return 'El nombre es obligatorio.';
		if (!formCategoriaId) return 'Debes seleccionar una categoría.';
		if (!formUbicacionId) return 'Debes seleccionar una ubicación.';
		if (!formDepartamentoId) return 'Debes seleccionar un departamento.';
		if (formFechaAdquisicion && formFechaGarantia && formFechaGarantia < formFechaAdquisicion) {
			return 'La fecha de fin de garantía no puede ser anterior a la fecha de adquisición.';
		}
		return '';
	}

	async function handleEditSubmit(event: SubmitEvent) {
		event.preventDefault();
		editError = '';

		const validation = validateEditForm();
		if (validation) {
			editError = validation;
			return;
		}

		const payload: EquipoPayload = {
			codigo_patrimonial: formCodigo.trim(),
			nombre: formNombre.trim(),
			categoria_id: formCategoriaId,
			marca: formMarca.trim(),
			modelo: formModelo.trim(),
			estado: formEstado,
			ubicacion_id: formUbicacionId,
			departamento_id: formDepartamentoId,
			responsable_id: formResponsableId,
			fecha_adquisicion: formFechaAdquisicion,
			fecha_fin_garantia: formFechaGarantia,
			fecha_proximo_mantenimiento: formFechaMantenimiento,
			observaciones: formObservaciones.trim()
		};

		saving = true;
		try {
			equipo = await updateEquipo(equipoId, payload);
			editOpen = false;
			toast.success(`Equipo «${equipo.nombre}» actualizado.`);
			movPagina = 1;
			await refreshMovimientos();
		} catch (error) {
			if (!(await handleActionError(error))) {
				editError = messageOf(error, 'No se pudo actualizar el equipo. Inténtalo de nuevo.');
			}
		} finally {
			saving = false;
		}
	}

	async function handleAddObservation(event: SubmitEvent) {
		event.preventDefault();
		observacionError = '';

		const texto = observacionTexto.trim();
		if (!texto) {
			observacionError = 'La observación es obligatoria.';
			return;
		}

		guardandoObservacion = true;
		try {
			await agregarObservacionEquipo(equipoId, texto);
			observacionTexto = '';
			toast.success('Observación registrada en el historial.');
			await Promise.all([refreshEquipo(), refreshMovimientos()]);
		} catch (error) {
			if (!(await handleActionError(error))) {
				observacionError = messageOf(error, 'No se pudo registrar la observación.');
			}
		} finally {
			guardandoObservacion = false;
		}
	}

	async function handleConfirmBaja() {
		if (!equipo) return;
		try {
			equipo = await darDeBajaEquipo(equipoId);
			bajaOpen = false;
			toast.success(`Equipo «${equipo.nombre}» dado de baja. Su historial se conserva.`);
			movPagina = 1;
			await refreshMovimientos();
		} catch (error) {
			if (!(await handleActionError(error))) {
				toast.danger(messageOf(error, 'No se pudo dar de baja el equipo.'));
			}
		}
	}
</script>

<svelte:head>
	<title>Detalle de equipo — SCISIE</title>
</svelte:head>

{#if notFound}
	<Card title="Equipo no encontrado">
		<Alert variant="danger">{pageError}</Alert>
		<Button href="/equipos" class="mt-4">Volver a equipos</Button>
	</Card>
{:else if pageError}
	<Card title="No se pudo cargar el equipo">
		<Alert variant="danger">{pageError}</Alert>
		<Button class="mt-4" onclick={load}>Reintentar</Button>
	</Card>
{:else if !hasPermission('equipos.ver')}
	<Card title="Acceso denegado">
		<Alert variant="danger">No tienes permiso para consultar este equipo.</Alert>
		<Button href="/equipos" class="mt-4">Volver a equipos</Button>
	</Card>
{:else if equipo}
	<PageHeader title={equipo.nombre} eyebrow={equipo.codigo_patrimonial}>
		<Button variant="outline" href="/equipos">Volver a equipos</Button>
		{#if puedeEditarEquipo}
			<Button variant="outline" onclick={openEdit}>Editar equipo</Button>
		{/if}
		{#if puedeDarDeBaja}
			<Button variant="danger" onclick={() => (bajaOpen = true)}>Dar de baja</Button>
		{/if}
	</PageHeader>

	<div class="mt-4 flex flex-wrap items-center gap-3">
		<StatusBadge estado={equipo.estado} />
		<span class="text-sm text-muted-foreground">
			Último movimiento: {formatDateTime(equipo.ultimo_movimiento_en)}
		</span>
	</div>

	{#if esBaja}
		<Alert variant="warning" class="mt-4">
			Este equipo está dado de baja. Su información y su historial se conservan en modo de solo lectura.
		</Alert>
	{/if}

	<Card title="Información del equipo" class="mt-6">
		<dl class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
			<div>
				<dt class="text-xs font-semibold tracking-wide text-muted-foreground uppercase">Categoría</dt>
				<dd class="mt-1 text-sm text-foreground">
					{equipo.categoria_nombre}{equipo.categoria_activa ? '' : ' (inactiva)'}
				</dd>
			</div>
			<div>
				<dt class="text-xs font-semibold tracking-wide text-muted-foreground uppercase">Marca</dt>
				<dd class="mt-1 text-sm text-foreground">{equipo.marca || '—'}</dd>
			</div>
			<div>
				<dt class="text-xs font-semibold tracking-wide text-muted-foreground uppercase">Modelo</dt>
				<dd class="mt-1 text-sm text-foreground">{equipo.modelo || '—'}</dd>
			</div>
			<div>
				<dt class="text-xs font-semibold tracking-wide text-muted-foreground uppercase">Ubicación</dt>
				<dd class="mt-1 text-sm text-foreground">
					{equipo.ubicacion_nombre} ({equipo.ubicacion_edificio}){equipo.ubicacion_activa
						? ''
						: ' (inactiva)'}
				</dd>
			</div>
			<div>
				<dt class="text-xs font-semibold tracking-wide text-muted-foreground uppercase">
					Departamento
				</dt>
				<dd class="mt-1 text-sm text-foreground">
					{equipo.departamento_nombre}{equipo.departamento_activo ? '' : ' (inactivo)'}
				</dd>
			</div>
			<div>
				<dt class="text-xs font-semibold tracking-wide text-muted-foreground uppercase">
					Responsable
				</dt>
				<dd class="mt-1 text-sm text-foreground">
					{#if equipo.responsable_id}
						{equipo.responsable_nombre}{equipo.responsable_activo ? '' : ' (inactivo)'}
					{:else}
						Sin responsable
					{/if}
				</dd>
			</div>
			<div>
				<dt class="text-xs font-semibold tracking-wide text-muted-foreground uppercase">
					Fecha de adquisición
				</dt>
				<dd class="mt-1 text-sm text-foreground">{formatDate(equipo.fecha_adquisicion)}</dd>
			</div>
			<div>
				<dt class="text-xs font-semibold tracking-wide text-muted-foreground uppercase">
					Fin de garantía
				</dt>
				<dd class="mt-1 text-sm text-foreground">{formatDate(equipo.fecha_fin_garantia)}</dd>
			</div>
			<div>
				<dt class="text-xs font-semibold tracking-wide text-muted-foreground uppercase">
					Próximo mantenimiento
				</dt>
				<dd class="mt-1 text-sm text-foreground">
					{formatDate(equipo.fecha_proximo_mantenimiento)}
				</dd>
			</div>
			<div class="sm:col-span-2 lg:col-span-3">
				<dt class="text-xs font-semibold tracking-wide text-muted-foreground uppercase">
					Observaciones
				</dt>
				<dd class="mt-1 text-sm whitespace-pre-line text-foreground">
					{equipo.observaciones || '—'}
				</dd>
			</div>
			<div>
				<dt class="text-xs font-semibold tracking-wide text-muted-foreground uppercase">
					Último movimiento
				</dt>
				<dd class="mt-1 text-sm text-foreground">
					{formatDateTime(equipo.ultimo_movimiento_en)}
				</dd>
			</div>
			<div>
				<dt class="text-xs font-semibold tracking-wide text-muted-foreground uppercase">
					Registrado por
				</dt>
				<dd class="mt-1 font-mono text-xs break-all text-muted-foreground">
					{equipo.creado_por_sub || '—'}
				</dd>
			</div>
			<div>
				<dt class="text-xs font-semibold tracking-wide text-muted-foreground uppercase">
					Última modificación
				</dt>
				<dd class="mt-1 font-mono text-xs break-all text-muted-foreground">
					{equipo.actualizado_por_sub || '—'}
				</dd>
			</div>
		</dl>
	</Card>

	{#if puedeEditarEquipo}
		<Card title="Agregar observación al historial" class="mt-6">
			<p class="text-sm text-muted-foreground">
				La nota se guarda como movimiento de tipo «Observación» sin modificar los datos del equipo.
			</p>
			<form onsubmit={handleAddObservation} class="mt-3">
				{#if observacionError}
					<Alert variant="danger" class="mb-3">{observacionError}</Alert>
				{/if}
				<FormField label="Observación" htmlFor="observacion-texto">
					<Textarea
						inputId="observacion-texto"
						bind:value={observacionTexto}
						maxlength={1000}
						rows={2}
					/>
				</FormField>
				<Button type="submit" loading={guardandoObservacion} class="mt-3">
					Registrar observación
				</Button>
			</form>
		</Card>
	{/if}

	<div class="mt-8 flex flex-wrap items-end justify-between gap-3">
		<div>
			<h2 class="text-lg font-semibold text-foreground">Historial de movimientos</h2>
			<p class="text-sm text-muted-foreground">
				{movTotal} {movTotal === 1 ? 'movimiento registrado' : 'movimientos registrados'}, del más
				reciente al más antiguo.
			</p>
		</div>
		<div data-testid="historial-paginacion">
			<Pagination
				page={movPagina}
				totalPages={movTotalPaginas}
				total={movTotal}
				itemLabel="movimiento"
				loading={loadingMovimientos}
				onchange={goToMovementPage}
			/>
		</div>
	</div>

	<Card class="mt-4" padding="sm">
		<form
			onsubmit={(event) => {
				event.preventDefault();
				void applyHistoryFilters();
			}}
			class="grid gap-4 sm:grid-cols-2 lg:grid-cols-4"
		>
			<FormField label="Tipo de movimiento" htmlFor="historial-tipo">
				<Select
					inputId="historial-tipo"
					bind:value={movFilterTipo}
					placeholder="Todos"
					options={MOVIMIENTO_TIPOS.map((item) => ({ value: item.value, label: item.label }))}
				/>
			</FormField>
			<FormField label="Desde" htmlFor="historial-desde">
				<Input inputId="historial-desde" type="date" bind:value={movFilterDesde} />
			</FormField>
			<FormField label="Hasta" htmlFor="historial-hasta">
				<Input inputId="historial-hasta" type="date" bind:value={movFilterHasta} />
			</FormField>
			<div class="flex items-end gap-2">
				<Button type="submit" size="sm" disabled={loadingMovimientos}>Filtrar historial</Button>
				<Button variant="outline" size="sm" disabled={loadingMovimientos} onclick={clearHistoryFilters}>
					Limpiar
				</Button>
			</div>
		</form>
	</Card>

	{#if movError}
		<Alert variant="danger" class="mt-4">{movError}</Alert>
	{/if}

	<div class="mt-4">
		<HistoryTable movimientos={movimientos} loading={loadingMovimientos} />
	</div>

	<Dialog bind:open={editOpen} title="Editar equipo" size="lg">
		<p class="text-sm text-muted-foreground">
			Los cambios de estado, ubicación, departamento o responsable generan automáticamente un movimiento
			en el historial dentro de la misma transacción.
		</p>

		{#if editError}
			<Alert variant="danger" class="mt-4">{editError}</Alert>
		{/if}

		<form onsubmit={handleEditSubmit} class="mt-4 grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
			<FormField label="Código patrimonial" htmlFor="equipo-codigo" required>
				<Input inputId="equipo-codigo" bind:value={formCodigo} maxlength={80} required />
			</FormField>
			<FormField label="Nombre" htmlFor="equipo-nombre" required class="sm:col-span-2">
				<Input inputId="equipo-nombre" bind:value={formNombre} maxlength={160} required />
			</FormField>
			<FormField label="Categoría" htmlFor="equipo-categoria" required>
				<Select
					inputId="equipo-categoria"
					bind:value={formCategoriaId}
					placeholder="Selecciona una categoría"
					options={categoriasFormulario.map((item) => ({
						value: item.id,
						label: item.activo ? item.nombre : `${item.nombre} (inactiva)`
					}))}
					required
				/>
			</FormField>
			<FormField label="Marca" htmlFor="equipo-marca" hint="opcional">
				<Input inputId="equipo-marca" bind:value={formMarca} maxlength={120} />
			</FormField>
			<FormField label="Modelo" htmlFor="equipo-modelo" hint="opcional">
				<Input inputId="equipo-modelo" bind:value={formModelo} maxlength={120} />
			</FormField>
			<FormField label="Estado" htmlFor="equipo-estado">
				<Select
					inputId="equipo-estado"
					bind:value={formEstado}
					placeholder={null}
					options={EQUIPO_ESTADOS_FORMULARIO.map((item) => ({ value: item.value, label: item.label }))}
				/>
			</FormField>
			<FormField label="Ubicación" htmlFor="equipo-ubicacion" required>
				<Select
					inputId="equipo-ubicacion"
					bind:value={formUbicacionId}
					placeholder="Selecciona una ubicación"
					options={ubicacionesFormulario.map((item) => ({
						value: item.id,
						label: `${item.nombre} (${item.edificio})${item.activo ? '' : ' (inactiva)'}`
					}))}
					required
				/>
			</FormField>
			<FormField label="Departamento" htmlFor="equipo-departamento" required>
				<Select
					inputId="equipo-departamento"
					bind:value={formDepartamentoId}
					placeholder="Selecciona un departamento"
					options={departamentosFormulario.map((item) => ({
						value: item.id,
						label: item.activo ? item.nombre : `${item.nombre} (inactivo)`
					}))}
					onchange={handleDepartamentoChange}
					required
				/>
			</FormField>
			<FormField label="Responsable" htmlFor="equipo-responsable" hint="opcional">
				<Select
					inputId="equipo-responsable"
					bind:value={formResponsableId}
					placeholder="Sin responsable"
					disabled={!formDepartamentoId}
					options={responsablesFormulario.map((item) => ({
						value: item.id,
						label: `${item.nombre_completo} — ${item.cargo}${item.activo ? '' : ' (inactivo)'}`
					}))}
				/>
			</FormField>
			<FormField label="Fecha de adquisición" htmlFor="equipo-fecha-adquisicion">
				<Input inputId="equipo-fecha-adquisicion" type="date" bind:value={formFechaAdquisicion} />
			</FormField>
			<FormField label="Fin de garantía" htmlFor="equipo-fecha-garantia">
				<Input inputId="equipo-fecha-garantia" type="date" bind:value={formFechaGarantia} />
			</FormField>
			<FormField label="Próximo mantenimiento" htmlFor="equipo-fecha-mantenimiento">
				<Input
					inputId="equipo-fecha-mantenimiento"
					type="date"
					bind:value={formFechaMantenimiento}
				/>
			</FormField>
			<FormField
				label="Observaciones"
			 htmlFor="equipo-observaciones"
				hint="opcional"
				class="sm:col-span-2 lg:col-span-3"
			>
				<Textarea inputId="equipo-observaciones" bind:value={formObservaciones} maxlength={2000} rows={2} />
			</FormField>

			<div class="flex flex-wrap justify-end gap-3 sm:col-span-2 lg:col-span-3">
				<Button type="button" variant="outline" disabled={saving} onclick={() => (editOpen = false)}>
					Cancelar
				</Button>
				<Button type="submit" loading={saving}>Guardar cambios</Button>
			</div>
		</form>
	</Dialog>

	<ConfirmDialog
		bind:open={bajaOpen}
		title="Dar de baja el equipo"
		message="El equipo pasará a estado «Dado de baja». Esta acción es terminal: no podrá volver a editarse ni recibir observaciones, pero su información y su historial completo se conservarán."
		confirmLabel="Confirmar baja"
		confirmText="Confirmo que deseo dar de baja este equipo"
		onconfirm={handleConfirmBaja}
	/>
{/if}
