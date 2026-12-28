<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import AppHeader from '../../lib/components/AppHeader.svelte';
	import {
		ApiError,
		ESTADO_LABELS,
		EQUIPO_ESTADOS,
		createEquipo,
		listCategorias,
		listDepartamentos,
		listEquipos,
		listResponsables,
		listUbicaciones,
		type Categoria,
		type CurrentUserResponse,
		type Departamento,
		type Equipo,
		type EquipoEstado,
		type EquipoPage,
		type EquipoPayload,
		type Responsable,
		type Ubicacion
	} from '../../lib/api/client';
	import { clearLocalSession } from '../../lib/auth/oidc';
	import { loadSessionOrRedirect } from '../../lib/auth/session';

	type PageStatus = 'loading' | 'ready' | 'forbidden' | 'error';

	const COLUMNS: { key: string; label: string }[] = [
		{ key: 'codigo_patrimonial', label: 'Código patrimonial' },
		{ key: 'nombre', label: 'Nombre' },
		{ key: 'categoria', label: 'Categoría' },
		{ key: 'marca', label: 'Marca' },
		{ key: 'modelo', label: 'Modelo' },
		{ key: 'estado', label: 'Estado' },
		{ key: 'ubicacion', label: 'Ubicación' },
		{ key: 'departamento', label: 'Departamento' },
		{ key: 'responsable', label: 'Responsable' },
		{ key: 'fecha_adquisicion', label: 'Adquisición' },
		{ key: 'ultimo_movimiento_en', label: 'Último movimiento' }
	];

	const ESTADOS_FORMULARIO = EQUIPO_ESTADOS.filter((item) => item.value !== 'dado_de_baja');

	let status = $state<PageStatus>('loading');
	let session = $state<CurrentUserResponse | null>(null);
	let pageError = $state('');
	let successMessage = $state('');

	let equipos = $state<Equipo[]>([]);
	let total = $state(0);
	let pagina = $state(1);
	let porPagina = $state(10);
	let totalPaginas = $state(0);
	let listError = $state('');
	let loadingList = $state(false);

	let categorias = $state<Categoria[]>([]);
	let ubicaciones = $state<Ubicacion[]>([]);
	let departamentos = $state<Departamento[]>([]);
	let responsables = $state<Responsable[]>([]);

	let filterQ = $state('');
	let filterCategoriaId = $state('');
	let filterEstado = $state('');
	let filterUbicacionId = $state('');
	let filterDepartamentoId = $state('');
	let filterResponsableId = $state('');
	let sort = $state('codigo_patrimonial');
	let direction = $state<'asc' | 'desc'>('asc');

	let formOpen = $state(false);
	let submitting = $state(false);
	let formError = $state('');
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

	const canCreateEquipos = $derived(Boolean(session?.permisos?.includes('equipos.crear')));
	const categoriasActivas = $derived(categorias.filter((item) => item.activo));
	const ubicacionesActivas = $derived(ubicaciones.filter((item) => item.activo));
	const departamentosActivos = $derived(departamentos.filter((item) => item.activo));
	const responsablesFormulario = $derived(
		responsables.filter(
			(item) => item.activo && item.departamento_id === formDepartamentoId
		)
	);
	const faltanCatalogosActivos = $derived(
		categoriasActivas.length === 0 ||
			ubicacionesActivas.length === 0 ||
			departamentosActivos.length === 0
	);
	const canSubmit = $derived(!submitting && !faltanCatalogosActivos);

	onMount(() => {
		void load();
	});

	async function load() {
		status = 'loading';
		pageError = '';
		try {
			const current = await loadSessionOrRedirect();
			if (!current) return;
			session = current;
			if (!current.permisos?.includes('equipos.ver')) {
				pageError = 'No tienes permiso para consultar los equipos.';
				status = 'forbidden';
				return;
			}
			await Promise.all([refreshCatalogs(), refreshEquipos()]);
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
			if (error.message === 'usuario inactivo') {
				pageError = 'Tu usuario está inactivo; no puedes acceder al sistema.';
				return 'forbidden';
			}
			pageError = error.message;
			return 'error';
		}
		pageError = 'No se pudieron cargar los equipos. Inténtalo de nuevo.';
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
			formOpen = false;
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

	async function refreshEquipos() {
		loadingList = true;
		listError = '';
		try {
			const page = await listEquipos({
				q: filterQ,
				categoria_id: filterCategoriaId,
				estado: filterEstado,
				ubicacion_id: filterUbicacionId,
				departamento_id: filterDepartamentoId,
				responsable_id: filterResponsableId,
				orden: sort,
				direccion: direction,
				pagina,
				por_pagina: porPagina
			});
			applyPage(page);
		} catch (error) {
			if (!(await handleActionError(error))) {
				listError =
					error instanceof Error
						? error.message
						: 'No se pudo cargar el listado de equipos.';
			}
		} finally {
			loadingList = false;
		}
	}

	function applyPage(page: EquipoPage) {
		equipos = page.equipos;
		total = page.total;
		pagina = page.pagina;
		porPagina = page.por_pagina;
		totalPaginas = page.total_paginas;
	}

	async function applyFilters() {
		pagina = 1;
		successMessage = '';
		await refreshEquipos();
	}

	async function clearFilters() {
		filterQ = '';
		filterCategoriaId = '';
		filterEstado = '';
		filterUbicacionId = '';
		filterDepartamentoId = '';
		filterResponsableId = '';
		pagina = 1;
		successMessage = '';
		await refreshEquipos();
	}

	async function toggleSort(key: string) {
		if (sort === key) {
			direction = direction === 'asc' ? 'desc' : 'asc';
		} else {
			sort = key;
			direction = 'asc';
		}
		pagina = 1;
		successMessage = '';
		await refreshEquipos();
	}

	function ariaSort(key: string): 'ascending' | 'descending' | 'none' {
		if (sort !== key) return 'none';
		return direction === 'asc' ? 'ascending' : 'descending';
	}

	async function goToPage(next: number) {
		if (next < 1 || (totalPaginas > 0 && next > totalPaginas) || loadingList) return;
		pagina = next;
		successMessage = '';
		await refreshEquipos();
	}

	function resetForm() {
		formCodigo = '';
		formNombre = '';
		formCategoriaId = '';
		formMarca = '';
		formModelo = '';
		formEstado = 'operativo';
		formUbicacionId = '';
		formDepartamentoId = '';
		formResponsableId = '';
		formFechaAdquisicion = '';
		formFechaGarantia = '';
		formFechaMantenimiento = '';
		formObservaciones = '';
		formError = '';
	}

	function openCreate() {
		resetForm();
		successMessage = '';
		formOpen = true;
	}

	function closeForm() {
		if (submitting) return;
		formOpen = false;
		formError = '';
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

	function validateForm(): string {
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

	async function handleSubmit(event: SubmitEvent) {
		event.preventDefault();
		formError = '';

		const validation = validateForm();
		if (validation) {
			formError = validation;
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

		submitting = true;
		try {
			const created = await createEquipo(payload);
			formOpen = false;
			successMessage = `Equipo «${created.nombre}» creado con código ${created.codigo_patrimonial}.`;
			await refreshEquipos();
		} catch (error) {
			if (!(await handleActionError(error))) {
				formError =
					error instanceof Error
						? error.message
						: 'No se pudo crear el equipo. Inténtalo de nuevo.';
			}
		} finally {
			submitting = false;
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
</script>

<svelte:head>
	<title>Equipos — SCISIE</title>
</svelte:head>

<div class="min-h-screen bg-slate-100">
	{#if session && status !== 'loading'}
		<AppHeader {session} current="equipos" />
	{/if}

	<main class="mx-auto max-w-7xl px-6 py-8">
		{#if status === 'loading'}
			<section class="rounded-xl bg-white p-8 shadow-sm">
				<p class="text-sm font-semibold tracking-wide text-sky-700 uppercase">SCISIE</p>
				<h1 class="mt-2 text-2xl font-bold text-slate-900">Cargando equipos…</h1>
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
					href="/"
					class="mt-6 inline-block rounded-lg border border-slate-300 bg-white px-4 py-2.5 font-medium text-slate-800 transition hover:bg-slate-50"
				>
					Volver al inicio
				</a>
			</section>
		{:else if status === 'error'}
			<section class="rounded-xl bg-white p-8 shadow-sm">
				<p class="text-sm font-semibold tracking-wide text-sky-700 uppercase">SCISIE</p>
				<h1 class="mt-2 text-2xl font-bold text-slate-900">No se pudieron cargar los equipos</h1>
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
		{:else if status === 'ready' && session}
			<section class="rounded-xl bg-white p-6 shadow-sm">
				<div class="flex flex-wrap items-start justify-between gap-4">
					<div>
						<p class="text-sm font-semibold tracking-wide text-sky-700 uppercase">Inventario</p>
						<h1 class="mt-1 text-2xl font-bold text-slate-900">Equipos</h1>
						<p class="mt-2 max-w-2xl text-sm text-slate-600">
							Registro de equipos informáticos con búsqueda por texto, filtros combinables y orden por
							cualquier columna visible. Los equipos dados de baja se conservan con su historial.
						</p>
					</div>
					{#if canCreateEquipos}
						<button
							type="button"
							onclick={openCreate}
							class="rounded-lg bg-sky-700 px-4 py-2.5 font-medium text-white transition hover:bg-sky-800"
						>
							Nuevo equipo
						</button>
					{/if}
				</div>

				{#if successMessage}
					<p
						role="status"
						class="mt-4 rounded-lg border border-emerald-200 bg-emerald-50 px-3 py-2 text-sm text-emerald-800"
					>
						{successMessage}
					</p>
				{/if}

				{#if formOpen}
					<form
						onsubmit={handleSubmit}
						class="mt-6 space-y-5 rounded-xl border border-slate-200 bg-slate-50 p-5"
					>
						<h2 class="text-lg font-semibold text-slate-900">Nuevo equipo</h2>

						{#if formError}
							<p
								role="alert"
								class="rounded-lg border border-red-200 bg-red-50 px-3 py-2 text-sm text-red-700"
							>
								{formError}
							</p>
						{/if}

						{#if faltanCatalogosActivos}
							<p
								class="rounded-lg border border-amber-300 bg-amber-50 px-3 py-2 text-sm text-amber-900"
							>
								No hay categorías, ubicaciones y departamentos activos suficientes para registrar un
								equipo. Activa o crea los catálogos necesarios en «Catálogos».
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
									{#each categoriasActivas as categoria (categoria.id)}
										<option value={categoria.id}>{categoria.nombre}</option>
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
									{#each ubicacionesActivas as ubicacion (ubicacion.id)}
										<option value={ubicacion.id}>
											{ubicacion.nombre} ({ubicacion.edificio})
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
									{#each departamentosActivos as departamento (departamento.id)}
										<option value={departamento.id}>{departamento.nombre}</option>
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
											{responsable.nombre_completo} — {responsable.cargo}
										</option>
									{/each}
								</select>
								{#if formDepartamentoId && responsablesFormulario.length === 0}
									<p class="mt-1 text-xs text-slate-500">
										No hay responsables activos en este departamento.
									</p>
								{/if}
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
								disabled={!canSubmit}
								class="rounded-lg bg-sky-700 px-4 py-2.5 font-medium text-white transition hover:bg-sky-800 disabled:cursor-not-allowed disabled:opacity-60"
							>
								{submitting ? 'Guardando…' : 'Crear equipo'}
							</button>
							<button
								type="button"
								onclick={closeForm}
								disabled={submitting}
								class="rounded-lg border border-slate-300 bg-white px-4 py-2.5 font-medium text-slate-800 transition hover:bg-slate-50 disabled:cursor-not-allowed disabled:opacity-60"
							>
								Cancelar
							</button>
						</div>
					</form>
				{/if}

				<form
					onsubmit={(event) => {
						event.preventDefault();
						void applyFilters();
					}}
					class="mt-6 rounded-xl border border-slate-200 bg-slate-50 p-4"
				>
					<div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4">
						<div class="sm:col-span-2">
							<label for="equipos-buscar" class="block text-sm font-medium text-slate-700">
								Buscar
							</label>
							<input
								id="equipos-buscar"
								type="search"
								bind:value={filterQ}
								placeholder="Código, nombre, marca o modelo"
								maxlength="120"
								class="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-slate-900 focus:border-sky-600 focus:outline-none"
							/>
						</div>
						<div>
							<label for="equipos-filtro-categoria" class="block text-sm font-medium text-slate-700">
								Categoría
							</label>
							<select
								id="equipos-filtro-categoria"
								bind:value={filterCategoriaId}
								class="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-slate-900 focus:border-sky-600 focus:outline-none"
							>
								<option value="">Todas</option>
								{#each categorias as item (item.id)}
									<option value={item.id}>
										{item.nombre}{item.activo ? '' : ' (inactiva)'}
									</option>
								{/each}
							</select>
						</div>
						<div>
							<label for="equipos-filtro-estado" class="block text-sm font-medium text-slate-700">
								Estado
							</label>
							<select
								id="equipos-filtro-estado"
								bind:value={filterEstado}
								class="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-slate-900 focus:border-sky-600 focus:outline-none"
							>
								<option value="">Todos</option>
								{#each EQUIPO_ESTADOS as item (item.value)}
									<option value={item.value}>{item.label}</option>
								{/each}
							</select>
						</div>
						<div>
							<label for="equipos-filtro-ubicacion" class="block text-sm font-medium text-slate-700">
								Ubicación
							</label>
							<select
								id="equipos-filtro-ubicacion"
								bind:value={filterUbicacionId}
								class="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-slate-900 focus:border-sky-600 focus:outline-none"
							>
								<option value="">Todas</option>
								{#each ubicaciones as item (item.id)}
									<option value={item.id}>
										{item.nombre} ({item.edificio}){item.activo ? '' : ' (inactiva)'}
									</option>
								{/each}
							</select>
						</div>
						<div>
							<label
								for="equipos-filtro-departamento"
								class="block text-sm font-medium text-slate-700"
							>
								Departamento
							</label>
							<select
								id="equipos-filtro-departamento"
								bind:value={filterDepartamentoId}
								class="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-slate-900 focus:border-sky-600 focus:outline-none"
							>
								<option value="">Todos</option>
								{#each departamentos as item (item.id)}
									<option value={item.id}>
										{item.nombre}{item.activo ? '' : ' (inactivo)'}
									</option>
								{/each}
							</select>
						</div>
						<div>
							<label for="equipos-filtro-responsable" class="block text-sm font-medium text-slate-700">
								Responsable
							</label>
							<select
								id="equipos-filtro-responsable"
								bind:value={filterResponsableId}
								class="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-slate-900 focus:border-sky-600 focus:outline-none"
							>
								<option value="">Todos</option>
								{#each responsables as item (item.id)}
									<option value={item.id}>
										{item.nombre_completo}{item.activo ? '' : ' (inactivo)'}
									</option>
								{/each}
							</select>
						</div>
					</div>
					<div class="mt-4 flex flex-wrap gap-3">
						<button
							type="submit"
							disabled={loadingList}
							class="rounded-lg bg-sky-700 px-4 py-2 font-medium text-white transition hover:bg-sky-800 disabled:cursor-not-allowed disabled:opacity-60"
						>
							Aplicar filtros
						</button>
						<button
							type="button"
							onclick={clearFilters}
							disabled={loadingList}
							class="rounded-lg border border-slate-300 bg-white px-4 py-2 font-medium text-slate-800 transition hover:bg-slate-50 disabled:cursor-not-allowed disabled:opacity-60"
						>
							Limpiar filtros
						</button>
					</div>
				</form>

				<div class="mt-6 flex flex-wrap items-center justify-between gap-3">
					<h2 class="text-lg font-semibold text-slate-900">
						Listado ({total} {total === 1 ? 'equipo' : 'equipos'})
					</h2>
					<p class="text-sm text-slate-600" data-testid="equipos-paginacion">
						{#if totalPaginas > 0}
							Página {pagina} de {totalPaginas}
						{:else}
							Sin resultados
						{/if}
					</p>
				</div>

				{#if listError}
					<p
						role="alert"
						class="mt-3 rounded-lg border border-red-200 bg-red-50 px-3 py-2 text-sm text-red-700"
					>
						{listError}
					</p>
				{/if}

				<div class="mt-3 overflow-x-auto">
					<table class="w-full min-w-[1280px] border-collapse text-left text-sm">
						<thead>
							<tr class="border-b border-slate-200 text-xs tracking-wide text-slate-500 uppercase">
								{#each COLUMNS as column (column.key)}
									<th
										scope="col"
										aria-sort={ariaSort(column.key)}
										class="px-3 py-2 font-semibold"
									>
										<button
											type="button"
											data-sort={column.key}
											onclick={() => toggleSort(column.key)}
											class="inline-flex items-center gap-1 font-semibold text-slate-600 hover:text-sky-700"
										>
											{column.label}
											<span aria-hidden="true">
												{sort === column.key ? (direction === 'asc' ? '▲' : '▼') : '↕'}
											</span>
										</button>
									</th>
								{/each}
								<th scope="col" class="px-3 py-2 text-right font-semibold">Acciones</th>
							</tr>
						</thead>
						<tbody>
							{#each equipos as equipo (equipo.id)}
								<tr class="border-b border-slate-100 align-top">
									<td class="px-3 py-3 font-mono text-xs font-medium text-slate-900">
										{equipo.codigo_patrimonial}
									</td>
									<td class="px-3 py-3 font-medium text-slate-900">{equipo.nombre}</td>
									<td class="px-3 py-3 text-slate-700">
										{equipo.categoria_nombre}{equipo.categoria_activa ? '' : ' (inactiva)'}
									</td>
									<td class="px-3 py-3 text-slate-700">{equipo.marca || '—'}</td>
									<td class="px-3 py-3 text-slate-700">{equipo.modelo || '—'}</td>
									<td class="px-3 py-3">
										<span
											class="inline-block rounded-full px-2 py-0.5 text-xs font-medium ring-1 {estadoBadgeClass(
												equipo.estado
											)}"
										>
											{ESTADO_LABELS[equipo.estado]}
										</span>
									</td>
									<td class="px-3 py-3 text-slate-700">
										{equipo.ubicacion_nombre} ({equipo.ubicacion_edificio})
									</td>
									<td class="px-3 py-3 text-slate-700">{equipo.departamento_nombre}</td>
									<td class="px-3 py-3 text-slate-700">
										{equipo.responsable_nombre || 'Sin responsable'}
									</td>
									<td class="px-3 py-3 text-slate-700">{equipo.fecha_adquisicion || '—'}</td>
									<td class="px-3 py-3 text-slate-700">
										{formatDateTime(equipo.ultimo_movimiento_en)}
									</td>
									<td class="px-3 py-3 text-right">
										<a
											href={`/equipos/${equipo.id}`}
											class="inline-block rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-sm font-medium text-slate-800 transition hover:bg-slate-50"
										>
											Ver detalle
										</a>
									</td>
								</tr>
							{:else}
								<tr>
									<td colspan={COLUMNS.length + 1} class="px-3 py-8 text-center text-slate-500">
										{#if loadingList}
											Cargando equipos…
										{:else}
											No hay equipos que coincidan con los filtros.
										{/if}
									</td>
								</tr>
							{/each}
						</tbody>
					</table>
				</div>

				<div class="mt-4 flex flex-wrap items-center justify-between gap-3">
					<p class="text-sm text-slate-600">
						Mostrando {equipos.length} de {total} equipos
						{#if porPagina}(hasta {porPagina} por página){/if}
					</p>
					<div class="flex flex-wrap gap-2">
						<button
							type="button"
							onclick={() => goToPage(pagina - 1)}
							disabled={pagina <= 1 || loadingList}
							class="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-sm font-medium text-slate-800 transition hover:bg-slate-50 disabled:cursor-not-allowed disabled:opacity-60"
						>
							Anterior
						</button>
						<button
							type="button"
							onclick={() => goToPage(pagina + 1)}
							disabled={pagina >= totalPaginas || loadingList}
							class="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-sm font-medium text-slate-800 transition hover:bg-slate-50 disabled:cursor-not-allowed disabled:opacity-60"
						>
							Siguiente
						</button>
					</div>
				</div>
			</section>
		{/if}
	</main>
</div>
