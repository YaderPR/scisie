<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import Avatar from '#lib/components/Avatar.svelte';
	import {
		ApiError,
		createUser,
		listRoles,
		listUsers,
		updateUser,
		uploadUserAvatar,
		type CurrentUserResponse,
		type Role,
		type User
	} from '#lib/api/client';
	import { clearLocalSession } from '#lib/auth/oidc';
	import { sessionStore } from '#lib/auth/session.svelte';

	type PageStatus = 'loading' | 'ready' | 'forbidden' | 'error';

	let status = $state<PageStatus>('loading');
	let session = $state<CurrentUserResponse | null>(null);
	let users = $state<User[]>([]);
	let roles = $state<Role[]>([]);
	let pageError = $state('');
	let successMessage = $state('');

	let formOpen = $state(false);
	let editing = $state<User | null>(null);
	let formNombre = $state('');
	let formEmail = $state('');
	let selectedRoles = $state<string[]>([]);
	let formActivo = $state(true);
	let confirmDeactivate = $state(false);
	let submitting = $state(false);
	let formError = $state('');
	let avatarUploading = $state(false);
	let avatarError = $state('');

	const MAX_AVATAR_BYTES = 512 * 1024;
	const AVATAR_TYPES = ['image/png', 'image/jpeg', 'image/webp'];

	const activeRoles = $derived(roles.filter((role) => role.activo));
	const needsDeactivateConfirm = $derived(
		Boolean(editing && editing.estado === 'activo' && !formActivo)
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
			if (!current.permisos?.includes('usuarios.gestionar')) {
				pageError = 'No tienes permiso para gestionar usuarios.';
				status = 'forbidden';
				return;
			}

			const [userList, roleList] = await Promise.all([listUsers(), listRoles()]);
			users = userList;
			roles = roleList;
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
		pageError = 'No se pudo cargar la gestión de usuarios. Inténtalo de nuevo.';
		return 'error';
	}

	function openCreate() {
		editing = null;
		formNombre = '';
		formEmail = '';
		selectedRoles = [];
		formActivo = true;
		confirmDeactivate = false;
		formError = '';
		avatarError = '';
		successMessage = '';
		formOpen = true;
	}

	function openEdit(user: User) {
		editing = user;
		formNombre = user.nombre;
		formEmail = user.email;
		// Solo se ofrecen roles activos: el backend rechaza asignar roles inactivos.
		selectedRoles = user.roles.filter((role) => role.activo).map((role) => role.id);
		formActivo = user.estado === 'activo';
		confirmDeactivate = false;
		formError = '';
		avatarError = '';
		successMessage = '';
		formOpen = true;
	}

	function closeForm() {
		if (submitting || avatarUploading) return;
		formOpen = false;
		editing = null;
		formError = '';
		avatarError = '';
	}

	async function handleAdminAvatarChange(event: Event) {
		const input = event.currentTarget as HTMLInputElement;
		const file = input.files?.[0];
		input.value = '';
		if (!file || !editing) return;

		avatarError = '';
		successMessage = '';
		if (file.size > MAX_AVATAR_BYTES) {
			avatarError = 'El avatar no puede superar 512 KB.';
			return;
		}
		if (!AVATAR_TYPES.includes(file.type)) {
			avatarError = 'El avatar debe ser una imagen PNG, JPEG o WebP.';
			return;
		}

		const target = editing;
		avatarUploading = true;
		try {
			const updated = await uploadUserAvatar(target.sub, file);
			editing = { ...target, avatar: updated };
			users = await listUsers();
			successMessage = `Avatar de «${target.nombre}» actualizado.`;
		} catch (error) {
			if (!(await handleSubmitError(error))) {
				avatarError =
					error instanceof Error
						? error.message
						: 'No se pudo actualizar el avatar. Inténtalo de nuevo.';
			}
		} finally {
			avatarUploading = false;
		}
	}

	async function handleSubmit(event: SubmitEvent) {
		event.preventDefault();
		formError = '';

		if (!formNombre.trim()) {
			formError = 'El nombre es obligatorio.';
			return;
		}
		if (!formEmail.trim()) {
			formError = 'El correo electrónico es obligatorio.';
			return;
		}
		if (selectedRoles.length === 0) {
			formError = 'Debes asignar al menos un rol activo.';
			return;
		}
		if (needsDeactivateConfirm && !confirmDeactivate) {
			formError = 'Debes confirmar la desactivación del usuario.';
			return;
		}

		submitting = true;
		try {
			if (editing) {
				const updated = await updateUser(editing.sub, {
					email: formEmail.trim(),
					nombre: formNombre.trim(),
					roles: [...selectedRoles],
					activo: formActivo
				});
				successMessage = `Usuario «${updated.nombre}» actualizado.`;
			} else {
				const created = await createUser({
					email: formEmail.trim(),
					nombre: formNombre.trim(),
					roles: [...selectedRoles]
				});
				successMessage = `Usuario «${created.nombre}» creado. Rauthy enviará un correo con el enlace de primer acceso.`;
			}

			users = await listUsers();
			formOpen = false;
			editing = null;
		} catch (error) {
			if (!(await handleSubmitError(error))) {
				formError =
					error instanceof Error ? error.message : 'No se pudo guardar el usuario. Inténtalo de nuevo.';
			}
		} finally {
			submitting = false;
		}
	}

	// Devuelve true si el error ya se tradujo a un cambio de pantalla.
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

	function estadoBadgeClass(estado: string): string {
		return estado === 'activo'
			? 'bg-success-muted text-success-foreground ring-success-border'
			: 'bg-danger-muted text-danger-foreground ring-danger-border';
	}
</script>

<svelte:head>
	<title>Usuarios — SCISIE</title>
</svelte:head>

	<div>
		{#if status === 'loading'}
			<section class="rounded-xl bg-surface p-8 shadow-sm">
				<p class="text-sm font-semibold tracking-wide text-primary uppercase">SCISIE</p>
				<h1 class="mt-2 text-2xl font-bold text-foreground">Cargando usuarios…</h1>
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
				<h1 class="mt-2 text-2xl font-bold text-foreground">No se pudieron cargar los usuarios</h1>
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
						<h1 class="mt-1 text-2xl font-bold text-foreground">Usuarios</h1>
						<p class="mt-2 max-w-2xl text-sm text-muted-foreground">
							El alta de identidades y la desactivación lógica se sincronizan con la Admin API de
							Rauthy. SCISIE nunca maneja contraseñas: el primer acceso se envía por correo.
						</p>
					</div>
					<button
						type="button"
						onclick={openCreate}
						class="rounded-lg bg-primary px-4 py-2.5 font-medium text-emphasis-foreground transition hover:bg-primary/90"
					>
						Nuevo usuario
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
								{editing ? `Editar usuario «${editing.nombre}»` : 'Nuevo usuario'}
							</h2>
							{#if editing}
								<span class="font-mono text-xs break-all text-muted-foreground">sub: {editing.sub}</span>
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

						{#if editing}
							<div class="rounded-lg border border-border bg-surface p-4">
								<h3 class="text-sm font-semibold text-foreground">Avatar del usuario</h3>
								<div class="mt-3 flex flex-wrap items-center gap-4">
									<Avatar
										avatar={editing.avatar}
										sub={editing.sub}
										name={editing.nombre}
										alt={`Avatar de ${editing.nombre}`}
										size="lg"
									/>
									<div class="min-w-[220px] flex-1">
										<label for="admin-avatar" class="block text-sm font-medium text-foreground">
											Reemplazar avatar
										</label>
										<input
											id="admin-avatar"
											type="file"
											accept="image/png,image/jpeg,image/webp"
											onchange={handleAdminAvatarChange}
											disabled={avatarUploading}
											class="mt-1 block w-full text-sm text-foreground file:mr-3 file:rounded-lg file:border-0 file:bg-primary file:px-3 file:py-1.5 file:text-sm file:font-medium file:text-emphasis-foreground hover:file:bg-primary disabled:opacity-60"
										/>
										<p class="mt-1 text-xs text-muted-foreground">
											PNG, JPEG o WebP; máximo 512 KB. El servidor valida el contenido real del
											archivo y rechaza SVG u otro contenido activo.
										</p>
										{#if avatarUploading}
											<p class="mt-1 text-sm text-muted-foreground">Subiendo avatar…</p>
										{/if}
										{#if avatarError}
											<p role="alert" class="mt-1 text-sm text-danger-foreground">{avatarError}</p>
										{/if}
									</div>
								</div>
							</div>
						{/if}

						<div class="grid gap-4 sm:grid-cols-2">
							<div>
								<label for="nombre" class="block text-sm font-medium text-foreground">
									Nombre
								</label>
								<input
									id="nombre"
									type="text"
									bind:value={formNombre}
									required
									maxlength="120"
									class="mt-1 w-full rounded-lg border border-input bg-surface px-3 py-2 text-foreground focus:border-primary focus:outline-none"
								/>
							</div>
							<div>
								<label for="email" class="block text-sm font-medium text-foreground">
									Correo electrónico
								</label>
								<input
									id="email"
									type="email"
									bind:value={formEmail}
									required
									maxlength="254"
									class="mt-1 w-full rounded-lg border border-input bg-surface px-3 py-2 text-foreground focus:border-primary focus:outline-none"
								/>
							</div>
						</div>

						<fieldset>
							<legend class="text-sm font-medium text-foreground">Roles</legend>
							<p class="mt-1 text-xs text-muted-foreground">
								Solo se muestran roles activos; el backend rechaza asignar roles inactivos.
							</p>
							<div class="mt-2 grid gap-2 sm:grid-cols-2">
								{#each activeRoles as role (role.id)}
									<label
										class="flex items-start gap-2 rounded-lg border border-border bg-surface px-3 py-2 text-sm text-foreground"
									>
										<input
											type="checkbox"
											class="mt-0.5"
											bind:group={selectedRoles}
											value={role.id}
										/>
										<span>
											<span class="font-medium">{role.nombre}</span>
											{#if role.es_sistema}
												<span class="ml-1 text-xs text-muted-foreground">(sistema)</span>
											{/if}
											{#if role.descripcion}
												<span class="block text-xs text-muted-foreground">{role.descripcion}</span>
											{/if}
										</span>
									</label>
								{/each}
							</div>
							{#if activeRoles.length === 0}
								<p class="mt-2 text-sm text-danger-foreground">
									No hay roles activos disponibles; activa o crea un rol primero.
								</p>
							{/if}
						</fieldset>

						{#if editing}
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
									Usuario activo
								</label>

								{#if needsDeactivateConfirm}
									<div class="rounded-lg border border-warning-border bg-warning-muted p-3 text-sm text-warning-foreground">
										<p>
											Al desactivar el usuario se bloquea su acceso aunque su token siga vigente y
											también se deshabilita en Rauthy. Si es el último administrador activo, el
											servidor rechazará la operación.
										</p>
										<label class="mt-2 flex items-start gap-2 font-medium">
											<input type="checkbox" class="mt-0.5" bind:checked={confirmDeactivate} />
											<span>Confirmo que deseo desactivar este usuario</span>
										</label>
									</div>
								{/if}
							</div>
						{:else}
							<p class="text-sm text-muted-foreground">
								El usuario se crea activo. Rauthy le enviará un correo electrónico con un enlace de
								primer acceso; no se define una contraseña desde SCISIE.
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
										: editing
											? 'Guardar cambios'
											: 'Crear usuario'}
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
					<table class="w-full min-w-[720px] border-collapse text-left text-sm">
						<thead>
							<tr class="border-b border-border text-xs tracking-wide text-muted-foreground uppercase">
								<th class="px-3 py-2 font-semibold">Nombre</th>
								<th class="px-3 py-2 font-semibold">Correo</th>
								<th class="px-3 py-2 font-semibold">Roles</th>
								<th class="px-3 py-2 font-semibold">Estado</th>
								<th class="px-3 py-2 text-right font-semibold">Acciones</th>
							</tr>
						</thead>
						<tbody>
							{#each users as user (user.sub)}
								<tr class="border-b border-border align-top">
									<td class="px-3 py-3">
										<div class="flex items-center gap-3">
											<Avatar
												avatar={user.avatar}
												sub={user.sub}
												name={user.nombre}
												alt={`Avatar de ${user.nombre}`}
												size="sm"
											/>
											<div class="min-w-0">
												<span class="font-medium text-foreground">{user.nombre}</span>
												<span class="mt-1 block font-mono text-xs break-all text-muted-foreground"
													>{user.sub}</span
												>
											</div>
										</div>
									</td>
									<td class="px-3 py-3 break-all text-foreground">{user.email}</td>
									<td class="px-3 py-3">
										<div class="flex flex-wrap gap-1.5">
											{#each user.roles as role (role.id)}
												<span
													class="rounded-full px-2 py-0.5 text-xs font-medium ring-1 {role.activo
														? 'bg-primary-muted text-primary ring-primary-border'
														: 'bg-surface-muted text-muted-foreground ring-border'}"
												>
													{role.nombre}{role.activo ? '' : ' (inactivo)'}
												</span>
											{/each}
										</div>
									</td>
									<td class="px-3 py-3">
										<span
											class="inline-block rounded-full px-2 py-0.5 text-xs font-medium ring-1 {estadoBadgeClass(
												user.estado
											)}"
										>
											{user.estado}
										</span>
									</td>
									<td class="px-3 py-3 text-right">
										<button
											type="button"
											onclick={() => openEdit(user)}
											class="rounded-lg border border-input bg-surface px-3 py-1.5 text-sm font-medium text-foreground transition hover:bg-surface-muted"
										>
											Editar
										</button>
									</td>
								</tr>
							{:else}
								<tr>
									<td colspan="5" class="px-3 py-6 text-center text-muted-foreground">
										No hay usuarios registrados en el espejo local.
									</td>
								</tr>
							{/each}
						</tbody>
					</table>
				</div>
			</section>
		{/if}
	</div>
