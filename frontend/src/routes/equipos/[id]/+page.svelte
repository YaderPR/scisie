<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import AppHeader from '../../../lib/components/AppHeader.svelte';
	import {
		ApiError,
		ESTADO_LABELS,
		EQUIPO_ESTADOS,
		MOVIMIENTO_TIPOS,
		TIPO_MOVIMIENTO_LABELS,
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
		type CurrentUserResponse,
		type Departamento,
		type Equipo,
		type EquipoEstado,
		type EquipoPayload,
		type Movimiento,
		type MovimientoTipo,
		type Responsable,
		type Ubicacion
	} from '../../../lib/api/client';
	import { clearLocalSession } from '../../../lib/auth/oidc';
	import { loadSessionOrRedirect } from '../../../lib/auth/session';

	type PageStatus = 'loading' | 'ready' | 'forbidden' | 'error' | 'notfound';

	const ESTADOS_FORMULARIO = EQUIPO_ESTADOS.filter((item) => item.value !== 'dado_de_baja');

	const equipoId = $derived(page.params.id ?? '');

	let status = $state<PageStatus>('loading');
	let session = $state<CurrentUserResponse | null>(null);
	let pageError = $state('');
	let successMessage = $state('');
	let actionError = $state('');

	let equipo = $state<Equipo | null>(null);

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
	let bajaConfirmada = $state(false);
	let dandoDeBaja = $state(false);
	let bajaError = $state('');

	const canEdit = $derived(Boolean(session?.permisos?.includes('equipos.editar')));
	const canDarDeBaja = $derived(Boolean(session?.permisos?.includes('equipos.dar_baja')));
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
		status = 'loading';
		pageError = '';
		successMessage = '';
		actionError = '';
		try {
			const current = await loadSessionOrRedirect();
			if (!current) return;
			session = current;
			if (!current.permisos?.includes('equipos.ver')) {
				pageError = 'No tienes permiso para consultar este equipo.';
				status = 'forbidden';
				return;
			}
			if (!equipoId) {
				pageError = 'El equipo no existe.';
				status = 'notfound';
				return;
			}
			await Promise.all([refreshCatalogs(), refreshEquipo(), refreshMovimientos()]);
			status = 'ready';
		} catch (error) {
			status = handleLoadError(error);
		}
	}

	function handleLoadError(error: unknown): PageStatus {
		if (error instanceof ApiError) {
			if (error.status === 403) {
				pageError =
					error.message === 'usuario inactivo'
						? 'Tu usuario está inactivo; no puedes acceder al sistema.'
						: error.message;
				return 'forbidden';
			}
			if (error.status === 404) {
				pageError = 'El equipo no existe o fue eliminado.';
				return 'notfound';
			}
			if (error.message === 'usuario inactivo') {
				pageError = 'Tu usuario está inactivo; no puedes acceder al sistema.';
				return 'forbidden';
			}
			pageError = error.message;
			return 'error';
		}
		pageError = 'No se pudo cargar el detalle del equipo. Inténtalo de nuevo.';
		return 'error';
	}

	async function handleActionError(error: unknown): Promise<boolean> {
		if (!(error instanceof ApiError)) return false;
		if (error.status === 401) {
			await clearLocalSession();
			await goto('/login?error=1', { replace: true });
			return true;
		}
		if (error.status === 403 && error.message === 'usuario inactivo') {
			pageError = 'Tu usuario está inactivo; no puedes acceder al sistema.';
			status = 'forbidden';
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
				movError =
					error instanceof Error
						? error.message
						: 'No se pudo cargar el historial de movimientos.';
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
		actionError = '';
		successMessage = '';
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
		bajaOpen = false;
		editOpen = true;
	}

	function closeEdit() {
		if (saving) return;
		editOpen = false;
		editError = '';
	}

	function handleDepartamentoChange() {
		if (
			formResponsableId &&
			!responsables.some(
				(item) =>
					item.id === formResponsableId && item.departamento_id === formDepartamentoId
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
		if (
			formFechaAdquisicion &&
			formFechaGarantia &&
			formFechaGarantia < formFechaAdquisicion
		) {
			return 'La fecha de fin de garantía no puede ser anterior a la fecha de adquisición.';
		}
		return '';
	}

	async function handleEditSubmit(event: SubmitEvent) {
		event.preventDefault();
		editError = '';
		actionError = '';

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
			successMessage = `Equipo «${equipo.nombre}» actualizado.`;
			movPagina = 1;
			await refreshMovimientos();
		} catch (error) {
			if (!(await handleActionError(error))) {
				editError =
					error instanceof Error
						? error.message
						: 'No se pudo actualizar el equipo. Inténtalo de nuevo.';
			}
		} finally {
			saving = false;
		}
	}

	async function handleAddObservation(event: SubmitEvent) {
		event.preventDefault();
		observacionError = '';
		actionError = '';
		successMessage = '';

		const texto = observacionTexto.trim();
		if (!texto) {
			observacionError = 'La observación es obligatoria.';
			return;
		}

		guardandoObservacion = true;
		try {
			await agregarObservacionEquipo(equipoId, texto);
			observacionTexto = '';
			successMessage = 'Observación registrada en el historial.';
			await Promise.all([refreshEquipo(), refreshMovimientos()]);
		} catch (error) {
			if (!(await handleActionError(error))) {
				observacionError =
					error instanceof Error
						? error.message
						: 'No se pudo registrar la observación. Inténtalo de nuevo.';
			}
		} finally {
			guardandoObservacion = false;
		}
	}

	function openBaja() {
		if (!puedeDarDeBaja) return;
		bajaOpen = true;
		bajaConfirmada = false;
		bajaError = '';
		actionError = '';
		successMessage = '';
		editOpen = false;
	}

	function closeBaja() {
		if (dandoDeBaja) return;
		bajaOpen = false;
		bajaConfirmada = false;
		bajaError = '';
	}

	async function handleConfirmBaja() {
		if (!bajaConfirmada || dandoDeBaja) return;
		bajaError = '';
		dandoDeBaja = true;
		try {
			equipo = await darDeBajaEquipo(equipoId);
			bajaOpen = false;
			bajaConfirmada = false;
			editOpen = false;
			successMessage = `Equipo «${equipo.nombre}» dado de baja. Su historial se conserva.`;
			movPagina = 1;
			await refreshMovimientos();
		} catch (error) {
			if (!(await handleActionError(error))) {
				bajaError =
					error instanceof Error
						? error.message
						: 'No se pudo dar de baja el equipo. Inténtalo de nuevo.';
			}
		} finally {
			dandoDeBaja = false;
		}
	}

	function estadoBadgeClass(estado: EquipoEstado): string {
		switch (estado) {
			case 'operativo':
				return 'bg-emerald-50 text-emerald-700 ring-emerald-200';
			case 'en_reparacion':
				return 'bg-amber-50 text-amber-800 ring-amber-200';
			case 'en_almacen':
				return 'bg-sky-50 text-sky-700 ring-sky-200';
			case 'dado_de_baja':
				return 'bg-red-50 text-red-700 ring-red-200';
		}
	}

	function formatDateTime(value: string | null): string {
		if (!value) return '—';
		const date = new Date(value);
		if (Number.isNaN(date.getTime())) return value;
		return date.toLocaleString('es-EC', { dateStyle: 'medium', timeStyle: 'short' });
	}

	function movimientoCambio(item: Movimiento): string {
		if (item.tipo === 'observacion') return item.observaciones || '—';
		const anterior = item.valor_anterior || '—';
		const nuevo = item.valor_nuevo || '—';
		return `${anterior} → ${nuevo}`;
	}
</script>

<svelte:head>
	<title>Detalle de equipo — SCISIE</title>
</svelte:head>

<div class="min-h-screen bg-slate-100">
	{#if session && status !== 'loading'}
		<AppHeader {session} current="equipos" />
	{/if}

	<main class="mx-auto max-w-7xl px-6 py-8">
		{#if status === 'loading'}
			<section class="rounded-xl bg-white p-8 shadow-sm">
				<p class="text-sm font-semibold tracking-wide text-sky-700 uppercase">SCISIE</p>
				<h1 class="mt-2 text-2xl font-bold text-slate-900">Cargando equipo…</h1>
				<p class="mt-3 text-slate-600">Verificando sesión y permisos en authz-service.</p>
			</section>
		{:else if status === 'forbidden'}
			<section class="rounded-xl bg-white p-8 shadow-sm">
				<p class="text-sm font-semibold tracking-wide text-sky-700 uppercase">SCISIE</p>
				<h1 class="mt-2 text-2xl font-bold text-slate-900">Acceso denegado</h1>
				<p role="alert" class="mt-3 rounded-lg border border-red-200 bg-red-50 px-3 py-2 text-red-700">
					{pageError}
				</p>
				<a
					href="/equipos"
					class="mt-6 inline-block rounded-lg border border-slate-300 bg-white px-4 py-2.5 font-medium text-slate-800 transition hover:bg-slate-50"
				>
					Volver a equipos
				</a>
			</section>
		{:else if status === 'notfound'}
			<section class="rounded-xl bg-white p-8 shadow-sm">
				<p class="text-sm font-semibold tracking-wide text-sky-700 uppercase">SCISIE</p>
				<h1 class="mt-2 text-2xl font-bold text-slate-900">Equipo no encontrado</h1>
				<p role="alert" class="mt-3 rounded-lg border border-red-200 bg-red-50 px-3 py-2 text-red-700">
					{pageError}
				</p>
				<a
					href="/equipos"
					class="mt-6 inline-block rounded-lg bg-sky-700 px-4 py-2.5 font-medium text-white transition hover:bg-sky-800"
				>
					Volver a equipos
				</a>
			</section>
		{:else if status === 'error'}
			<section class="rounded-xl bg-white p-8 shadow-sm">
				<p class="text-sm font-semibold tracking-wide text-sky-700 uppercase">SCISIE</p>
				<h1 class="mt-2 text-2xl font-bold text-slate-900">No se pudo cargar el equipo</h1>
				<p role="alert" class="mt-3 rounded-lg border border-red-200 bg-red-50 px-3 py-2 text-red-700">
					{pageError}
				</p>
				<button
					type="button"
					onclick={load}
					class="mt-6 rounded-lg bg-sky-700 px-4 py-2.5 font-medium text-white transition hover:bg-sky-800"
				>
					Reintentar
				</button>
			</section>
		{:else if status === 'ready' && session && equipo}
			<section class="rounded-xl bg-white p-6 shadow-sm">
				<div class="flex flex-wrap items-start justify-between gap-4">
					<div>
						<a href="/equipos" class="text-sm font-medium text-sky-700 hover:text-sky-900">
							← Volver a equipos
						</a>
						<p class="mt-3 text-sm font-semibold tracking-wide text-sky-700 uppercase">
							<span class="font-mono">{equipo.codigo_patrimonial}</span>
						</p>
						<h1 class="mt-1 text-2xl font-bold text-slate-900">{equipo.nombre}</h1>
						<div class="mt-2 flex flex-wrap items-center gap-2">
							<span
								class="inline-block rounded-full px-2 py-0.5 text-xs font-medium ring-1 {estadoBadgeClass(
									equipo.estado
								)}"
							>
								{ESTADO_LABELS[equipo.estado]}
							</span>
							<span class="text-sm text-slate-600">
								Último movimiento: {formatDateTime(equipo.ultimo_movimiento_en)}
							</span>
						</div>
					</div>
					<div class="flex flex-wrap gap-3">
						{#if puedeEditarEquipo}
							<button
								type="button"
								onclick={openEdit}
								class="rounded-lg border border-slate-300 bg-white px-4 py-2.5 font-medium text-slate-800 transition hover:bg-slate-50"
							>
								Editar equipo
							</button>
						{/if}
						{#if puedeDarDeBaja}
							<button
								type="button"
								onclick={openBaja}
								class="rounded-lg border border-red-300 bg-white px-4 py-2.5 font-medium text-red-700 transition hover:bg-red-50"
							>
								Dar de baja
							</button>
						{/if}
					</div>
				</div>

				{#if esBaja}
					<p
						class="mt-4 rounded-lg border border-slate-300 bg-slate-50 px-3 py-2 text-sm text-slate-700"
					>
						Este equipo está dado de baja. Su información y su historial se conservan en modo de
						solo lectura.
					</p>
				{/if}

				{#if successMessage}
					<p
						role="status"
						class="mt-4 rounded-lg border border-emerald-200 bg-emerald-50 px-3 py-2 text-sm text-emerald-800"
					>
						{successMessage}
					</p>
				{/if}
				{#if actionError}
					<p
						role="alert"
						class="mt-4 rounded-lg border border-red-200 bg-red-50 px-3 py-2 text-sm text-red-700"
					>
						{actionError}
					</p>
				{/if}

				{#if bajaOpen}
					<div class="mt-5 rounded-xl border border-red-300 bg-red-50 p-5">
						<h2 class="text-lg font-semibold text-red-900">Dar de baja el equipo</h2>
						<p class="mt-2 text-sm text-red-900">
							El equipo pasará a estado «Dado de baja». Esta acción es terminal: no podrá volver a
							editarse ni recibir observaciones, pero su información y su historial completo se
							conservarán.
						</p>
						{#if bajaError}
							<p
								role="alert"
								class="mt-3 rounded-lg border border-red-200 bg-white px-3 py-2 text-sm text-red-700"
							>
								{bajaError}
							</p>
						{/if}
						<label class="mt-3 flex items-start gap-2 text-sm font-medium text-red-900">
							<input id="baja-confirmar" type="checkbox" class="mt-0.5" bind:checked={bajaConfirmada} />
							<span>Confirmo que deseo dar de baja este equipo</span>
						</label>
						<div class="mt-4 flex flex-wrap gap-3">
							<button
								type="button"
								onclick={handleConfirmBaja}
								disabled={!bajaConfirmada || dandoDeBaja}
								class="rounded-lg bg-red-700 px-4 py-2.5 font-medium text-white transition hover:bg-red-800 disabled:cursor-not-allowed disabled:opacity-60"
							>
								{dandoDeBaja ? 'Procesando…' : 'Confirmar baja'}
							</button>
							<button
								type="button"
								onclick={closeBaja}
								disabled={dandoDeBaja}
								class="rounded-lg border border-slate-300 bg-white px-4 py-2.5 font-medium text-slate-800 transition hover:bg-slate-50 disabled:cursor-not-allowed disabled:opacity-60"
							>
								Cancelar
							</button>
						</div>
					</div>
				{/if}

				{#if editOpen}
					<form
						onsubmit={handleEditSubmit}
						class="mt-6 space-y-5 rounded-xl border border-slate-200 bg-slate-50 p-5"
					>
						<h2 class="text-lg font-semibold text-slate-900">Editar equipo</h2>
						<p class="text-sm text-slate-600">
							Los cambios de estado, ubicación, departamento o responsable generan automáticamente
							un movimiento en el historial dentro de la misma transacción.
						</p>

						{#if editError}
							<p
								role="alert"
								class="rounded-lg border border-red-200 bg-red-50 px-3 py-2 text-sm text-red-700"
							>
								{editError}
							</p>
						{/if}

						<div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
							<div>
								<label for="equipo-codigo" class="block text-sm font-medium text-slate-700">
									Código patrimonial
								</label>
								<input
									id="equipo-codigo"
									type="text"
									bind:value={formCodigo}
									required
									maxlength="80"
									class="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-slate-900 focus:border-sky-600 focus:outline-none"
								/>
							</div>
							<div class="sm:col-span-2">
								<label for="equipo-nombre" class="block text-sm font-medium text-slate-700">
									Nombre
								</label>
								<input
									id="equipo-nombre"
									type="text"
									bind:value={formNombre}
									required
									maxlength="160"
									class="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-slate-900 focus:border-sky-600 focus:outline-none"
								/>
							</div>
							<div>
								<label for="equipo-categoria" class="block text-sm font-medium text-slate-700">
									Categoría
								</label>
								<select
									id="equipo-categoria"
									bind:value={formCategoriaId}
									required
									class="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-slate-900 focus:border-sky-600 focus:outline-none"
								>
									<option value="">Selecciona una categoría</option>
									{#each categoriasFormulario as categoria (categoria.id)}
										<option value={categoria.id}>
											{categoria.nombre}{categoria.activo ? '' : ' (inactiva)'}
										</option>
									{/each}
								</select>
							</div>
							<div>
								<label for="equipo-marca" class="block text-sm font-medium text-slate-700">
									Marca <span class="font-normal text-slate-500">(opcional)</span>
								</label>
								<input
									id="equipo-marca"
									type="text"
									bind:value={formMarca}
									maxlength="120"
									class="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-slate-900 focus:border-sky-600 focus:outline-none"
								/>
							</div>
							<div>
								<label for="equipo-modelo" class="block text-sm font-medium text-slate-700">
									Modelo <span class="font-normal text-slate-500">(opcional)</span>
								</label>
								<input
									id="equipo-modelo"
									type="text"
									bind:value={formModelo}
									maxlength="120"
									class="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-slate-900 focus:border-sky-600 focus:outline-none"
								/>
							</div>
							<div>
								<label for="equipo-estado" class="block text-sm font-medium text-slate-700">
									Estado
								</label>
								<select
									id="equipo-estado"
									bind:value={formEstado}
									class="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-slate-900 focus:border-sky-600 focus:outline-none"
								>
									{#each ESTADOS_FORMULARIO as estado (estado.value)}
										<option value={estado.value}>{estado.label}</option>
									{/each}
								</select>
							</div>
							<div>
								<label for="equipo-ubicacion" class="block text-sm font-medium text-slate-700">
									Ubicación
								</label>
								<select
									id="equipo-ubicacion"
									bind:value={formUbicacionId}
									required
									class="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-slate-900 focus:border-sky-600 focus:outline-none"
								>
									<option value="">Selecciona una ubicación</option>
									{#each ubicacionesFormulario as ubicacion (ubicacion.id)}
										<option value={ubicacion.id}>
											{ubicacion.nombre} ({ubicacion.edificio}){ubicacion.activo ? '' : ' (inactiva)'}
										</option>
									{/each}
								</select>
							</div>
							<div>
								<label for="equipo-departamento" class="block text-sm font-medium text-slate-700">
									Departamento
								</label>
								<select
									id="equipo-departamento"
									bind:value={formDepartamentoId}
									onchange={handleDepartamentoChange}
									required
									class="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-slate-900 focus:border-sky-600 focus:outline-none"
								>
									<option value="">Selecciona un departamento</option>
									{#each departamentosFormulario as departamento (departamento.id)}
										<option value={departamento.id}>
											{departamento.nombre}{departamento.activo ? '' : ' (inactivo)'}
										</option>
									{/each}
								</select>
							</div>
							<div>
								<label for="equipo-responsable" class="block text-sm font-medium text-slate-700">
									Responsable <span class="font-normal text-slate-500">(opcional)</span>
								</label>
								<select
									id="equipo-responsable"
									bind:value={formResponsableId}
									disabled={!formDepartamentoId}
									class="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-slate-900 focus:border-sky-600 focus:outline-none disabled:bg-slate-100"
								>
									<option value="">Sin responsable</option>
									{#each responsablesFormulario as responsable (responsable.id)}
										<option value={responsable.id}>
											{responsable.nombre_completo} — {responsable.cargo}{responsable.activo
												? ''
												: ' (inactivo)'}
										</option>
									{/each}
								</select>
							</div>
							<div>
								<label for="equipo-fecha-adquisicion" class="block text-sm font-medium text-slate-700">
									Fecha de adquisición
								</label>
								<input
									id="equipo-fecha-adquisicion"
									type="date"
									bind:value={formFechaAdquisicion}
									class="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-slate-900 focus:border-sky-600 focus:outline-none"
								/>
							</div>
							<div>
								<label for="equipo-fecha-garantia" class="block text-sm font-medium text-slate-700">
									Fin de garantía
								</label>
								<input
									id="equipo-fecha-garantia"
									type="date"
									bind:value={formFechaGarantia}
									class="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-slate-900 focus:border-sky-600 focus:outline-none"
								/>
							</div>
							<div>
								<label
									for="equipo-fecha-mantenimiento"
									class="block text-sm font-medium text-slate-700"
								>
									Próximo mantenimiento
								</label>
								<input
									id="equipo-fecha-mantenimiento"
									type="date"
									bind:value={formFechaMantenimiento}
									class="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-slate-900 focus:border-sky-600 focus:outline-none"
								/>
							</div>
							<div class="sm:col-span-2 lg:col-span-3">
								<label for="equipo-observaciones" class="block text-sm font-medium text-slate-700">
									Observaciones <span class="font-normal text-slate-500">(opcional)</span>
								</label>
								<textarea
									id="equipo-observaciones"
									bind:value={formObservaciones}
									rows="2"
									maxlength="2000"
									class="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-slate-900 focus:border-sky-600 focus:outline-none"
								></textarea>
							</div>
						</div>

						<div class="flex flex-wrap gap-3">
							<button
								type="submit"
								disabled={saving}
								class="rounded-lg bg-sky-700 px-4 py-2.5 font-medium text-white transition hover:bg-sky-800 disabled:cursor-not-allowed disabled:opacity-60"
							>
								{saving ? 'Guardando…' : 'Guardar cambios'}
							</button>
							<button
								type="button"
								onclick={closeEdit}
								disabled={saving}
								class="rounded-lg border border-slate-300 bg-white px-4 py-2.5 font-medium text-slate-800 transition hover:bg-slate-50 disabled:cursor-not-allowed disabled:opacity-60"
							>
								Cancelar
							</button>
						</div>
					</form>
				{/if}

				<h2 class="mt-8 text-lg font-semibold text-slate-900">Información del equipo</h2>
				<dl class="mt-3 grid gap-4 rounded-xl border border-slate-200 bg-slate-50 p-4 sm:grid-cols-2 lg:grid-cols-3">
					<div>
						<dt class="text-xs font-semibold tracking-wide text-slate-500 uppercase">Categoría</dt>
						<dd class="mt-1 text-sm text-slate-900">
							{equipo.categoria_nombre}{equipo.categoria_activa ? '' : ' (inactiva)'}
						</dd>
					</div>
					<div>
						<dt class="text-xs font-semibold tracking-wide text-slate-500 uppercase">Marca</dt>
						<dd class="mt-1 text-sm text-slate-900">{equipo.marca || '—'}</dd>
					</div>
					<div>
						<dt class="text-xs font-semibold tracking-wide text-slate-500 uppercase">Modelo</dt>
						<dd class="mt-1 text-sm text-slate-900">{equipo.modelo || '—'}</dd>
					</div>
					<div>
						<dt class="text-xs font-semibold tracking-wide text-slate-500 uppercase">Ubicación</dt>
						<dd class="mt-1 text-sm text-slate-900">
							{equipo.ubicacion_nombre} ({equipo.ubicacion_edificio}){equipo.ubicacion_activa
								? ''
								: ' (inactiva)'}
						</dd>
					</div>
					<div>
						<dt class="text-xs font-semibold tracking-wide text-slate-500 uppercase">
							Departamento
						</dt>
						<dd class="mt-1 text-sm text-slate-900">
							{equipo.departamento_nombre}{equipo.departamento_activo ? '' : ' (inactivo)'}
						</dd>
					</div>
					<div>
						<dt class="text-xs font-semibold tracking-wide text-slate-500 uppercase">
							Responsable
						</dt>
						<dd class="mt-1 text-sm text-slate-900">
							{#if equipo.responsable_id}
								{equipo.responsable_nombre}{equipo.responsable_activo ? '' : ' (inactivo)'}
							{:else}
								Sin responsable
							{/if}
						</dd>
					</div>
					<div>
						<dt class="text-xs font-semibold tracking-wide text-slate-500 uppercase">
							Fecha de adquisición
						</dt>
						<dd class="mt-1 text-sm text-slate-900">{equipo.fecha_adquisicion || '—'}</dd>
					</div>
					<div>
						<dt class="text-xs font-semibold tracking-wide text-slate-500 uppercase">
							Fin de garantía
						</dt>
						<dd class="mt-1 text-sm text-slate-900">{equipo.fecha_fin_garantia || '—'}</dd>
					</div>
					<div>
						<dt class="text-xs font-semibold tracking-wide text-slate-500 uppercase">
							Próximo mantenimiento
						</dt>
						<dd class="mt-1 text-sm text-slate-900">
							{equipo.fecha_proximo_mantenimiento || '—'}
						</dd>
					</div>
					<div class="sm:col-span-2 lg:col-span-3">
						<dt class="text-xs font-semibold tracking-wide text-slate-500 uppercase">
							Observaciones
						</dt>
						<dd class="mt-1 text-sm whitespace-pre-line text-slate-900">
							{equipo.observaciones || '—'}
						</dd>
					</div>
					<div>
						<dt class="text-xs font-semibold tracking-wide text-slate-500 uppercase">
							Último movimiento
						</dt>
						<dd class="mt-1 text-sm text-slate-900">
							{formatDateTime(equipo.ultimo_movimiento_en)}
						</dd>
					</div>
					<div>
						<dt class="text-xs font-semibold tracking-wide text-slate-500 uppercase">
							Registrado por
						</dt>
						<dd class="mt-1 font-mono text-xs break-all text-slate-700">
							{equipo.creado_por_sub || '—'}
						</dd>
					</div>
					<div>
						<dt class="text-xs font-semibold tracking-wide text-slate-500 uppercase">
							Última modificación
						</dt>
						<dd class="mt-1 font-mono text-xs break-all text-slate-700">
							{equipo.actualizado_por_sub || '—'}
						</dd>
					</div>
				</dl>

				{#if puedeEditarEquipo}
					<form
						onsubmit={handleAddObservation}
						class="mt-6 rounded-xl border border-slate-200 bg-slate-50 p-4"
					>
						<h2 class="text-lg font-semibold text-slate-900">Agregar observación al historial</h2>
						<p class="mt-1 text-sm text-slate-600">
							La nota se guarda como movimiento de tipo «Observación» sin modificar los datos del
							equipo.
						</p>
						{#if observacionError}
							<p
								role="alert"
								class="mt-3 rounded-lg border border-red-200 bg-red-50 px-3 py-2 text-sm text-red-700"
							>
								{observacionError}
							</p>
						{/if}
						<label for="observacion-texto" class="mt-3 block text-sm font-medium text-slate-700">
							Observación
						</label>
						<textarea
							id="observacion-texto"
							bind:value={observacionTexto}
							rows="2"
							maxlength="1000"
							class="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-slate-900 focus:border-sky-600 focus:outline-none"
						></textarea>
						<button
							type="submit"
							disabled={guardandoObservacion}
							class="mt-3 rounded-lg bg-sky-700 px-4 py-2.5 font-medium text-white transition hover:bg-sky-800 disabled:cursor-not-allowed disabled:opacity-60"
						>
							{guardandoObservacion ? 'Registrando…' : 'Registrar observación'}
						</button>
					</form>
				{/if}

				<div class="mt-8 flex flex-wrap items-end justify-between gap-3">
					<div>
						<h2 class="text-lg font-semibold text-slate-900">Historial de movimientos</h2>
						<p class="text-sm text-slate-600">
							{movTotal} {movTotal === 1 ? 'movimiento registrado' : 'movimientos registrados'}, del
							más reciente al más antiguo.
						</p>
					</div>
					<p class="text-sm text-slate-600" data-testid="historial-paginacion">
						{#if movTotalPaginas > 0}
							Página {movPagina} de {movTotalPaginas}
						{:else}
							Sin resultados
						{/if}
					</p>
				</div>

				<form
					onsubmit={(event) => {
						event.preventDefault();
						void applyHistoryFilters();
					}}
					class="mt-4 grid gap-4 rounded-xl border border-slate-200 bg-slate-50 p-4 sm:grid-cols-2 lg:grid-cols-4"
				>
					<div>
						<label for="historial-tipo" class="block text-sm font-medium text-slate-700">
							Tipo de movimiento
						</label>
						<select
							id="historial-tipo"
							bind:value={movFilterTipo}
							class="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-slate-900 focus:border-sky-600 focus:outline-none"
						>
							<option value="">Todos</option>
							{#each MOVIMIENTO_TIPOS as tipo (tipo.value)}
								<option value={tipo.value}>{tipo.label}</option>
							{/each}
						</select>
					</div>
					<div>
						<label for="historial-desde" class="block text-sm font-medium text-slate-700">
							Desde
						</label>
						<input
							id="historial-desde"
							type="date"
							bind:value={movFilterDesde}
							class="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-slate-900 focus:border-sky-600 focus:outline-none"
						/>
					</div>
					<div>
						<label for="historial-hasta" class="block text-sm font-medium text-slate-700">
							Hasta
						</label>
						<input
							id="historial-hasta"
							type="date"
							bind:value={movFilterHasta}
							class="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-slate-900 focus:border-sky-600 focus:outline-none"
						/>
					</div>
					<div class="flex flex-wrap items-end gap-2">
						<button
							type="submit"
							disabled={loadingMovimientos}
							class="rounded-lg bg-sky-700 px-4 py-2 font-medium text-white transition hover:bg-sky-800 disabled:cursor-not-allowed disabled:opacity-60"
						>
							Filtrar historial
						</button>
						<button
							type="button"
							onclick={clearHistoryFilters}
							disabled={loadingMovimientos}
							class="rounded-lg border border-slate-300 bg-white px-4 py-2 font-medium text-slate-800 transition hover:bg-slate-50 disabled:cursor-not-allowed disabled:opacity-60"
						>
							Limpiar
						</button>
					</div>
				</form>

				{#if movError}
					<p
						role="alert"
						class="mt-3 rounded-lg border border-red-200 bg-red-50 px-3 py-2 text-sm text-red-700"
					>
						{movError}
					</p>
				{/if}

				<div class="mt-3 overflow-x-auto">
					<table class="w-full min-w-[760px] border-collapse text-left text-sm">
						<thead>
							<tr class="border-b border-slate-200 text-xs tracking-wide text-slate-500 uppercase">
								<th scope="col" class="px-3 py-2 font-semibold">Fecha y hora</th>
								<th scope="col" class="px-3 py-2 font-semibold">Tipo</th>
								<th scope="col" class="px-3 py-2 font-semibold">Cambio u observación</th>
								<th scope="col" class="px-3 py-2 font-semibold">Usuario</th>
							</tr>
						</thead>
						<tbody>
							{#each movimientos as movimiento (movimiento.id)}
								<tr class="border-b border-slate-100 align-top">
									<td class="px-3 py-3 text-slate-700">{formatDateTime(movimiento.creado_en)}</td>
									<td class="px-3 py-3">
										<span
											class="inline-block rounded-full bg-slate-100 px-2 py-0.5 text-xs font-medium text-slate-700 ring-1 ring-slate-200"
										>
											{TIPO_MOVIMIENTO_LABELS[movimiento.tipo as MovimientoTipo] ?? movimiento.tipo}
										</span>
									</td>
									<td class="px-3 py-3 text-slate-900">{movimientoCambio(movimiento)}</td>
									<td class="px-3 py-3 font-mono text-xs break-all text-slate-600">
										{movimiento.usuario_sub}
									</td>
								</tr>
							{:else}
								<tr>
									<td colspan="4" class="px-3 py-8 text-center text-slate-500">
										{#if loadingMovimientos}
											Cargando historial…
										{:else if movFilterTipo || movFilterDesde || movFilterHasta}
											No hay movimientos que coincidan con los filtros.
										{:else}
											Sin movimientos registrados.
										{/if}
									</td>
								</tr>
							{/each}
						</tbody>
					</table>
				</div>

				<div class="mt-4 flex flex-wrap items-center justify-end gap-2">
					<button
						type="button"
						onclick={() => goToMovementPage(movPagina - 1)}
						disabled={movPagina <= 1 || loadingMovimientos}
						class="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-sm font-medium text-slate-800 transition hover:bg-slate-50 disabled:cursor-not-allowed disabled:opacity-60"
					>
						Anterior
					</button>
					<button
						type="button"
						onclick={() => goToMovementPage(movPagina + 1)}
						disabled={movPagina >= movTotalPaginas || loadingMovimientos}
						class="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-sm font-medium text-slate-800 transition hover:bg-slate-50 disabled:cursor-not-allowed disabled:opacity-60"
					>
						Siguiente
					</button>
				</div>
			</section>
		{/if}
	</main>
</div>
