<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import {
		ApiError,
		createRole,
		listPermissions,
		listRoles,
		updateRole,
		type CurrentUserResponse,
		type Permission,
		type Role
	} from '#lib/api/client';
	import { clearLocalSession } from '#lib/auth/oidc';
	import { sessionStore } from '#lib/auth/session.svelte';

	type PageStatus = 'loading' | 'ready' | 'forbidden' | 'error';

	let status = $state<PageStatus>('loading');
	let session = $state<CurrentUserResponse | null>(null);
	let roles = $state<Role[]>([]);
	let permissions = $state<Permission[]>([]);
	let pageError = $state('');
	let successMessage = $state('');

	let formOpen = $state(false);
	let editingRole = $state<Role | null>(null);
	let formNombre = $state('');
	let formDescripcion = $state('');
	let formActivo = $state(true);
	let selectedPermisos = $state<string[]>([]);
	let confirmDeactivate = $state(false);
	let submitting = $state(false);
	let formError = $state('');

	const groupedPermissions = $derived.by(() => {
		const groups = new Map<string, Permission[]>();
		for (const permission of permissions) {
			const existing = groups.get(permission.modulo) ?? [];
			existing.push(permission);
			groups.set(permission.modulo, existing);
		}
		return Array.from(groups.entries());
	});

	const editingIsAdmin = $derived(
		editingRole?.nombre.trim().toLowerCase() === 'administrador'
	);
	const editingIsSystem = $derived(Boolean(editingRole?.es_sistema));
	const needsDeactivateConfirm = $derived(
		Boolean(editingRole && !editingRole.es_sistema && editingRole.activo && !formActivo)
	);
	const canSubmit = $derived(!submitting && (!needsDeactivateConfirm || confirmDeactivate));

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
			if (!current.permisos?.includes('roles.gestionar')) {
				pageError = 'No tienes permiso para gestionar roles y permisos.';
				status = 'forbidden';
				return;
			}

			const [roleList, permissionList] = await Promise.all([listRoles(), listPermissions()]);
			roles = roleList;
			permissions = permissionList;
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
		pageError = 'No se pudo cargar la gestión de roles. Inténtalo de nuevo.';
		return 'error';
	}

	function openCreate() {
		editingRole = null;
		formNombre = '';
		formDescripcion = '';
		formActivo = true;
		selectedPermisos = [];
		confirmDeactivate = false;
		formError = '';
		successMessage = '';
		formOpen = true;
	}

	function openEdit(role: Role) {
		editingRole = role;
		formNombre = role.nombre;
		formDescripcion = role.descripcion;
		formActivo = role.activo;
		const isAdmin = role.nombre.trim().toLowerCase() === 'administrador';
		const reservedKeys = new Set(
			permissions.filter((permission) => permission.reservado_administrador).map((p) => p.clave)
		);
		selectedPermisos = role.permisos.filter((key) => isAdmin || !reservedKeys.has(key));
		confirmDeactivate = false;
		formError = '';
		successMessage = '';
		formOpen = true;
	}

	function closeForm() {
		if (submitting) return;
		formOpen = false;
		editingRole = null;
		formError = '';
	}

	async function handleSubmit(event: SubmitEvent) {
		event.preventDefault();
		formError = '';

		if (!formNombre.trim()) {
			formError = 'El nombre del rol es obligatorio.';
			return;
		}
		if (selectedPermisos.length === 0) {
			formError = 'Debes seleccionar al menos un permiso.';
			return;
		}
		if (needsDeactivateConfirm && !confirmDeactivate) {
			formError = 'Debes confirmar la desactivación del rol.';
			return;
		}

		submitting = true;
		try {
			if (editingRole) {
				const updated = await updateRole(editingRole.id, {
					nombre: formNombre.trim(),
					descripcion: formDescripcion.trim(),
					permisos: [...selectedPermisos],
					activo: formActivo
				});
				successMessage = `Rol «${updated.nombre}» actualizado.`;
			} else {
				const created = await createRole({
					nombre: formNombre.trim(),
					descripcion: formDescripcion.trim(),
					permisos: [...selectedPermisos]
				});
				successMessage = `Rol «${created.nombre}» creado.`;
			}

			roles = await listRoles();
			formOpen = false;
			editingRole = null;
		} catch (error) {
			if (!(await handleSubmitError(error))) {
				formError =
					error instanceof Error ? error.message : 'No se pudo guardar el rol. Inténtalo de nuevo.';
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
	<title>Roles y permisos — SCISIE</title>
</svelte:head>

	<div>
		{#if status === 'loading'}
			<section class="rounded-xl bg-surface p-8 shadow-sm">
				<p class="text-sm font-semibold tracking-wide text-primary uppercase">SCISIE</p>
				<h1 class="mt-2 text-2xl font-bold text-foreground">Cargando roles…</h1>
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
				<h1 class="mt-2 text-2xl font-bold text-foreground">No se pudieron cargar los roles</h1>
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
						<p class="text-sm font-semibold tracking-wide text-primary uppercase">Administración</p>
						<h1 class="mt-1 text-2xl font-bold text-foreground">Roles y permisos</h1>
						<p class="mt-2 max-w-2xl text-sm text-muted-foreground">
							Los roles agrupan permisos granulares por módulo. Los roles del sistema no se pueden
							renombrar ni desactivar; el rol administrador conserva siempre los permisos de gestión
							de usuarios y roles.
						</p>
					</div>
					<button
						type="button"
						onclick={openCreate}
						class="rounded-lg bg-primary px-4 py-2.5 font-medium text-emphasis-foreground transition hover:bg-primary/90"
					>
						Nuevo rol
					</button>
				</div>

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
						<div class="flex flex-wrap items-center justify-between gap-2">
							<h2 class="text-lg font-semibold text-foreground">
								{editingRole ? `Editar rol «${editingRole.nombre}»` : 'Nuevo rol'}
							</h2>
							{#if editingIsSystem}
								<span
									class="rounded-full bg-border px-2 py-0.5 text-xs font-medium text-foreground"
								>
									Rol del sistema
								</span>
							{/if}
						</div>

						{#if formError}
							<p
								role="alert"
								class="rounded-lg border border-danger-border bg-danger-muted px-3 py-2 text-sm text-danger-foreground"
							>
								{formError}
							</p>
						{/if}

						<div class="grid gap-4 sm:grid-cols-2">
							<div>
								<label for="rol-nombre" class="block text-sm font-medium text-foreground">
									Nombre
								</label>
								<input
									id="rol-nombre"
									type="text"
									bind:value={formNombre}
									required
									minlength="2"
									maxlength="64"
									disabled={editingIsSystem}
									class="mt-1 w-full rounded-lg border border-input bg-surface px-3 py-2 text-foreground focus:border-primary focus:outline-none disabled:cursor-not-allowed disabled:bg-surface-muted disabled:text-muted-foreground"
								/>
								{#if editingIsSystem}
									<p class="mt-1 text-xs text-muted-foreground">
										El nombre de un rol del sistema no se puede cambiar.
									</p>
								{/if}
							</div>
							<div>
								<label for="rol-descripcion" class="block text-sm font-medium text-foreground">
									Descripción
								</label>
								<input
									id="rol-descripcion"
									type="text"
									bind:value={formDescripcion}
									maxlength="255"
									class="mt-1 w-full rounded-lg border border-input bg-surface px-3 py-2 text-foreground focus:border-primary focus:outline-none"
								/>
							</div>
						</div>

						<fieldset>
							<legend class="text-sm font-medium text-foreground">Permisos</legend>
							<p class="mt-1 text-xs text-muted-foreground">
								Los permisos <span class="font-mono">usuarios.gestionar</span> y
								<span class="font-mono">roles.gestionar</span> están reservados al rol administrador.
							</p>
							<div class="mt-3 space-y-4">
								{#each groupedPermissions as [modulo, items] (modulo)}
									<div class="rounded-lg border border-border bg-surface p-3">
										<p class="text-xs font-semibold tracking-wide text-muted-foreground uppercase">
											{modulo}
										</p>
										<div class="mt-2 grid gap-2 sm:grid-cols-2">
											{#each items as permission (permission.clave)}
												<label
													class="flex items-start gap-2 text-sm {permission.reservado_administrador &&
													!editingIsAdmin
														? 'text-muted-foreground'
														: 'text-foreground'}"
												>
													{#if permission.reservado_administrador}
														<input
															type="checkbox"
															class="mt-0.5"
															checked={editingIsAdmin}
															disabled
														/>
													{:else}
														<input
															type="checkbox"
															class="mt-0.5"
															bind:group={selectedPermisos}
															value={permission.clave}
														/>
													{/if}
													<span>
														<span class="font-mono text-xs font-medium">{permission.clave}</span>
														<span class="block text-xs text-muted-foreground">
															{permission.descripcion}
														</span>
													</span>
												</label>
											{/each}
										</div>
									</div>
								{/each}
							</div>
						</fieldset>

						{#if editingRole}
							<div class="space-y-3">
								{#if editingIsSystem}
									<p class="text-sm text-muted-foreground">
										Los roles del sistema permanecen siempre activos.
									</p>
								{:else}
									<label class="flex items-center gap-2 text-sm font-medium text-foreground">
										<input
											type="checkbox"
											checked={formActivo}
											onchange={(event) => {
												formActivo = event.currentTarget.checked;
												if (formActivo) confirmDeactivate = false;
											}}
										/>
										Rol activo
									</label>

									{#if needsDeactivateConfirm}
										<div
											class="rounded-lg border border-warning-border bg-warning-muted p-3 text-sm text-warning-foreground"
										>
											<p>
												Al desactivar el rol, los usuarios que lo tengan asignado dejarán de recibir
												sus permisos efectivos. No se puede asignar un rol inactivo a nuevos
												usuarios.
											</p>
											<label class="mt-2 flex items-start gap-2 font-medium">
												<input type="checkbox" class="mt-0.5" bind:checked={confirmDeactivate} />
												<span>Confirmo que deseo desactivar este rol</span>
											</label>
										</div>
									{/if}
								{/if}
							</div>
						{:else}
							<p class="text-sm text-muted-foreground">
								El rol se crea activo. Solo el administrador puede gestionar usuarios y roles.
							</p>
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
										: editingRole
											? 'Guardar cambios'
											: 'Crear rol'}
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

				<div class="mt-6 overflow-x-auto">
					<table class="w-full min-w-[680px] border-collapse text-left text-sm">
						<thead>
							<tr class="border-b border-border text-xs tracking-wide text-muted-foreground uppercase">
								<th class="px-3 py-2 font-semibold">Rol</th>
								<th class="px-3 py-2 font-semibold">Descripción</th>
								<th class="px-3 py-2 font-semibold">Permisos</th>
								<th class="px-3 py-2 font-semibold">Estado</th>
								<th class="px-3 py-2 text-right font-semibold">Acciones</th>
							</tr>
						</thead>
						<tbody>
							{#each roles as role (role.id)}
								<tr class="border-b border-border align-top">
									<td class="px-3 py-3">
										<span class="font-medium text-foreground">{role.nombre}</span>
										{#if role.es_sistema}
											<span
												class="ml-1 rounded-full bg-surface-muted px-2 py-0.5 text-xs font-medium text-muted-foreground ring-1 ring-border"
											>
												sistema
											</span>
										{/if}
										<span class="mt-1 block font-mono text-xs break-all text-muted-foreground"
											>{role.id}</span
										>
									</td>
									<td class="max-w-xs px-3 py-3 text-foreground">{role.descripcion || '—'}</td>
									<td class="px-3 py-3 text-foreground">
										{role.permisos.length}
										{role.permisos.length === 1 ? 'permiso' : 'permisos'}
									</td>
									<td class="px-3 py-3">
										<span
											class="inline-block rounded-full px-2 py-0.5 text-xs font-medium ring-1 {role.activo
												? 'bg-success-muted text-success-foreground ring-success-border'
												: 'bg-danger-muted text-danger-foreground ring-danger-border'}"
										>
											{role.activo ? 'activo' : 'inactivo'}
										</span>
									</td>
									<td class="px-3 py-3 text-right">
										<button
											type="button"
											onclick={() => openEdit(role)}
											class="rounded-lg border border-input bg-surface px-3 py-1.5 text-sm font-medium text-foreground transition hover:bg-surface-muted"
										>
											Editar
										</button>
									</td>
								</tr>
							{:else}
								<tr>
									<td colspan="5" class="px-3 py-6 text-center text-muted-foreground">
										No hay roles registrados.
									</td>
								</tr>
							{/each}
						</tbody>
					</table>
				</div>
			</section>
		{/if}
	</div>
