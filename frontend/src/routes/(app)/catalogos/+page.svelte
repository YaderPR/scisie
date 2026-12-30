<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import {
		ApiError,
		createCategoria,
		createDepartamento,
		createResponsable,
		createUbicacion,
		listCategorias,
		listDepartamentos,
		listResponsables,
		listUbicaciones,
		updateCategoria,
		updateDepartamento,
		updateResponsable,
		updateUbicacion,
		type Categoria,
		type CurrentUserResponse,
		type Departamento,
		type Responsable,
		type Ubicacion
	} from '#lib/api/client';
	import { clearLocalSession } from '#lib/auth/oidc';
	import { rememberCurrentLocation } from '#lib/auth/return-to';
	import { sessionStore } from '#lib/auth/session.svelte';
	import FormField from '#lib/components/domain/FormField.svelte';
	import PageHeader from '#lib/components/domain/PageHeader.svelte';
	import Alert from '#lib/components/ui/Alert.svelte';
	import Badge from '#lib/components/ui/Badge.svelte';
	import Button from '#lib/components/ui/Button.svelte';
	import Card from '#lib/components/ui/Card.svelte';
	import Checkbox from '#lib/components/ui/Checkbox.svelte';
	import Dialog from '#lib/components/ui/Dialog.svelte';
	import EmptyState from '#lib/components/ui/EmptyState.svelte';
	import Input from '#lib/components/ui/Input.svelte';
	import Select from '#lib/components/ui/Select.svelte';
	import Skeleton from '#lib/components/ui/Skeleton.svelte';
	import Table, { type TableColumn } from '#lib/components/ui/Table.svelte';
	import Tabs, { type TabItem } from '#lib/components/ui/Tabs.svelte';
	import { toast } from '#lib/design/toast.svelte';

	type PageStatus = 'loading' | 'ready' | 'forbidden' | 'error';
	type TabKey = 'categorias' | 'ubicaciones' | 'departamentos' | 'responsables';
	type CatalogField = 'nombre' | 'edificio' | 'nombre_completo' | 'cargo' | 'departamento';

	interface TabMeta {
		key: TabKey;
		label: string;
		noun: string;
		newLabel: string;
		editLabel: string;
		createAction: string;
		createdWord: string;
		updatedWord: string;
		deactivatedWord: string;
	}

	const TABS: TabMeta[] = [
		{
			key: 'categorias',
			label: 'Categorías',
			noun: 'Categoría',
			newLabel: 'Nueva categoría',
			editLabel: 'Editar categoría',
			createAction: 'Crear categoría',
			createdWord: 'creada',
			updatedWord: 'actualizada',
			deactivatedWord: 'desactivada'
		},
		{
			key: 'ubicaciones',
			label: 'Ubicaciones',
			noun: 'Ubicación',
			newLabel: 'Nueva ubicación',
			editLabel: 'Editar ubicación',
			createAction: 'Crear ubicación',
			createdWord: 'creada',
			updatedWord: 'actualizada',
			deactivatedWord: 'desactivada'
		},
		{
			key: 'departamentos',
			label: 'Departamentos',
			noun: 'Departamento',
			newLabel: 'Nuevo departamento',
			editLabel: 'Editar departamento',
			createAction: 'Crear departamento',
			createdWord: 'creado',
			updatedWord: 'actualizado',
			deactivatedWord: 'desactivado'
		},
		{
			key: 'responsables',
			label: 'Responsables',
			noun: 'Responsable',
			newLabel: 'Nuevo responsable',
			editLabel: 'Editar responsable',
			createAction: 'Crear responsable',
			createdWord: 'creado',
			updatedWord: 'actualizado',
			deactivatedWord: 'desactivado'
		}
	];

	const TAB_DESCRIPTIONS: Record<TabKey, string> = {
		categorias:
			'Tipos de equipo del inventario (por ejemplo, laptop, proyector o impresora). El nombre no puede repetirse sin distinguir mayúsculas.',
		ubicaciones:
			'Espacios físicos de la universidad. Una ubicación se identifica por la combinación de edificio y nombre.',
		departamentos:
			'Unidades organizativas a las que pertenecen los responsables de los equipos.',
		responsables:
			'Personas encargadas de equipos. No necesitan ser usuarios del sistema y siempre pertenecen a un departamento activo.'
	};

	const PANEL_ID = 'catalogo-panel';

	const CATEGORIA_COLUMNS: TableColumn[] = [
		{ key: 'nombre', label: 'Nombre' },
		{ key: 'descripcion', label: 'Descripción' },
		{ key: 'estado', label: 'Estado' },
		{ key: 'acciones', label: 'Acciones', align: 'right' }
	];

	const UBICACION_COLUMNS: TableColumn[] = [
		{ key: 'nombre', label: 'Nombre' },
		{ key: 'edificio', label: 'Edificio' },
		{ key: 'piso', label: 'Piso' },
		{ key: 'descripcion', label: 'Descripción' },
		{ key: 'estado', label: 'Estado' },
		{ key: 'acciones', label: 'Acciones', align: 'right' }
	];

	const DEPARTAMENTO_COLUMNS: TableColumn[] = [
		{ key: 'nombre', label: 'Nombre' },
		{ key: 'descripcion', label: 'Descripción' },
		{ key: 'estado', label: 'Estado' },
		{ key: 'acciones', label: 'Acciones', align: 'right' }
	];

	const RESPONSABLE_COLUMNS: TableColumn[] = [
		{ key: 'nombre_completo', label: 'Nombre completo' },
		{ key: 'cargo', label: 'Cargo' },
		{ key: 'departamento', label: 'Departamento' },
		{ key: 'estado', label: 'Estado' },
		{ key: 'acciones', label: 'Acciones', align: 'right' }
	];

	let status = $state<PageStatus>('loading');
	let session = $state<CurrentUserResponse | null>(null);
	let pageError = $state('');

	let activeTab = $state<TabKey>('categorias');
	let categorias = $state<Categoria[]>([]);
	let ubicaciones = $state<Ubicacion[]>([]);
	let departamentos = $state<Departamento[]>([]);
	let responsables = $state<Responsable[]>([]);

	let formOpen = $state(false);
	let editingId = $state<string | null>(null);
	let editingActivoOriginal = $state(true);
	let formNombre = $state('');
	let formDescripcion = $state('');
	let formEdificio = $state('');
	let formPiso = $state('');
	let formNombreCompleto = $state('');
	let formCargo = $state('');
	let formDepartamentoId = $state('');
	let formActivo = $state(true);
	let confirmDeactivate = $state(false);
	let submitting = $state(false);
	let formError = $state('');
	let fieldErrors = $state<Partial<Record<CatalogField, string>>>({});

	const counts = $derived<Record<TabKey, number>>({
		categorias: categorias.length,
		ubicaciones: ubicaciones.length,
		departamentos: departamentos.length,
		responsables: responsables.length
	});

	const tabItems = $derived<TabItem[]>(
		TABS.map((tab) => ({ key: tab.key, label: tab.label, count: counts[tab.key] }))
	);

	const activeTabMeta = $derived(TABS.find((tab) => tab.key === activeTab) ?? TABS[0]);
	const activeTabLabel = $derived(activeTabMeta.label);
	const formTitle = $derived(
		editingId !== null ? activeTabMeta.editLabel : activeTabMeta.newLabel
	);
	const isEditing = $derived(editingId !== null);
	const needsDeactivateConfirm = $derived(
		Boolean(isEditing && editingActivoOriginal && !formActivo)
	);
	const departamentoOptions = $derived(
		departamentos.filter((item) => item.activo || item.id === formDepartamentoId)
	);
	const activeDepartamentos = $derived(departamentos.filter((item) => item.activo));

	onMount(() => {
		void load();
	});

	async function load() {
		status = 'loading';
		pageError = '';
		try {
			const current = sessionStore.session;
			if (!current) return;
			session = current;
			if (!current.permisos?.includes('catalogos.gestionar')) {
				pageError = 'No tienes permiso para gestionar los catálogos.';
				status = 'forbidden';
				return;
			}
			await refreshCatalogs();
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
			pageError = error.message;
			return 'error';
		}
		pageError = 'No se pudieron cargar los catálogos. Inténtalo de nuevo.';
		return 'error';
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

	function selectTab(key: TabKey) {
		if (activeTab === key && !formOpen) return;
		activeTab = key;
		formOpen = false;
		editingId = null;
		formError = '';
		fieldErrors = {};
	}

	function resetForm() {
		formNombre = '';
		formDescripcion = '';
		formEdificio = '';
		formPiso = '';
		formNombreCompleto = '';
		formCargo = '';
		formDepartamentoId = '';
		formActivo = true;
		editingActivoOriginal = true;
		confirmDeactivate = false;
		formError = '';
		fieldErrors = {};
	}

	function openCreate() {
		resetForm();
		editingId = null;
		formOpen = true;
	}

	function prepareEdit(id: string, activo: boolean) {
		resetForm();
		editingId = id;
		editingActivoOriginal = activo;
		formActivo = activo;
		formOpen = true;
	}

	function openEditCategoria(item: Categoria) {
		prepareEdit(item.id, item.activo);
		formNombre = item.nombre;
		formDescripcion = item.descripcion;
	}

	function openEditUbicacion(item: Ubicacion) {
		prepareEdit(item.id, item.activo);
		formNombre = item.nombre;
		formEdificio = item.edificio;
		formPiso = item.piso;
		formDescripcion = item.descripcion;
	}

	function openEditDepartamento(item: Departamento) {
		prepareEdit(item.id, item.activo);
		formNombre = item.nombre;
		formDescripcion = item.descripcion;
	}

	function openEditResponsable(item: Responsable) {
		prepareEdit(item.id, item.activo);
		formNombreCompleto = item.nombre_completo;
		formCargo = item.cargo;
		formDepartamentoId = item.departamento_id;
	}

	function closeForm() {
		if (submitting) return;
		formOpen = false;
		editingId = null;
		formError = '';
		fieldErrors = {};
	}

	function clearFieldError(field: CatalogField) {
		if (!fieldErrors[field]) return;
		const next = { ...fieldErrors };
		delete next[field];
		fieldErrors = next;
	}

	function validateForm(): boolean {
		const errors: Partial<Record<CatalogField, string>> = {};
		if (activeTab === 'responsables') {
			if (!formNombreCompleto.trim()) errors.nombre_completo = 'El nombre completo es obligatorio.';
			if (!formCargo.trim()) errors.cargo = 'El cargo es obligatorio.';
			if (!formDepartamentoId) errors.departamento = 'Debes seleccionar un departamento.';
		} else {
			if (!formNombre.trim()) errors.nombre = 'El nombre es obligatorio.';
			if (activeTab === 'ubicaciones' && !formEdificio.trim()) {
				errors.edificio = 'El edificio es obligatorio.';
			}
		}
		fieldErrors = errors;
		return Object.keys(errors).length === 0;
	}

	async function saveCurrent(): Promise<{ nombre: string; activo: boolean }> {
		const nombre = activeTab === 'responsables' ? formNombreCompleto.trim() : formNombre.trim();
		const id = editingId;

		switch (activeTab) {
			case 'categorias': {
				if (id) {
					const saved = await updateCategoria(id, {
						nombre,
						descripcion: formDescripcion.trim(),
						activo: formActivo
					});
					return { nombre: saved.nombre, activo: saved.activo };
				}
				const created = await createCategoria({
					nombre,
					descripcion: formDescripcion.trim()
				});
				return { nombre: created.nombre, activo: created.activo };
			}
			case 'ubicaciones': {
				const payload = {
					nombre,
					edificio: formEdificio.trim(),
					piso: formPiso.trim(),
					descripcion: formDescripcion.trim()
				};
				if (id) {
					const saved = await updateUbicacion(id, { ...payload, activo: formActivo });
					return { nombre: saved.nombre, activo: saved.activo };
				}
				const created = await createUbicacion(payload);
				return { nombre: created.nombre, activo: created.activo };
			}
			case 'departamentos': {
				const payload = { nombre, descripcion: formDescripcion.trim() };
				if (id) {
					const saved = await updateDepartamento(id, { ...payload, activo: formActivo });
					return { nombre: saved.nombre, activo: saved.activo };
				}
				const created = await createDepartamento(payload);
				return { nombre: created.nombre, activo: created.activo };
			}
			case 'responsables': {
				const payload = {
					nombre_completo: nombre,
					cargo: formCargo.trim(),
					departamento_id: formDepartamentoId
				};
				if (id) {
					const saved = await updateResponsable(id, { ...payload, activo: formActivo });
					return { nombre: saved.nombre_completo, activo: saved.activo };
				}
				const created = await createResponsable(payload);
				return { nombre: created.nombre_completo, activo: created.activo };
			}
		}
	}

	async function handleSubmit(event: SubmitEvent) {
		event.preventDefault();
		formError = '';

		if (!validateForm()) return;
		if (needsDeactivateConfirm && !confirmDeactivate) {
			formError = 'Debes confirmar la desactivación del registro.';
			return;
		}

		const wasEditing = isEditing;
		const meta = activeTabMeta;
		submitting = true;
		try {
			const saved = await saveCurrent();
			const message = wasEditing
				? `${meta.noun} «${saved.nombre}» ${saved.activo ? meta.updatedWord : meta.deactivatedWord}.`
				: `${meta.noun} «${saved.nombre}» ${meta.createdWord}.`;
			formOpen = false;
			editingId = null;
			try {
				await refreshCatalogs();
				toast.success(message);
			} catch (refreshError) {
				if (!(await handleSubmitError(refreshError))) {
					toast.warning(`${message} Recarga la página para actualizar la lista.`);
				}
			}
		} catch (error) {
			if (!(await handleSubmitError(error))) {
				formError =
					error instanceof Error
						? error.message
						: 'No se pudo guardar el registro. Inténtalo de nuevo.';
			}
		} finally {
			submitting = false;
		}
	}

	async function handleSubmitError(error: unknown): Promise<boolean> {
		if (!(error instanceof ApiError)) return false;
		if (error.status === 401) {
			rememberCurrentLocation();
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
</script>

<svelte:head>
	<title>Catálogos — SCISIE</title>
</svelte:head>

{#if status === 'loading'}
	<PageHeader title="Catálogos" eyebrow="Inventario" />
	<Card class="mt-6">
		<p class="text-sm text-muted-foreground">Cargando catálogos…</p>
		<Skeleton class="mt-4" variant="row" count={5} />
	</Card>
{:else if status === 'forbidden'}
	<Card title="Acceso denegado">
		<Alert variant="danger">{pageError}</Alert>
		<Button href="/" variant="outline" class="mt-4">Volver al inicio</Button>
	</Card>
{:else if status === 'error'}
	<Card title="No se pudieron cargar los catálogos">
		<Alert variant="danger">{pageError}</Alert>
		<Button class="mt-4" onclick={load}>Reintentar</Button>
	</Card>
{:else if status === 'ready' && session}
	<PageHeader
		title="Catálogos"
		eyebrow="Inventario"
		description="Categorías, ubicaciones, departamentos y responsables base para registrar equipos. Los registros nunca se eliminan físicamente: se desactivan para conservar la trazabilidad histórica."
	>
		<Button onclick={openCreate}>{activeTabMeta.newLabel}</Button>
	</PageHeader>

	<Tabs
		label="Catálogos del inventario"
		items={tabItems}
		value={activeTab}
		panelId={PANEL_ID}
		onchange={(key) => selectTab(key as TabKey)}
		class="mt-5"
	/>

	<p class="mt-4 text-sm text-muted-foreground">{TAB_DESCRIPTIONS[activeTab]}</p>

	<div
		id={PANEL_ID}
		role="tabpanel"
		aria-labelledby={`${PANEL_ID}-tab-${activeTab}`}
		class="mt-6"
	>
		<h2 class="text-lg font-semibold text-foreground">{activeTabLabel}</h2>

		{#if activeTab === 'categorias'}
			{#if categorias.length === 0}
				<EmptyState
					class="mt-3"
					icon="layers"
					title="No hay categorías registradas."
				/>
			{:else}
				<Table class="mt-3 min-w-[620px]" columns={CATEGORIA_COLUMNS}>
					{#each categorias as item (item.id)}
						<tr class="border-b border-border align-top last:border-b-0">
							<td class="px-3 py-3 font-medium text-foreground">{item.nombre}</td>
							<td class="max-w-md px-3 py-3 text-foreground">{item.descripcion || '—'}</td>
							<td class="px-3 py-3">
								<Badge variant={item.activo ? 'success' : 'danger'}>
									{item.activo ? 'activo' : 'inactivo'}
								</Badge>
							</td>
							<td class="px-3 py-3 text-right">
								<Button size="sm" variant="outline" onclick={() => openEditCategoria(item)}>
									Editar
								</Button>
							</td>
						</tr>
					{/each}
				</Table>
			{/if}
		{:else if activeTab === 'ubicaciones'}
			{#if ubicaciones.length === 0}
				<EmptyState class="mt-3" icon="building-2" title="No hay ubicaciones registradas." />
			{:else}
				<Table class="mt-3 min-w-[760px]" columns={UBICACION_COLUMNS}>
					{#each ubicaciones as item (item.id)}
						<tr class="border-b border-border align-top last:border-b-0">
							<td class="px-3 py-3 font-medium text-foreground">{item.nombre}</td>
							<td class="px-3 py-3 text-foreground">{item.edificio}</td>
							<td class="px-3 py-3 text-foreground">{item.piso || '—'}</td>
							<td class="max-w-xs px-3 py-3 text-foreground">{item.descripcion || '—'}</td>
							<td class="px-3 py-3">
								<Badge variant={item.activo ? 'success' : 'danger'}>
									{item.activo ? 'activo' : 'inactivo'}
								</Badge>
							</td>
							<td class="px-3 py-3 text-right">
								<Button size="sm" variant="outline" onclick={() => openEditUbicacion(item)}>
									Editar
								</Button>
							</td>
						</tr>
					{/each}
				</Table>
			{/if}
		{:else if activeTab === 'departamentos'}
			{#if departamentos.length === 0}
				<EmptyState
					class="mt-3"
					icon="clipboard-list"
					title="No hay departamentos registrados."
				/>
			{:else}
				<Table class="mt-3 min-w-[620px]" columns={DEPARTAMENTO_COLUMNS}>
					{#each departamentos as item (item.id)}
						<tr class="border-b border-border align-top last:border-b-0">
							<td class="px-3 py-3 font-medium text-foreground">{item.nombre}</td>
							<td class="max-w-md px-3 py-3 text-foreground">{item.descripcion || '—'}</td>
							<td class="px-3 py-3">
								<Badge variant={item.activo ? 'success' : 'danger'}>
									{item.activo ? 'activo' : 'inactivo'}
								</Badge>
							</td>
							<td class="px-3 py-3 text-right">
								<Button size="sm" variant="outline" onclick={() => openEditDepartamento(item)}>
									Editar
								</Button>
							</td>
						</tr>
					{/each}
				</Table>
			{/if}
		{:else}
			{#if responsables.length === 0}
				<EmptyState class="mt-3" icon="users" title="No hay responsables registrados." />
			{:else}
				<Table class="mt-3 min-w-[760px]" columns={RESPONSABLE_COLUMNS}>
					{#each responsables as item (item.id)}
						<tr class="border-b border-border align-top last:border-b-0">
							<td class="px-3 py-3 font-medium text-foreground">{item.nombre_completo}</td>
							<td class="px-3 py-3 text-foreground">{item.cargo}</td>
							<td class="px-3 py-3 text-foreground">{item.departamento_nombre || '—'}</td>
							<td class="px-3 py-3">
								<Badge variant={item.activo ? 'success' : 'danger'}>
									{item.activo ? 'activo' : 'inactivo'}
								</Badge>
							</td>
							<td class="px-3 py-3 text-right">
								<Button size="sm" variant="outline" onclick={() => openEditResponsable(item)}>
									Editar
								</Button>
							</td>
						</tr>
					{/each}
				</Table>
			{/if}
		{/if}
	</div>

	<Dialog bind:open={formOpen} title={formTitle} size="lg">
		<form onsubmit={handleSubmit} class="space-y-4">
			{#if formError}
				<Alert variant="danger">{formError}</Alert>
			{/if}

			{#if activeTab === 'categorias' || activeTab === 'departamentos'}
				<div class="grid gap-4 sm:grid-cols-2">
					<FormField
						label="Nombre"
						htmlFor="catalogo-nombre"
						required
						error={fieldErrors.nombre}
					>
						<Input
							inputId="catalogo-nombre"
							bind:value={formNombre}
							maxlength={120}
							required
							invalid={Boolean(fieldErrors.nombre)}
							oninput={() => clearFieldError('nombre')}
						/>
					</FormField>
					<FormField
						label="Descripción"
						htmlFor="catalogo-descripcion"
						hint="opcional"
					>
						<Input
							inputId="catalogo-descripcion"
							bind:value={formDescripcion}
							maxlength={500}
						/>
					</FormField>
				</div>
			{:else if activeTab === 'ubicaciones'}
				<div class="grid gap-4 sm:grid-cols-2">
					<FormField
						label="Nombre"
						htmlFor="catalogo-nombre"
						required
						error={fieldErrors.nombre}
					>
						<Input
							inputId="catalogo-nombre"
							bind:value={formNombre}
							maxlength={120}
							required
							invalid={Boolean(fieldErrors.nombre)}
							oninput={() => clearFieldError('nombre')}
						/>
					</FormField>
					<FormField
						label="Edificio"
						htmlFor="catalogo-edificio"
						required
						error={fieldErrors.edificio}
					>
						<Input
							inputId="catalogo-edificio"
							bind:value={formEdificio}
							maxlength={120}
							required
							invalid={Boolean(fieldErrors.edificio)}
							oninput={() => clearFieldError('edificio')}
						/>
					</FormField>
					<FormField label="Piso" htmlFor="catalogo-piso" hint="opcional">
						<Input inputId="catalogo-piso" bind:value={formPiso} maxlength={40} />
					</FormField>
					<FormField
						label="Descripción"
						htmlFor="catalogo-descripcion"
						hint="opcional"
					>
						<Input
							inputId="catalogo-descripcion"
							bind:value={formDescripcion}
							maxlength={500}
						/>
					</FormField>
				</div>
			{:else}
				<div class="grid gap-4 sm:grid-cols-2">
					<FormField
						label="Nombre completo"
						htmlFor="catalogo-nombre-completo"
						required
						error={fieldErrors.nombre_completo}
					>
						<Input
							inputId="catalogo-nombre-completo"
							bind:value={formNombreCompleto}
							maxlength={160}
							required
							invalid={Boolean(fieldErrors.nombre_completo)}
							oninput={() => clearFieldError('nombre_completo')}
						/>
					</FormField>
					<FormField
						label="Cargo"
						htmlFor="catalogo-cargo"
						required
						error={fieldErrors.cargo}
					>
						<Input
							inputId="catalogo-cargo"
							bind:value={formCargo}
							maxlength={120}
							required
							invalid={Boolean(fieldErrors.cargo)}
							oninput={() => clearFieldError('cargo')}
						/>
					</FormField>
					<div class="sm:col-span-2">
						{#if activeDepartamentos.length === 0 && !isEditing}
							<Alert variant="warning">
								No hay departamentos activos. Crea o reactiva un departamento en la pestaña
								«Departamentos» antes de registrar responsables.
							</Alert>
						{:else}
							<FormField
								label="Departamento"
								htmlFor="catalogo-departamento"
								required
								error={fieldErrors.departamento}
							>
								<Select
									inputId="catalogo-departamento"
									bind:value={formDepartamentoId}
									placeholder="Selecciona un departamento"
									required
									invalid={Boolean(fieldErrors.departamento)}
									options={departamentoOptions.map((departamento) => ({
										value: departamento.id,
										label: `${departamento.nombre}${departamento.activo ? '' : ' (inactivo)'}`
									}))}
									onchange={() => clearFieldError('departamento')}
								/>
							</FormField>
						{/if}
					</div>
				</div>
			{/if}

			{#if isEditing}
				<div class="space-y-3">
					<Checkbox
						bind:checked={formActivo}
						label="Registro activo"
						onchange={(event) => {
							if ((event.currentTarget as HTMLInputElement).checked) confirmDeactivate = false;
						}}
					/>
					{#if needsDeactivateConfirm}
						<Alert variant="warning">
							<p>
								Al desactivar este registro dejará de estar disponible para nuevas asignaciones.
								Los equipos y registros históricos que ya lo referencian no se modifican y podrás
								reactivarlo más adelante.
							</p>
							<div class="mt-2">
								<Checkbox
									bind:checked={confirmDeactivate}
									class="font-medium"
									label="Confirmo que deseo desactivar este registro"
								/>
							</div>
						</Alert>
					{/if}
				</div>
			{:else}
				<p class="text-sm text-muted-foreground">El registro se crea activo.</p>
			{/if}

			<div class="flex flex-wrap justify-end gap-3 pt-2">
				<Button variant="outline" disabled={submitting} onclick={closeForm}>Cancelar</Button>
				<Button
					type="submit"
					variant={needsDeactivateConfirm ? 'danger' : 'primary'}
					loading={submitting}
					disabled={needsDeactivateConfirm && !confirmDeactivate}
				>
					{needsDeactivateConfirm
						? 'Confirmar desactivación'
						: isEditing
							? 'Guardar cambios'
							: activeTabMeta.createAction}
				</Button>
			</div>
		</form>
	</Dialog>
{/if}
