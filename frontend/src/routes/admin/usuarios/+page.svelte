<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import AppHeader from '../../../lib/components/AppHeader.svelte';
	import Avatar from '../../../lib/components/Avatar.svelte';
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
	} from '../../../lib/api/client';
	import { clearLocalSession } from '../../../lib/auth/oidc';
	import { loadSessionOrRedirect } from '../../../lib/auth/session';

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
			const current = await loadSessionOrRedirect();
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
			? 'bg-emerald-50 text-emerald-700 ring-emerald-200'
			: 'bg-red-50 text-red-700 ring-red-200';
	}
</script>

<svelte:head>
	<title>Usuarios — SCISIE</title>
</svelte:head>

<div class="min-h-screen bg-slate-100">
	{#if session && status !== 'loading'}
		<AppHeader {session} current="usuarios" />
	{/if}

	<main class="mx-auto max-w-6xl px-6 py-8">
		{#if status === 'loading'}
			<section class="rounded-xl bg-white p-8 shadow-sm">
				<p class="text-sm font-semibold tracking-wide text-sky-700 uppercase">SCISIE</p>
				<h1 class="mt-2 text-2xl font-bold text-slate-900">Cargando usuarios…</h1>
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
				<h1 class="mt-2 text-2xl font-bold text-slate-900">No se pudieron cargar los usuarios</h1>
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
						<p class="text-sm font-semibold tracking-wide text-sky-700 uppercase">Administración</p>
						<h1 class="mt-1 text-2xl font-bold text-slate-900">Usuarios</h1>
						<p class="mt-2 max-w-2xl text-sm text-slate-600">
							El alta de identidades y la desactivación lógica se sincronizan con la Admin API de
							Rauthy. SCISIE nunca maneja contraseñas: el primer acceso se envía por correo.
						</p>
					</div>
					<button
						type="button"
						onclick={openCreate}
						class="rounded-lg bg-sky-700 px-4 py-2.5 font-medium text-white transition hover:bg-sky-800"
					>
						Nuevo usuario
					</button>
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
						<div class="flex flex-wrap items-center justify-between gap-2">
							<h2 class="text-lg font-semibold text-slate-900">
								{editing ? `Editar usuario «${editing.nombre}»` : 'Nuevo usuario'}
							</h2>
							{#if editing}
								<span class="font-mono text-xs break-all text-slate-500">sub: {editing.sub}</span>
							{/if}
						</div>

						{#if formError}
							<p
								role="alert"
								class="rounded-lg border border-red-200 bg-red-50 px-3 py-2 text-sm text-red-700"
							>
								{formError}
							</p>
						{/if}

						{#if editing}
							<div class="rounded-lg border border-slate-200 bg-white p-4">
								<h3 class="text-sm font-semibold text-slate-900">Avatar del usuario</h3>
								<div class="mt-3 flex flex-wrap items-center gap-4">
									<Avatar
										avatar={editing.avatar}
										sub={editing.sub}
										name={editing.nombre}
										alt={`Avatar de ${editing.nombre}`}
										size="lg"
									/>
									<div class="min-w-[220px] flex-1">
										<label for="admin-avatar" class="block text-sm font-medium text-slate-700">
											Reemplazar avatar
										</label>
										<input
											id="admin-avatar"
											type="file"
											accept="image/png,image/jpeg,image/webp"
											onchange={handleAdminAvatarChange}
											disabled={avatarUploading}
											class="mt-1 block w-full text-sm text-slate-700 file:mr-3 file:rounded-lg file:border-0 file:bg-sky-700 file:px-3 file:py-1.5 file:text-sm file:font-medium file:text-white hover:file:bg-sky-800 disabled:opacity-60"
										/>
										<p class="mt-1 text-xs text-slate-500">
											PNG, JPEG o WebP; máximo 512 KB. El servidor valida el contenido real del
											archivo y rechaza SVG u otro contenido activo.
										</p>
										{#if avatarUploading}
											<p class="mt-1 text-sm text-slate-600">Subiendo avatar…</p>
										{/if}
										{#if avatarError}
											<p role="alert" class="mt-1 text-sm text-red-700">{avatarError}</p>
										{/if}
									</div>
								</div>
							</div>
						{/if}

						<div class="grid gap-4 sm:grid-cols-2">
							<div>
								<label for="nombre" class="block text-sm font-medium text-slate-700">
									Nombre
								</label>
								<input
									id="nombre"
									type="text"
									bind:value={formNombre}
									required
									maxlength="120"
									class="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-slate-900 focus:border-sky-600 focus:outline-none"
								/>
							</div>
							<div>
								<label for="email" class="block text-sm font-medium text-slate-700">
									Correo electrónico
								</label>
								<input
									id="email"
									type="email"
									bind:value={formEmail}
									required
									maxlength="254"
									class="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-slate-900 focus:border-sky-600 focus:outline-none"
								/>
							</div>
						</div>

						<fieldset>
							<legend class="text-sm font-medium text-slate-700">Roles</legend>
							<p class="mt-1 text-xs text-slate-500">
								Solo se muestran roles activos; el backend rechaza asignar roles inactivos.
							</p>
							<div class="mt-2 grid gap-2 sm:grid-cols-2">
								{#each activeRoles as role (role.id)}
									<label
										class="flex items-start gap-2 rounded-lg border border-slate-200 bg-white px-3 py-2 text-sm text-slate-800"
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
												<span class="ml-1 text-xs text-slate-500">(sistema)</span>
											{/if}
											{#if role.descripcion}
												<span class="block text-xs text-slate-500">{role.descripcion}</span>
											{/if}
										</span>
									</label>
								{/each}
							</div>
							{#if activeRoles.length === 0}
								<p class="mt-2 text-sm text-red-700">
									No hay roles activos disponibles; activa o crea un rol primero.
								</p>
							{/if}
						</fieldset>

						{#if editing}
							<div class="space-y-3">
								<label class="flex items-center gap-2 text-sm font-medium text-slate-800">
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
									<div class="rounded-lg border border-amber-300 bg-amber-50 p-3 text-sm text-amber-900">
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
							<p class="text-sm text-slate-600">
								El usuario se crea activo. Rauthy le enviará un correo electrónico con un enlace de
								primer acceso; no se define una contraseña desde SCISIE.
							</p>
						{/if}

						<div class="flex flex-wrap gap-3">
							<button
								type="submit"
								disabled={!canSubmit}
								class="{needsDeactivateConfirm
									? 'bg-red-700 hover:bg-red-800'
									: 'bg-sky-700 hover:bg-sky-800'} rounded-lg px-4 py-2.5 font-medium text-white transition disabled:cursor-not-allowed disabled:opacity-60"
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
								class="rounded-lg border border-slate-300 bg-white px-4 py-2.5 font-medium text-slate-800 transition hover:bg-slate-50 disabled:cursor-not-allowed disabled:opacity-60"
							>
								Cancelar
							</button>
						</div>
					</form>
				{/if}

				<div class="mt-6 overflow-x-auto">
					<table class="w-full min-w-[720px] border-collapse text-left text-sm">
						<thead>
							<tr class="border-b border-slate-200 text-xs tracking-wide text-slate-500 uppercase">
								<th class="px-3 py-2 font-semibold">Nombre</th>
								<th class="px-3 py-2 font-semibold">Correo</th>
								<th class="px-3 py-2 font-semibold">Roles</th>
								<th class="px-3 py-2 font-semibold">Estado</th>
								<th class="px-3 py-2 text-right font-semibold">Acciones</th>
							</tr>
						</thead>
						<tbody>
							{#each users as user (user.sub)}
								<tr class="border-b border-slate-100 align-top">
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
												<span class="font-medium text-slate-900">{user.nombre}</span>
												<span class="mt-1 block font-mono text-xs break-all text-slate-400"
													>{user.sub}</span
												>
											</div>
										</div>
									</td>
									<td class="px-3 py-3 break-all text-slate-700">{user.email}</td>
									<td class="px-3 py-3">
										<div class="flex flex-wrap gap-1.5">
											{#each user.roles as role (role.id)}
												<span
													class="rounded-full px-2 py-0.5 text-xs font-medium ring-1 {role.activo
														? 'bg-sky-50 text-sky-800 ring-sky-200'
														: 'bg-slate-100 text-slate-500 ring-slate-200'}"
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
											class="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-sm font-medium text-slate-800 transition hover:bg-slate-50"
										>
											Editar
										</button>
									</td>
								</tr>
							{:else}
								<tr>
									<td colspan="5" class="px-3 py-6 text-center text-slate-500">
										No hay usuarios registrados en el espejo local.
									</td>
								</tr>
							{/each}
						</tbody>
					</table>
				</div>
			</section>
		{/if}
	</main>
</div>
