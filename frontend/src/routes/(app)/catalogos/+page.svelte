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
	import { sessionStore } from '#lib/auth/session.svelte';

	type PageStatus = 'loading' | 'ready' | 'forbidden' | 'error';
	type TabKey = 'categorias' | 'ubicaciones' | 'departamentos' | 'responsables';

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

	let status = $state<PageStatus>('loading');
	let session = $state<CurrentUserResponse | null>(null);
	let pageError = $state('');
	let successMessage = $state('');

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

	const counts = $derived<Record<TabKey, number>>({
		categorias: categorias.length,
		ubicaciones: ubicaciones.length,
		departamentos: departamentos.length,
		responsables: responsables.length
	});

	const activeTabMeta = $derived(TABS.find((tab) => tab.key === activeTab) ?? TABS[0]);
	const activeTabLabel = $derived(activeTabMeta.label);
	const isEditing = $derived(editingId !== null);
	const needsDeactivateConfirm = $derived(
		Boolean(isEditing && editingActivoOriginal && !formActivo)
	);
	const canSubmit = $derived(!submitting && (!needsDeactivateConfirm || confirmDeactivate));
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
		successMessage = '';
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
	}

	function openCreate() {
		resetForm();
		editingId = null;
		successMessage = '';
		formOpen = true;
	}

	function prepareEdit(id: string, activo: boolean) {
		resetForm();
		editingId = id;
		editingActivoOriginal = activo;
		formActivo = activo;
		successMessage = '';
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
	}

	function validateForm(): string {
		if (activeTab === 'responsables') {
			if (!formNombreCompleto.trim()) return 'El nombre completo es obligatorio.';
			if (!formCargo.trim()) return 'El cargo es obligatorio.';
			if (!formDepartamentoId) return 'Debes seleccionar un departamento.';
			return '';
		}
		if (!formNombre.trim()) return 'El nombre es obligatorio.';
		if (activeTab === 'ubicaciones' && !formEdificio.trim()) {
			return 'El edificio es obligatorio.';
		}
		return '';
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

		const validation = validateForm();
		if (validation) {
			formError = validation;
			return;
		}
		if (needsDeactivateConfirm && !confirmDeactivate) {
			formError = 'Debes confirmar la desactivación del registro.';
			return;
		}

		const wasEditing = isEditing;
		submitting = true;
		try {
			const saved = await saveCurrent();
			formOpen = false;
			editingId = null;
			successMessage = wasEditing
				? `${activeTabMeta.noun} «${saved.nombre}» ${saved.activo ? activeTabMeta.updatedWord : activeTabMeta.deactivatedWord}.`
				: `${activeTabMeta.noun} «${saved.nombre}» ${activeTabMeta.createdWord}.`;
			try {
				await refreshCatalogs();
			} catch {
				successMessage += ' Recarga la página para actualizar la lista.';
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

	<div>
		{#if status === 'loading'}
			<section class="rounded-xl bg-surface p-8 shadow-sm">
				<p class="text-sm font-semibold tracking-wide text-primary uppercase">SCISIE</p>
				<h1 class="mt-2 text-2xl font-bold text-foreground">Cargando catálogos…</h1>
				<p class="mt-3 text-muted-foreground">Verificando sesión y permisos en authz-service.</p>
			</section>
		{:else if status === 'forbidden'}
			<section class="rounded-xl bg-surface p-8 shadow-sm">
				<p class="text-sm font-semibold tracking-wide text-primary uppercase">SCISIE</p>
				<h1 class="mt-2 text-2xl font-bold text-foreground">Acceso denegado</h1>
				<p role="alert" class="mt-3 rounded-lg border border-danger-border bg-danger-muted px-3 py-2 text-danger-foreground">
					{pageError}
				</p>
				<a
					href="/"
					class="mt-6 inline-block rounded-lg border border-input bg-surface px-4 py-2.5 font-medium text-foreground transition hover:bg-surface-muted"
				>
					Volver al inicio
				</a>
			</section>
		{:else if status === 'error'}
			<section class="rounded-xl bg-surface p-8 shadow-sm">
				<p class="text-sm font-semibold tracking-wide text-primary uppercase">SCISIE</p>
				<h1 class="mt-2 text-2xl font-bold text-foreground">No se pudieron cargar los catálogos</h1>
				<p role="alert" class="mt-3 rounded-lg border border-danger-border bg-danger-muted px-3 py-2 text-danger-foreground">
					{pageError}
				</p>
				<button
					type="button"
					onclick={load}
					class="mt-6 rounded-lg bg-primary px-4 py-2.5 font-medium text-emphasis-foreground transition hover:bg-primary/90"
				>
					Reintentar
				</button>
			</section>
		{:else if status === 'ready' && session}
			<section class="rounded-xl bg-surface p-6 shadow-sm">
				<div class="flex flex-wrap items-start justify-between gap-4">
					<div>
						<p class="text-sm font-semibold tracking-wide text-primary uppercase">Inventario</p>
						<h1 class="mt-1 text-2xl font-bold text-foreground">Catálogos</h1>
						<p class="mt-2 max-w-2xl text-sm text-muted-foreground">
							Categorías, ubicaciones, departamentos y responsables base para registrar equipos. Los
							registros nunca se eliminan físicamente: se desactivan para conservar la trazabilidad
							histórica.
						</p>
					</div>
					<button
						type="button"
						onclick={openCreate}
						class="rounded-lg bg-primary px-4 py-2.5 font-medium text-emphasis-foreground transition hover:bg-primary/90"
					>
						{activeTabMeta.newLabel}
					</button>
				</div>

				<div
					role="tablist"
					aria-label="Catálogos del inventario"
					class="mt-5 flex flex-wrap gap-2 border-b border-border pb-3"
				>
					{#each TABS as tab (tab.key)}
						<button
							type="button"
							role="tab"
							aria-selected={activeTab === tab.key}
							onclick={() => selectTab(tab.key)}
							class="rounded-lg px-3 py-1.5 text-sm font-medium transition {activeTab === tab.key
								? 'bg-primary text-emphasis-foreground'
								: 'bg-surface-muted text-foreground hover:bg-border'}"
						>
							{tab.label}
							<span
								class="ml-1 rounded-full px-1.5 text-xs {activeTab === tab.key
									? 'bg-primary text-emphasis-foreground'
									: 'bg-surface text-muted-foreground ring-1 ring-border'}"
							>
								{counts[tab.key]}
							</span>
						</button>
					{/each}
				</div>

				<p class="mt-4 text-sm text-muted-foreground">{TAB_DESCRIPTIONS[activeTab]}</p>

				{#if successMessage}
					<p
						role="status"
						class="mt-4 rounded-lg border border-success-border bg-success-muted px-3 py-2 text-sm text-success-foreground"
					>
						{successMessage}
					</p>
				{/if}

				{#if formOpen}
					<form
						onsubmit={handleSubmit}
						class="mt-6 space-y-5 rounded-xl border border-border bg-surface-muted p-5"
					>
						<h2 class="text-lg font-semibold text-foreground">
							{isEditing ? activeTabMeta.editLabel : activeTabMeta.newLabel}
						</h2>

						{#if formError}
							<p
								role="alert"
								class="rounded-lg border border-danger-border bg-danger-muted px-3 py-2 text-sm text-danger-foreground"
							>
								{formError}
							</p>
						{/if}

						{#if activeTab === 'categorias' || activeTab === 'departamentos'}
							<div class="grid gap-4 sm:grid-cols-2">
								<div>
									<label for="catalogo-nombre" class="block text-sm font-medium text-foreground">
										Nombre
									</label>
									<input
										id="catalogo-nombre"
										type="text"
										bind:value={formNombre}
										required
										maxlength="120"
										class="mt-1 w-full rounded-lg border border-input bg-surface px-3 py-2 text-foreground focus:border-primary focus:outline-none"
									/>
								</div>
								<div>
									<label
										for="catalogo-descripcion"
										class="block text-sm font-medium text-foreground"
									>
										Descripción <span class="font-normal text-muted-foreground">(opcional)</span>
									</label>
									<input
										id="catalogo-descripcion"
										type="text"
										bind:value={formDescripcion}
										maxlength="500"
										class="mt-1 w-full rounded-lg border border-input bg-surface px-3 py-2 text-foreground focus:border-primary focus:outline-none"
									/>
								</div>
							</div>
						{:else if activeTab === 'ubicaciones'}
							<div class="grid gap-4 sm:grid-cols-2">
								<div>
									<label for="catalogo-nombre" class="block text-sm font-medium text-foreground">
										Nombre
									</label>
									<input
										id="catalogo-nombre"
										type="text"
										bind:value={formNombre}
										required
										maxlength="120"
										class="mt-1 w-full rounded-lg border border-input bg-surface px-3 py-2 text-foreground focus:border-primary focus:outline-none"
									/>
								</div>
								<div>
									<label for="catalogo-edificio" class="block text-sm font-medium text-foreground">
										Edificio
									</label>
									<input
										id="catalogo-edificio"
										type="text"
										bind:value={formEdificio}
										required
										maxlength="120"
										class="mt-1 w-full rounded-lg border border-input bg-surface px-3 py-2 text-foreground focus:border-primary focus:outline-none"
									/>
								</div>
								<div>
									<label for="catalogo-piso" class="block text-sm font-medium text-foreground">
										Piso <span class="font-normal text-muted-foreground">(opcional)</span>
									</label>
									<input
										id="catalogo-piso"
										type="text"
										bind:value={formPiso}
										maxlength="40"
										class="mt-1 w-full rounded-lg border border-input bg-surface px-3 py-2 text-foreground focus:border-primary focus:outline-none"
									/>
								</div>
								<div>
									<label
										for="catalogo-descripcion"
										class="block text-sm font-medium text-foreground"
									>
										Descripción <span class="font-normal text-muted-foreground">(opcional)</span>
									</label>
									<input
										id="catalogo-descripcion"
										type="text"
										bind:value={formDescripcion}
										maxlength="500"
										class="mt-1 w-full rounded-lg border border-input bg-surface px-3 py-2 text-foreground focus:border-primary focus:outline-none"
									/>
								</div>
							</div>
						{:else}
							<div class="grid gap-4 sm:grid-cols-2">
								<div>
									<label
										for="catalogo-nombre-completo"
										class="block text-sm font-medium text-foreground"
									>
										Nombre completo
									</label>
									<input
										id="catalogo-nombre-completo"
										type="text"
										bind:value={formNombreCompleto}
										required
										maxlength="160"
										class="mt-1 w-full rounded-lg border border-input bg-surface px-3 py-2 text-foreground focus:border-primary focus:outline-none"
									/>
								</div>
								<div>
									<label for="catalogo-cargo" class="block text-sm font-medium text-foreground">
										Cargo
									</label>
									<input
										id="catalogo-cargo"
										type="text"
										bind:value={formCargo}
										required
										maxlength="120"
										class="mt-1 w-full rounded-lg border border-input bg-surface px-3 py-2 text-foreground focus:border-primary focus:outline-none"
									/>
								</div>
								<div class="sm:col-span-2">
									<label
										for="catalogo-departamento"
										class="block text-sm font-medium text-foreground"
									>
										Departamento
									</label>
									{#if activeDepartamentos.length === 0 && !isEditing}
										<p
											class="mt-1 rounded-lg border border-warning-border bg-warning-muted px-3 py-2 text-sm text-warning-foreground"
										>
											No hay departamentos activos. Crea o reactiva un departamento en la pestaña
											«Departamentos» antes de registrar responsables.
										</p>
									{:else}
										<select
											id="catalogo-departamento"
											bind:value={formDepartamentoId}
											required
											class="mt-1 w-full rounded-lg border border-input bg-surface px-3 py-2 text-foreground focus:border-primary focus:outline-none"
										>
											<option value="">Selecciona un departamento</option>
											{#each departamentoOptions as departamento (departamento.id)}
												<option value={departamento.id}>
													{departamento.nombre}{departamento.activo ? '' : ' (inactivo)'}
												</option>
											{/each}
										</select>
									{/if}
								</div>
							</div>
						{/if}

						{#if isEditing}
							<div class="space-y-3">
								<label class="flex items-center gap-2 text-sm font-medium text-foreground">
									<input
										type="checkbox"
										checked={formActivo}
										onchange={(event) => {
											formActivo = event.currentTarget.checked;
											if (formActivo) confirmDeactivate = false;
										}}
									/>
									Registro activo
								</label>

								{#if needsDeactivateConfirm}
									<div
										class="rounded-lg border border-warning-border bg-warning-muted p-3 text-sm text-warning-foreground"
									>
										<p>
											Al desactivar este registro dejará de estar disponible para nuevas
											asignaciones. Los equipos y registros históricos que ya lo referencian no se
											modifican y podrás reactivarlo más adelante.
										</p>
										<label class="mt-2 flex items-start gap-2 font-medium">
											<input type="checkbox" class="mt-0.5" bind:checked={confirmDeactivate} />
											<span>Confirmo que deseo desactivar este registro</span>
										</label>
									</div>
								{/if}
							</div>
						{:else}
							<p class="text-sm text-muted-foreground">El registro se crea activo.</p>
						{/if}

						<div class="flex flex-wrap gap-3">
							<button
								type="submit"
								disabled={!canSubmit}
								class="{needsDeactivateConfirm
									? 'bg-danger hover:bg-danger/90'
									: 'bg-primary hover:bg-primary/90'} rounded-lg px-4 py-2.5 font-medium text-emphasis-foreground transition disabled:cursor-not-allowed disabled:opacity-60"
							>
								{submitting
									? 'Guardando…'
									: needsDeactivateConfirm
										? 'Confirmar desactivación'
										: isEditing
											? 'Guardar cambios'
											: activeTabMeta.createAction}
							</button>
							<button
								type="button"
								onclick={closeForm}
								disabled={submitting}
								class="rounded-lg border border-input bg-surface px-4 py-2.5 font-medium text-foreground transition hover:bg-surface-muted disabled:cursor-not-allowed disabled:opacity-60"
							>
								Cancelar
							</button>
						</div>
					</form>
				{/if}

				<h2 class="mt-6 text-lg font-semibold text-foreground">{activeTabLabel}</h2>

				<div class="mt-3 overflow-x-auto">
					{#if activeTab === 'categorias'}
						<table class="w-full min-w-[620px] border-collapse text-left text-sm">
							<thead>
								<tr
									class="border-b border-border text-xs tracking-wide text-muted-foreground uppercase"
								>
									<th class="px-3 py-2 font-semibold">Nombre</th>
									<th class="px-3 py-2 font-semibold">Descripción</th>
									<th class="px-3 py-2 font-semibold">Estado</th>
									<th class="px-3 py-2 text-right font-semibold">Acciones</th>
								</tr>
							</thead>
							<tbody>
								{#each categorias as item (item.id)}
									<tr class="border-b border-border align-top">
										<td class="px-3 py-3 font-medium text-foreground">{item.nombre}</td>
										<td class="max-w-md px-3 py-3 text-foreground">{item.descripcion || '—'}</td>
										<td class="px-3 py-3">
											<span
												class="inline-block rounded-full px-2 py-0.5 text-xs font-medium ring-1 {item.activo
													? 'bg-success-muted text-success-foreground ring-success-border'
													: 'bg-danger-muted text-danger-foreground ring-danger-border'}"
											>
												{item.activo ? 'activo' : 'inactivo'}
											</span>
										</td>
										<td class="px-3 py-3 text-right">
											<button
												type="button"
												onclick={() => openEditCategoria(item)}
												class="rounded-lg border border-input bg-surface px-3 py-1.5 text-sm font-medium text-foreground transition hover:bg-surface-muted"
											>
												Editar
											</button>
										</td>
									</tr>
								{:else}
									<tr>
										<td colspan="4" class="px-3 py-6 text-center text-muted-foreground">
											No hay categorías registradas.
										</td>
									</tr>
								{/each}
							</tbody>
						</table>
					{:else if activeTab === 'ubicaciones'}
						<table class="w-full min-w-[760px] border-collapse text-left text-sm">
							<thead>
								<tr
									class="border-b border-border text-xs tracking-wide text-muted-foreground uppercase"
								>
									<th class="px-3 py-2 font-semibold">Nombre</th>
									<th class="px-3 py-2 font-semibold">Edificio</th>
									<th class="px-3 py-2 font-semibold">Piso</th>
									<th class="px-3 py-2 font-semibold">Descripción</th>
									<th class="px-3 py-2 font-semibold">Estado</th>
									<th class="px-3 py-2 text-right font-semibold">Acciones</th>
								</tr>
							</thead>
							<tbody>
								{#each ubicaciones as item (item.id)}
									<tr class="border-b border-border align-top">
										<td class="px-3 py-3 font-medium text-foreground">{item.nombre}</td>
										<td class="px-3 py-3 text-foreground">{item.edificio}</td>
										<td class="px-3 py-3 text-foreground">{item.piso || '—'}</td>
										<td class="max-w-xs px-3 py-3 text-foreground">{item.descripcion || '—'}</td>
										<td class="px-3 py-3">
											<span
												class="inline-block rounded-full px-2 py-0.5 text-xs font-medium ring-1 {item.activo
													? 'bg-success-muted text-success-foreground ring-success-border'
													: 'bg-danger-muted text-danger-foreground ring-danger-border'}"
											>
												{item.activo ? 'activo' : 'inactivo'}
											</span>
										</td>
										<td class="px-3 py-3 text-right">
											<button
												type="button"
												onclick={() => openEditUbicacion(item)}
												class="rounded-lg border border-input bg-surface px-3 py-1.5 text-sm font-medium text-foreground transition hover:bg-surface-muted"
											>
												Editar
											</button>
										</td>
									</tr>
								{:else}
									<tr>
										<td colspan="6" class="px-3 py-6 text-center text-muted-foreground">
											No hay ubicaciones registradas.
										</td>
									</tr>
								{/each}
							</tbody>
						</table>
					{:else if activeTab === 'departamentos'}
						<table class="w-full min-w-[620px] border-collapse text-left text-sm">
							<thead>
								<tr
									class="border-b border-border text-xs tracking-wide text-muted-foreground uppercase"
								>
									<th class="px-3 py-2 font-semibold">Nombre</th>
									<th class="px-3 py-2 font-semibold">Descripción</th>
									<th class="px-3 py-2 font-semibold">Estado</th>
									<th class="px-3 py-2 text-right font-semibold">Acciones</th>
								</tr>
							</thead>
							<tbody>
								{#each departamentos as item (item.id)}
									<tr class="border-b border-border align-top">
										<td class="px-3 py-3 font-medium text-foreground">{item.nombre}</td>
										<td class="max-w-md px-3 py-3 text-foreground">{item.descripcion || '—'}</td>
										<td class="px-3 py-3">
											<span
												class="inline-block rounded-full px-2 py-0.5 text-xs font-medium ring-1 {item.activo
													? 'bg-success-muted text-success-foreground ring-success-border'
													: 'bg-danger-muted text-danger-foreground ring-danger-border'}"
											>
												{item.activo ? 'activo' : 'inactivo'}
											</span>
										</td>
										<td class="px-3 py-3 text-right">
											<button
												type="button"
												onclick={() => openEditDepartamento(item)}
												class="rounded-lg border border-input bg-surface px-3 py-1.5 text-sm font-medium text-foreground transition hover:bg-surface-muted"
											>
												Editar
											</button>
										</td>
									</tr>
								{:else}
									<tr>
										<td colspan="4" class="px-3 py-6 text-center text-muted-foreground">
											No hay departamentos registrados.
										</td>
									</tr>
								{/each}
							</tbody>
						</table>
					{:else}
						<table class="w-full min-w-[760px] border-collapse text-left text-sm">
							<thead>
								<tr
									class="border-b border-border text-xs tracking-wide text-muted-foreground uppercase"
								>
									<th class="px-3 py-2 font-semibold">Nombre completo</th>
									<th class="px-3 py-2 font-semibold">Cargo</th>
									<th class="px-3 py-2 font-semibold">Departamento</th>
									<th class="px-3 py-2 font-semibold">Estado</th>
									<th class="px-3 py-2 text-right font-semibold">Acciones</th>
								</tr>
							</thead>
							<tbody>
								{#each responsables as item (item.id)}
									<tr class="border-b border-border align-top">
										<td class="px-3 py-3 font-medium text-foreground">{item.nombre_completo}</td>
										<td class="px-3 py-3 text-foreground">{item.cargo}</td>
										<td class="px-3 py-3 text-foreground">{item.departamento_nombre || '—'}</td>
										<td class="px-3 py-3">
											<span
												class="inline-block rounded-full px-2 py-0.5 text-xs font-medium ring-1 {item.activo
													? 'bg-success-muted text-success-foreground ring-success-border'
													: 'bg-danger-muted text-danger-foreground ring-danger-border'}"
											>
												{item.activo ? 'activo' : 'inactivo'}
											</span>
										</td>
										<td class="px-3 py-3 text-right">
											<button
												type="button"
												onclick={() => openEditResponsable(item)}
												class="rounded-lg border border-input bg-surface px-3 py-1.5 text-sm font-medium text-foreground transition hover:bg-surface-muted"
											>
												Editar
											</button>
										</td>
									</tr>
								{:else}
									<tr>
										<td colspan="5" class="px-3 py-6 text-center text-muted-foreground">
											No hay responsables registrados.
										</td>
									</tr>
								{/each}
							</tbody>
						</table>
					{/if}
				</div>
			</section>
		{/if}
	</div>
