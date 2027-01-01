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
	import Skeleton from '#lib/components/ui/Skeleton.svelte';
	import Table, { type TableColumn } from '#lib/components/ui/Table.svelte';
	import { toast } from '#lib/design/toast.svelte';

	type PageStatus = 'loading' | 'ready' | 'forbidden' | 'error';
	type RoleField = 'nombre' | 'permisos';

	const COLUMNS: TableColumn[] = [
		{ key: 'nombre', label: 'Rol' },
		{ key: 'descripcion', label: 'Descripción' },
		{ key: 'permisos', label: 'Permisos' },
		{ key: 'estado', label: 'Estado' },
		{ key: 'acciones', label: 'Acciones', align: 'right' }
	];

	let status = $state<PageStatus>('loading');
	let session = $state<CurrentUserResponse | null>(null);
	let roles = $state<Role[]>([]);
	let permissions = $state<Permission[]>([]);
	let pageError = $state('');

	let formOpen = $state(false);
	let editingRole = $state<Role | null>(null);
	let formNombre = $state('');
	let formDescripcion = $state('');
	let formActivo = $state(true);
	let selectedPermisos = $state<string[]>([]);
	let confirmDeactivate = $state(false);
	let submitting = $state(false);
	let formError = $state('');
	let fieldErrors = $state<Partial<Record<RoleField, string>>>({});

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
		fieldErrors = {};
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
		fieldErrors = {};
		formOpen = true;
	}

	function closeForm() {
		if (submitting) return;
		formOpen = false;
		editingRole = null;
		formError = '';
		fieldErrors = {};
	}

	function clearFieldError(field: RoleField) {
		if (!fieldErrors[field]) return;
		const next = { ...fieldErrors };
		delete next[field];
		fieldErrors = next;
	}

	function togglePermission(key: string, checked: boolean) {
		if (checked) {
			if (!selectedPermisos.includes(key)) selectedPermisos = [...selectedPermisos, key];
		} else {
			selectedPermisos = selectedPermisos.filter((item) => item !== key);
		}
		clearFieldError('permisos');
	}

	function validateForm(): boolean {
		const errors: Partial<Record<RoleField, string>> = {};
		if (!formNombre.trim()) errors.nombre = 'El nombre del rol es obligatorio.';
		if (selectedPermisos.length === 0) errors.permisos = 'Debes seleccionar al menos un permiso.';
		fieldErrors = errors;
		return Object.keys(errors).length === 0;
	}

	async function handleSubmit(event: SubmitEvent) {
		event.preventDefault();
		formError = '';

		if (!validateForm()) return;
		if (needsDeactivateConfirm && !confirmDeactivate) {
			formError = 'Debes confirmar la desactivación del rol.';
			return;
		}

		submitting = true;
		try {
			let message: string;
			if (editingRole) {
				const updated = await updateRole(editingRole.id, {
					nombre: formNombre.trim(),
					descripcion: formDescripcion.trim(),
					permisos: [...selectedPermisos],
					activo: formActivo
				});
				message = `Rol «${updated.nombre}» actualizado.`;
			} else {
				const created = await createRole({
					nombre: formNombre.trim(),
					descripcion: formDescripcion.trim(),
					permisos: [...selectedPermisos]
				});
				message = `Rol «${created.nombre}» creado.`;
			}

			formOpen = false;
			editingRole = null;
			try {
				roles = await listRoles();
				toast.success(message);
			} catch (refreshError) {
				if (!(await handleSubmitError(refreshError))) {
					toast.warning(`${message} Recarga la página para actualizar la lista.`);
				}
			}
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
	<title>Roles y permisos — SCISIE</title>
</svelte:head>

{#if status === 'loading'}
	<PageHeader title="Roles y permisos" eyebrow="Administración" />
	<Card class="mt-6">
		<p class="text-sm text-muted-foreground">Cargando roles…</p>
		<Skeleton class="mt-4" variant="row" count={5} />
	</Card>
{:else if status === 'forbidden'}
	<Card title="Acceso denegado">
		<Alert variant="danger">{pageError}</Alert>
		<Button href="/" variant="outline" class="mt-4">Volver al inicio</Button>
	</Card>
{:else if status === 'error'}
	<Card title="No se pudieron cargar los roles">
		<Alert variant="danger">{pageError}</Alert>
		<Button class="mt-4" onclick={load}>Reintentar</Button>
	</Card>
{:else if status === 'ready' && session}
	<PageHeader
		title="Roles y permisos"
		eyebrow="Administración"
		description="Los roles agrupan permisos granulares por módulo. Los roles del sistema no se pueden renombrar ni desactivar; el rol administrador conserva siempre los permisos de gestión de usuarios y roles."
	>
		<Button onclick={openCreate}>Nuevo rol</Button>
	</PageHeader>

	<div class="mt-6">
		{#if roles.length === 0}
			<EmptyState
				icon="shield-check"
				title="No hay roles registrados."
				description="Crea un rol para agrupar permisos y asignarlo a los usuarios."
				actionLabel="Nuevo rol"
				onaction={openCreate}
			/>
		{:else}
			<Table class="min-w-[680px]" columns={COLUMNS}>
				{#each roles as role (role.id)}
					<tr class="border-b border-border align-top last:border-b-0">
						<td class="px-3 py-3">
							<span class="font-medium text-foreground">{role.nombre}</span>
							{#if role.es_sistema}
								<Badge class="ml-1">sistema</Badge>
							{/if}
							<span class="mt-1 block font-mono text-xs break-all text-muted-foreground">
								{role.id}
							</span>
						</td>
						<td class="max-w-xs px-3 py-3 text-foreground">{role.descripcion || '—'}</td>
						<td class="px-3 py-3 text-foreground">
							{role.permisos.length}
							{role.permisos.length === 1 ? 'permiso' : 'permisos'}
						</td>
						<td class="px-3 py-3">
							<Badge variant={role.activo ? 'success' : 'danger'}>
								{role.activo ? 'activo' : 'inactivo'}
							</Badge>
						</td>
						<td class="px-3 py-3 text-right">
							<Button size="sm" variant="outline" onclick={() => openEdit(role)}>Editar</Button>
						</td>
					</tr>
				{/each}
			</Table>
		{/if}
	</div>

	<Dialog
		bind:open={formOpen}
		title={editingRole ? `Editar rol «${editingRole.nombre}»` : 'Nuevo rol'}
		size="lg"
	>
		<form onsubmit={handleSubmit} class="space-y-5">
			{#if editingIsSystem}
				<div class="flex flex-wrap items-center gap-2">
					<Badge>Rol del sistema</Badge>
					<span class="text-xs text-muted-foreground">
						Los roles del sistema tienen restricciones de edición.
					</span>
				</div>
			{/if}

			{#if formError}
				<Alert variant="danger">{formError}</Alert>
			{/if}

			<div class="grid gap-4 sm:grid-cols-2">
				<FormField
					label="Nombre"
					htmlFor="rol-nombre"
					required
					hint={editingIsSystem ? 'bloqueado en roles del sistema' : undefined}
					error={fieldErrors.nombre}
				>
					<Input
						inputId="rol-nombre"
						bind:value={formNombre}
						required
						minlength={2}
						maxlength={64}
						disabled={editingIsSystem}
						invalid={Boolean(fieldErrors.nombre)}
						oninput={() => clearFieldError('nombre')}
					/>
				</FormField>
				<FormField label="Descripción" htmlFor="rol-descripcion">
					<Input inputId="rol-descripcion" bind:value={formDescripcion} maxlength={255} />
				</FormField>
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
									<Checkbox
										checked={permission.reservado_administrador
											? editingIsAdmin
											: selectedPermisos.includes(permission.clave)}
										disabled={permission.reservado_administrador}
										class={permission.reservado_administrador && !editingIsAdmin
											? 'text-muted-foreground'
											: undefined}
										onchange={(event) => {
											if (!permission.reservado_administrador) {
												togglePermission(
													permission.clave,
													(event.currentTarget as HTMLInputElement).checked
												);
											}
										}}
									>
										<span>
											<span class="font-mono text-xs font-medium">{permission.clave}</span>
											<span class="block text-xs text-muted-foreground">
												{permission.descripcion}
											</span>
										</span>
									</Checkbox>
								{/each}
							</div>
						</div>
					{/each}
				</div>
				{#if fieldErrors.permisos}
					<p role="alert" class="mt-2 text-xs text-danger-foreground">{fieldErrors.permisos}</p>
				{/if}
			</fieldset>

			{#if editingRole}
				<div class="space-y-3">
					{#if editingIsSystem}
						<p class="text-sm text-muted-foreground">
							Los roles del sistema permanecen siempre activos.
						</p>
					{:else}
						<Checkbox
							bind:checked={formActivo}
							label="Rol activo"
							onchange={(event) => {
								if ((event.currentTarget as HTMLInputElement).checked) confirmDeactivate = false;
							}}
						/>
						{#if needsDeactivateConfirm}
							<Alert variant="warning">
								<p>
									Al desactivar el rol, los usuarios que lo tengan asignado dejarán de recibir sus
									permisos efectivos. No se puede asignar un rol inactivo a nuevos usuarios.
								</p>
								<div class="mt-2">
									<Checkbox
										bind:checked={confirmDeactivate}
										class="font-medium"
										label="Confirmo que deseo desactivar este rol"
									/>
								</div>
							</Alert>
						{/if}
					{/if}
				</div>
			{:else}
				<p class="text-sm text-muted-foreground">
					El rol se crea activo. Solo el administrador puede gestionar usuarios y roles.
				</p>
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
						: editingRole
							? 'Guardar cambios'
							: 'Crear rol'}
				</Button>
			</div>
		</form>
	</Dialog>
{/if}
