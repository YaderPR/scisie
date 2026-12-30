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
	import FileInput from '#lib/components/ui/FileInput.svelte';
	import Input from '#lib/components/ui/Input.svelte';
	import Skeleton from '#lib/components/ui/Skeleton.svelte';
	import Table, { type TableColumn } from '#lib/components/ui/Table.svelte';
	import { toast } from '#lib/design/toast.svelte';

	type PageStatus = 'loading' | 'ready' | 'forbidden' | 'error';
	type UserField = 'nombre' | 'email' | 'roles';

	const COLUMNS: TableColumn[] = [
		{ key: 'nombre', label: 'Nombre' },
		{ key: 'email', label: 'Correo' },
		{ key: 'roles', label: 'Roles' },
		{ key: 'estado', label: 'Estado' },
		{ key: 'acciones', label: 'Acciones', align: 'right' }
	];

	const MAX_AVATAR_BYTES = 512 * 1024;
	const AVATAR_TYPES = ['image/png', 'image/jpeg', 'image/webp'];

	let status = $state<PageStatus>('loading');
	let session = $state<CurrentUserResponse | null>(null);
	let users = $state<User[]>([]);
	let roles = $state<Role[]>([]);
	let pageError = $state('');

	let formOpen = $state(false);
	let editing = $state<User | null>(null);
	let formNombre = $state('');
	let formEmail = $state('');
	let selectedRoles = $state<string[]>([]);
	let formActivo = $state(true);
	let confirmDeactivate = $state(false);
	let submitting = $state(false);
	let formError = $state('');
	let fieldErrors = $state<Partial<Record<UserField, string>>>({});
	let avatarUploading = $state(false);
	let avatarError = $state('');

	const activeRoles = $derived(roles.filter((role) => role.activo));
	const needsDeactivateConfirm = $derived(
		Boolean(editing && editing.estado === 'activo' && !formActivo)
	);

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
		fieldErrors = {};
		avatarError = '';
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
		fieldErrors = {};
		avatarError = '';
		formOpen = true;
	}

	function closeForm() {
		if (submitting || avatarUploading) return;
		formOpen = false;
		editing = null;
		formError = '';
		fieldErrors = {};
		avatarError = '';
	}

	function clearFieldError(field: UserField) {
		if (!fieldErrors[field]) return;
		const next = { ...fieldErrors };
		delete next[field];
		fieldErrors = next;
	}

	function toggleRole(id: string, checked: boolean) {
		if (checked) {
			if (!selectedRoles.includes(id)) selectedRoles = [...selectedRoles, id];
		} else {
			selectedRoles = selectedRoles.filter((item) => item !== id);
		}
		clearFieldError('roles');
	}

	function validateForm(): boolean {
		const errors: Partial<Record<UserField, string>> = {};
		if (!formNombre.trim()) errors.nombre = 'El nombre es obligatorio.';
		if (!formEmail.trim()) errors.email = 'El correo electrónico es obligatorio.';
		if (selectedRoles.length === 0) errors.roles = 'Debes asignar al menos un rol activo.';
		fieldErrors = errors;
		return Object.keys(errors).length === 0;
	}

	async function handleAdminAvatarChange(event: Event) {
		const input = event.currentTarget as HTMLInputElement;
		const file = input.files?.[0];
		input.value = '';
		if (!file || !editing) return;

		avatarError = '';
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
			toast.success(`Avatar de «${target.nombre}» actualizado.`);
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

		if (!validateForm()) return;
		if (needsDeactivateConfirm && !confirmDeactivate) {
			formError = 'Debes confirmar la desactivación del usuario.';
			return;
		}

		submitting = true;
		try {
			let message: string;
			if (editing) {
				const updated = await updateUser(editing.sub, {
					email: formEmail.trim(),
					nombre: formNombre.trim(),
					roles: [...selectedRoles],
					activo: formActivo
				});
				message = `Usuario «${updated.nombre}» actualizado.`;
			} else {
				const created = await createUser({
					email: formEmail.trim(),
					nombre: formNombre.trim(),
					roles: [...selectedRoles]
				});
				message = `Usuario «${created.nombre}» creado. Rauthy enviará un correo con el enlace de primer acceso.`;
			}

			formOpen = false;
			editing = null;
			try {
				users = await listUsers();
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
						: 'No se pudo guardar el usuario. Inténtalo de nuevo.';
			}
		} finally {
			submitting = false;
		}
	}

	// Devuelve true si el error ya se tradujo a un cambio de pantalla.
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
	<title>Usuarios — SCISIE</title>
</svelte:head>

{#if status === 'loading'}
	<PageHeader title="Usuarios" eyebrow="Administración" />
	<Card class="mt-6">
		<p class="text-sm text-muted-foreground">Cargando usuarios…</p>
		<Skeleton class="mt-4" variant="row" count={5} />
	</Card>
{:else if status === 'forbidden'}
	<Card title="Acceso denegado">
		<Alert variant="danger">{pageError}</Alert>
		<Button href="/" variant="outline" class="mt-4">Volver al inicio</Button>
	</Card>
{:else if status === 'error'}
	<Card title="No se pudieron cargar los usuarios">
		<Alert variant="danger">{pageError}</Alert>
		<Button class="mt-4" onclick={load}>Reintentar</Button>
	</Card>
{:else if status === 'ready' && session}
	<PageHeader
		title="Usuarios"
		eyebrow="Administración"
		description="El alta de identidades y la desactivación lógica se sincronizan con la Admin API de Rauthy. SCISIE nunca maneja contraseñas: el primer acceso se envía por correo."
	>
		<Button onclick={openCreate}>Nuevo usuario</Button>
	</PageHeader>

	<div class="mt-6">
		{#if users.length === 0}
			<EmptyState
				icon="users"
				title="No hay usuarios registrados en el espejo local."
				description="Crea un usuario para enviarle el enlace de primer acceso."
				actionLabel="Nuevo usuario"
				onaction={openCreate}
			/>
		{:else}
			<Table class="min-w-[720px]" columns={COLUMNS}>
				{#each users as user (user.sub)}
					<tr class="border-b border-border align-top last:border-b-0">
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
									<span class="mt-1 block font-mono text-xs break-all text-muted-foreground">
										{user.sub}
									</span>
								</div>
							</div>
						</td>
						<td class="px-3 py-3 break-all text-foreground">{user.email}</td>
						<td class="px-3 py-3">
							<div class="flex flex-wrap gap-1.5">
								{#each user.roles as role (role.id)}
									<Badge variant={role.activo ? 'primary' : 'neutral'}>
										{role.nombre}{role.activo ? '' : ' (inactivo)'}
									</Badge>
								{/each}
							</div>
						</td>
						<td class="px-3 py-3">
							<Badge variant={user.estado === 'activo' ? 'success' : 'danger'}>
								{user.estado}
							</Badge>
						</td>
						<td class="px-3 py-3 text-right">
							<Button size="sm" variant="outline" onclick={() => openEdit(user)}>Editar</Button>
						</td>
					</tr>
				{/each}
			</Table>
		{/if}
	</div>

	<Dialog
		bind:open={formOpen}
		title={editing ? `Editar usuario «${editing.nombre}»` : 'Nuevo usuario'}
		size="lg"
	>
		<form onsubmit={handleSubmit} class="space-y-5">
			{#if editing}
				<p class="font-mono text-xs break-all text-muted-foreground">sub: {editing.sub}</p>
			{/if}

			{#if formError}
				<Alert variant="danger">{formError}</Alert>
			{/if}

			{#if editing}
				<section class="rounded-lg border border-border bg-surface p-4">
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
							<FormField
								label="Reemplazar avatar"
								htmlFor="admin-avatar"
								hint="PNG, JPEG o WebP; máximo 512 KB"
								error={avatarError}
							>
								<FileInput
									inputId="admin-avatar"
									accept="image/png,image/jpeg,image/webp"
									onchange={handleAdminAvatarChange}
									disabled={avatarUploading}
									invalid={Boolean(avatarError)}
								/>
							</FormField>
							<p class="mt-1 text-xs text-muted-foreground">
								El servidor valida el contenido real del archivo y rechaza SVG u otro contenido
								activo.
							</p>
							{#if avatarUploading}
								<p class="mt-1 text-sm text-muted-foreground">Subiendo avatar…</p>
							{/if}
						</div>
					</div>
				</section>
			{/if}

			<div class="grid gap-4 sm:grid-cols-2">
				<FormField
					label="Nombre"
					htmlFor="nombre"
					required
					error={fieldErrors.nombre}
				>
					<Input
						inputId="nombre"
						bind:value={formNombre}
						required
						maxlength={120}
						invalid={Boolean(fieldErrors.nombre)}
						oninput={() => clearFieldError('nombre')}
					/>
				</FormField>
				<FormField
					label="Correo electrónico"
					htmlFor="email"
					required
					error={fieldErrors.email}
				>
					<Input
						inputId="email"
						type="email"
						bind:value={formEmail}
						required
						maxlength={254}
						invalid={Boolean(fieldErrors.email)}
						oninput={() => clearFieldError('email')}
					/>
				</FormField>
			</div>

			<fieldset>
				<legend class="text-sm font-medium text-foreground">Roles</legend>
				<p class="mt-1 text-xs text-muted-foreground">
					Solo se muestran roles activos; el backend rechaza asignar roles inactivos.
				</p>
				<div class="mt-2 grid gap-2 sm:grid-cols-2">
					{#each activeRoles as role (role.id)}
						<Checkbox
							checked={selectedRoles.includes(role.id)}
							class="rounded-lg border border-border bg-surface px-3 py-2"
							onchange={(event) => {
								toggleRole(role.id, (event.currentTarget as HTMLInputElement).checked);
							}}
						>
							<span>
								<span class="font-medium">{role.nombre}</span>
								{#if role.es_sistema}
									<span class="ml-1 text-xs text-muted-foreground">(sistema)</span>
								{/if}
								{#if role.descripcion}
									<span class="block text-xs text-muted-foreground">{role.descripcion}</span>
								{/if}
							</span>
						</Checkbox>
					{/each}
				</div>
				{#if activeRoles.length === 0}
					<Alert variant="warning" class="mt-2">
						No hay roles activos disponibles; activa o crea un rol primero.
					</Alert>
				{/if}
				{#if fieldErrors.roles}
					<p role="alert" class="mt-2 text-xs text-danger-foreground">{fieldErrors.roles}</p>
				{/if}
			</fieldset>

			{#if editing}
				<div class="space-y-3">
					<Checkbox
						bind:checked={formActivo}
						label="Usuario activo"
						onchange={(event) => {
							if ((event.currentTarget as HTMLInputElement).checked) confirmDeactivate = false;
						}}
					/>
					{#if needsDeactivateConfirm}
						<Alert variant="warning">
							<p>
								Al desactivar el usuario se bloquea su acceso aunque su token siga vigente y también
								se deshabilita en Rauthy. Si es el último administrador activo, el servidor rechazará
								la operación.
							</p>
							<div class="mt-2">
								<Checkbox
									bind:checked={confirmDeactivate}
									class="font-medium"
									label="Confirmo que deseo desactivar este usuario"
								/>
							</div>
						</Alert>
					{/if}
				</div>
			{:else}
				<p class="text-sm text-muted-foreground">
					El usuario se crea activo. Rauthy le enviará un correo electrónico con un enlace de primer
					acceso; no se define una contraseña desde SCISIE.
				</p>
			{/if}

			<div class="flex flex-wrap justify-end gap-3 pt-2">
				<Button
					variant="outline"
					disabled={submitting || avatarUploading}
					onclick={closeForm}
				>
					Cancelar
				</Button>
				<Button
					type="submit"
					variant={needsDeactivateConfirm ? 'danger' : 'primary'}
					loading={submitting}
					disabled={avatarUploading || (needsDeactivateConfirm && !confirmDeactivate)}
				>
					{needsDeactivateConfirm
						? 'Confirmar desactivación'
						: editing
							? 'Guardar cambios'
							: 'Crear usuario'}
				</Button>
			</div>
		</form>
	</Dialog>
{/if}
