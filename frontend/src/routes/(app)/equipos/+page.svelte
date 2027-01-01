<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import {
		ApiError,
		EQUIPO_ESTADOS,
		createEquipo,
		listCategorias,
		listDepartamentos,
		listEquipos,
		listResponsables,
		listUbicaciones,
		type Categoria,
		type Departamento,
		type Equipo,
		type EquipoEstado,
		type EquipoPage,
		type EquipoPayload,
		type Responsable,
		type Ubicacion
	} from '#lib/api/client';
	import { clearLocalSession } from '#lib/auth/oidc';
	import { rememberCurrentLocation } from '#lib/auth/return-to';
	import { hasPermission, sessionStore } from '#lib/auth/session.svelte';
	import PageHeader from '#lib/components/domain/PageHeader.svelte';
	import StatusBadge from '#lib/components/domain/StatusBadge.svelte';
	import Alert from '#lib/components/ui/Alert.svelte';
	import Button from '#lib/components/ui/Button.svelte';
	import Card from '#lib/components/ui/Card.svelte';
	import Dialog from '#lib/components/ui/Dialog.svelte';
	import EmptyState from '#lib/components/ui/EmptyState.svelte';
	import FormField from '#lib/components/domain/FormField.svelte';
	import Input from '#lib/components/ui/Input.svelte';
	import Pagination from '#lib/components/ui/Pagination.svelte';
	import Select from '#lib/components/ui/Select.svelte';
	import Table, { type TableColumn, type SortDirection } from '#lib/components/ui/Table.svelte';
	import Textarea from '#lib/components/ui/Textarea.svelte';
	import { formatDate, formatDateTime } from '#lib/utils/format';
	import { toast } from '#lib/design/toast.svelte';

	const COLUMNS: TableColumn[] = [
		{ key: 'codigo_patrimonial', label: 'Código patrimonial', sortable: true },
		{ key: 'nombre', label: 'Nombre', sortable: true },
		{ key: 'categoria', label: 'Categoría', sortable: true },
		{ key: 'marca', label: 'Marca', sortable: true },
		{ key: 'modelo', label: 'Modelo', sortable: true },
		{ key: 'estado', label: 'Estado', sortable: true },
		{ key: 'ubicacion', label: 'Ubicación', sortable: true },
		{ key: 'departamento', label: 'Departamento', sortable: true },
		{ key: 'responsable', label: 'Responsable', sortable: true },
		{ key: 'fecha_adquisicion', label: 'Adquisición', sortable: true },
		{ key: 'ultimo_movimiento_en', label: 'Último movimiento', sortable: true },
		{ key: 'acciones', label: 'Acciones', align: 'right' }
	];

	const ESTADOS_FORMULARIO = EQUIPO_ESTADOS.filter((item) => item.value !== 'dado_de_baja');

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
	let direction = $state<SortDirection>('asc');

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

	const canCreate = $derived(hasPermission('equipos.crear'));
	const categoriasActivas = $derived(categorias.filter((item) => item.activo));
	const ubicacionesActivas = $derived(ubicaciones.filter((item) => item.activo));
	const departamentosActivos = $derived(departamentos.filter((item) => item.activo));
	const responsablesFormulario = $derived(
		responsables.filter((item) => item.activo && item.departamento_id === formDepartamentoId)
	);
	const faltanCatalogos = $derived(
		categoriasActivas.length === 0 ||
			ubicacionesActivas.length === 0 ||
			departamentosActivos.length === 0
	);

	onMount(() => {
		void load();
	});

	async function load() {
		try {
			await Promise.all([refreshCatalogs(), refreshEquipos()]);
		} catch (error) {
			if (!(await handleActionError(error))) {
				listError = messageOf(error, 'No se pudieron cargar los equipos.');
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
				listError = messageOf(error, 'No se pudo cargar el listado de equipos.');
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
		await refreshEquipos();
	}

	async function goToPage(next: number) {
		if (next < 1 || (totalPaginas > 0 && next > totalPaginas) || loadingList) return;
		pagina = next;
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
		formOpen = true;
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

	function validateForm(): string {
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
			toast.success(`Equipo «${created.nombre}» creado con código ${created.codigo_patrimonial}.`);
			await refreshEquipos();
		} catch (error) {
			if (!(await handleActionError(error))) {
				formError = messageOf(error, 'No se pudo crear el equipo. Inténtalo de nuevo.');
			}
		} finally {
			submitting = false;
		}
	}
</script>

<svelte:head>
	<title>Equipos — SCISIE</title>
</svelte:head>

{#if !hasPermission('equipos.ver')}
	<Card title="Acceso denegado">
		<Alert variant="danger">No tienes permiso para consultar los equipos.</Alert>
	</Card>
{:else}
	<PageHeader
		title="Equipos"
		description="Registro de equipos informáticos con búsqueda por texto, filtros combinables y orden por cualquier columna visible. Los equipos dados de baja se conservan con su historial."
	>
		{#if canCreate}
			<Button onclick={openCreate}>
				Nuevo equipo
			</Button>
		{/if}
	</PageHeader>

	<Card class="mt-6" padding="sm">
		<form
			onsubmit={(event) => {
				event.preventDefault();
				void applyFilters();
			}}
			class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4"
		>
			<FormField label="Buscar" htmlFor="equipos-buscar" hint="código, nombre, marca o modelo" class="sm:col-span-2">
				<Input
					inputId="equipos-buscar"
					type="search"
					bind:value={filterQ}
					maxlength={120}
					placeholder="Código, nombre, marca o modelo"
				/>
			</FormField>
			<FormField label="Categoría" htmlFor="equipos-filtro-categoria">
				<Select
					inputId="equipos-filtro-categoria"
					bind:value={filterCategoriaId}
					placeholder="Todas"
					options={[
						...categorias.map((item) => ({
							value: item.id,
							label: item.activo ? item.nombre : `${item.nombre} (inactiva)`
						}))
					]}
				/>
			</FormField>
			<FormField label="Estado" htmlFor="equipos-filtro-estado">
				<Select
					inputId="equipos-filtro-estado"
					bind:value={filterEstado}
					placeholder="Todos"
					options={EQUIPO_ESTADOS.map((item) => ({ value: item.value, label: item.label }))}
				/>
			</FormField>
			<FormField label="Ubicación" htmlFor="equipos-filtro-ubicacion">
				<Select
					inputId="equipos-filtro-ubicacion"
					bind:value={filterUbicacionId}
					placeholder="Todas"
					options={ubicaciones.map((item) => ({
						value: item.id,
						label: `${item.nombre} (${item.edificio})${item.activo ? '' : ' (inactiva)'}`
					}))}
				/>
			</FormField>
			<FormField label="Departamento" htmlFor="equipos-filtro-departamento">
				<Select
					inputId="equipos-filtro-departamento"
					bind:value={filterDepartamentoId}
					placeholder="Todos"
					options={departamentos.map((item) => ({
						value: item.id,
						label: item.activo ? item.nombre : `${item.nombre} (inactivo)`
					}))}
				/>
			</FormField>
			<FormField label="Responsable" htmlFor="equipos-filtro-responsable">
				<Select
					inputId="equipos-filtro-responsable"
					bind:value={filterResponsableId}
					placeholder="Todos"
					options={responsables.map((item) => ({
						value: item.id,
						label: item.activo ? item.nombre_completo : `${item.nombre_completo} (inactivo)`
					}))}
				/>
			</FormField>
			<div class="flex items-end gap-3">
				<Button type="submit" size="sm" disabled={loadingList}>Aplicar filtros</Button>
				<Button variant="outline" size="sm" disabled={loadingList} onclick={clearFilters}>
					Limpiar filtros
				</Button>
			</div>
		</form>
	</Card>

	{#if listError}
		<div class="mt-4">
			<Alert variant="danger">{listError}</Alert>
		</div>
	{/if}

	<div class="mt-6">
		<Table columns={COLUMNS} {sort} {direction} onsort={toggleSort}>
			{#if loadingList}
				<tr>
					<td colspan={COLUMNS.length} class="px-3 py-8 text-center text-muted-foreground">
						Cargando equipos…
					</td>
				</tr>
			{:else}
				{#each equipos as equipo (equipo.id)}
					<tr class="border-b border-border align-top last:border-b-0">
						<td class="px-3 py-3 font-mono text-xs font-medium text-foreground">
							{equipo.codigo_patrimonial}
						</td>
						<td class="px-3 py-3 font-medium text-foreground">{equipo.nombre}</td>
						<td class="px-3 py-3 text-muted-foreground">
							{equipo.categoria_nombre}{equipo.categoria_activa ? '' : ' (inactiva)'}
						</td>
						<td class="px-3 py-3 text-muted-foreground">{equipo.marca || '—'}</td>
						<td class="px-3 py-3 text-muted-foreground">{equipo.modelo || '—'}</td>
						<td class="px-3 py-3"><StatusBadge estado={equipo.estado} /></td>
						<td class="px-3 py-3 text-muted-foreground">
							{equipo.ubicacion_nombre} ({equipo.ubicacion_edificio})
						</td>
						<td class="px-3 py-3 text-muted-foreground">{equipo.departamento_nombre}</td>
						<td class="px-3 py-3 text-muted-foreground">
							{equipo.responsable_nombre || 'Sin responsable'}
						</td>
						<td class="px-3 py-3 text-muted-foreground">{formatDate(equipo.fecha_adquisicion)}</td>
						<td class="px-3 py-3 text-muted-foreground">
							{formatDateTime(equipo.ultimo_movimiento_en)}
						</td>
						<td class="px-3 py-3 text-right">
							<a
								href={`/equipos/${equipo.id}`}
								class="inline-block rounded-lg border border-input bg-surface px-3 py-1.5 text-sm font-medium text-foreground transition hover:bg-surface-muted"
							>
								Ver detalle
							</a>
						</td>
					</tr>
				{:else}
					<tr>
						<td colspan={COLUMNS.length} class="px-3 py-8 text-center text-muted-foreground">
							No hay equipos que coincidan con los filtros.
						</td>
					</tr>
				{/each}
			{/if}
		</Table>
	</div>

	<div class="mt-4" data-testid="equipos-paginacion">
		<Pagination
			page={pagina}
			totalPages={totalPaginas}
			{total}
			itemLabel="equipo"
			loading={loadingList}
			onchange={goToPage}
		/>
	</div>

	<Dialog bind:open={formOpen} title="Nuevo equipo" size="lg">
		{#if faltanCatalogos}
			<Alert variant="warning" class="mb-4">
				No hay categorías, ubicaciones y departamentos activos suficientes para registrar un equipo.
				Activa o crea los catálogos necesarios en «Catálogos».
			</Alert>
		{/if}

		{#if formError}
			<Alert variant="danger" class="mb-4">{formError}</Alert>
		{/if}

		<form onsubmit={handleSubmit} class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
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
					options={categoriasActivas.map((item) => ({ value: item.id, label: item.nombre }))}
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
					options={ESTADOS_FORMULARIO.map((item) => ({ value: item.value, label: item.label }))}
				/>
			</FormField>
			<FormField label="Ubicación" htmlFor="equipo-ubicacion" required>
				<Select
					inputId="equipo-ubicacion"
					bind:value={formUbicacionId}
					placeholder="Selecciona una ubicación"
					options={ubicacionesActivas.map((item) => ({
						value: item.id,
						label: `${item.nombre} (${item.edificio})`
					}))}
					required
				/>
			</FormField>
			<FormField label="Departamento" htmlFor="equipo-departamento" required>
				<Select
					inputId="equipo-departamento"
					bind:value={formDepartamentoId}
					placeholder="Selecciona un departamento"
					options={departamentosActivos.map((item) => ({ value: item.id, label: item.nombre }))}
					onchange={handleDepartamentoChange}
					required
				/>
			</FormField>
			<FormField
				label="Responsable"
			 htmlFor="equipo-responsable"
				hint={formDepartamentoId && responsablesFormulario.length === 0
					? 'sin responsables activos en este departamento'
					: 'opcional'}
			>
				<Select
					inputId="equipo-responsable"
					bind:value={formResponsableId}
					placeholder="Sin responsable"
					disabled={!formDepartamentoId}
					options={responsablesFormulario.map((item) => ({
						value: item.id,
						label: `${item.nombre_completo} — ${item.cargo}`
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
			<FormField label="Observaciones" htmlFor="equipo-observaciones" hint="opcional" class="sm:col-span-2 lg:col-span-3">
				<Textarea inputId="equipo-observaciones" bind:value={formObservaciones} maxlength={2000} rows={2} />
			</FormField>

			<div class="flex flex-wrap justify-end gap-3 sm:col-span-2 lg:col-span-3">
				<Button type="button" variant="outline" disabled={submitting} onclick={() => (formOpen = false)}>
					Cancelar
				</Button>
				<Button type="submit" loading={submitting} disabled={faltanCatalogos}>Crear equipo</Button>
			</div>
		</form>
	</Dialog>
{/if}
