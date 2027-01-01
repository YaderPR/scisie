<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import Avatar from '#lib/components/Avatar.svelte';
	import { ApiError, uploadOwnAvatar, type CurrentUserResponse } from '#lib/api/client';
	import { clearLocalSession } from '#lib/auth/oidc';
	import { rememberCurrentLocation } from '#lib/auth/return-to';
	import { sessionStore } from '#lib/auth/session.svelte';
	import FormField from '#lib/components/domain/FormField.svelte';
	import PageHeader from '#lib/components/domain/PageHeader.svelte';
	import Alert from '#lib/components/ui/Alert.svelte';
	import Badge from '#lib/components/ui/Badge.svelte';
	import Button from '#lib/components/ui/Button.svelte';
	import Card from '#lib/components/ui/Card.svelte';
	import FileInput from '#lib/components/ui/FileInput.svelte';
	import Skeleton from '#lib/components/ui/Skeleton.svelte';
	import { toast } from '#lib/design/toast.svelte';

	type PageStatus = 'loading' | 'ready' | 'forbidden' | 'error';

	const PERFIL_DESCRIPTION =
		'Consulta tus datos de identidad y actualiza tu avatar. Tu rol y tu estado son de solo lectura en esta vista: solo un administrador puede modificarlos desde Gestión de usuarios.';
	const MAX_AVATAR_BYTES = 512 * 1024;
	const AVATAR_TYPES = ['image/png', 'image/jpeg', 'image/webp'];

	let status = $state<PageStatus>('loading');
	let session = $state<CurrentUserResponse | null>(null);
	let pageError = $state('');

	let avatarInput = $state<HTMLInputElement | null>(null);
	let selectedFile = $state<File | null>(null);
	let uploading = $state(false);
	let uploadError = $state('');

	const avatarUpdatedLabel = $derived(
		session?.avatar?.actualizado_en
			? new Date(session.avatar.actualizado_en).toLocaleString('es-ES')
			: ''
	);
	const avatarSizeKb = $derived(
		session?.avatar ? Math.max(1, Math.round(session.avatar.tamano_bytes / 1024)) : 0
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
			status = 'ready';
		} catch (error) {
			if (error instanceof ApiError) {
				if (error.status === 403) {
					pageError =
						error.message === 'usuario inactivo'
							? 'Tu usuario está inactivo; no puedes acceder al sistema.'
							: error.message;
					status = 'forbidden';
					return;
				}
				pageError = error.message;
				status = 'error';
				return;
			}
			pageError = 'No se pudo cargar tu perfil. Inténtalo de nuevo.';
			status = 'error';
		}
	}

	function handleFileChange(event: Event) {
		const input = event.currentTarget as HTMLInputElement;
		selectedFile = input.files?.[0] ?? null;
		uploadError = '';
	}

	async function handleSubmit(event: SubmitEvent) {
		event.preventDefault();
		if (!session || uploading) return;
		uploadError = '';

		if (!selectedFile) {
			uploadError = 'Selecciona una imagen para tu avatar.';
			return;
		}
		if (selectedFile.size === 0) {
			uploadError = 'El archivo seleccionado está vacío.';
			return;
		}
		if (selectedFile.size > MAX_AVATAR_BYTES) {
			uploadError = 'El avatar no puede superar 512 KB.';
			return;
		}
		if (!AVATAR_TYPES.includes(selectedFile.type)) {
			uploadError = 'El avatar debe ser una imagen PNG, JPEG o WebP.';
			return;
		}

		uploading = true;
		try {
			const updated = await uploadOwnAvatar(selectedFile);
			session = { ...session, avatar: updated };
			sessionStore.setReady(session);
			selectedFile = null;
			if (avatarInput) avatarInput.value = '';
			toast.success('Avatar actualizado correctamente.');
		} catch (error) {
			if (error instanceof ApiError && error.status === 401) {
				rememberCurrentLocation();
				await clearLocalSession();
				await goto('/login?error=1', { replace: true });
				return;
			}
			if (error instanceof ApiError && error.status === 403 && error.message === 'usuario inactivo') {
				pageError = 'Tu usuario está inactivo; no puedes acceder al sistema.';
				status = 'forbidden';
				return;
			}
			uploadError =
				error instanceof Error
					? error.message
					: 'No se pudo actualizar el avatar. Inténtalo de nuevo.';
		} finally {
			uploading = false;
		}
	}
</script>

<svelte:head>
	<title>Mi perfil — SCISIE</title>
</svelte:head>

{#if status === 'loading'}
	<PageHeader title="Mi perfil" eyebrow="Cuenta" />
	<Card class="mt-6">
		<p class="text-sm text-muted-foreground">Verificando sesión en authz-service.</p>
		<Skeleton class="mt-4" variant="row" count={3} />
	</Card>
{:else if status === 'forbidden'}
	<Card title="Acceso bloqueado">
		<Alert variant="danger">{pageError}</Alert>
		<Button href="/" variant="outline" class="mt-4">Volver al inicio</Button>
	</Card>
{:else if status === 'error'}
	<Card title="No se pudo cargar tu perfil">
		<Alert variant="danger">{pageError}</Alert>
		<Button class="mt-4" onclick={load}>Reintentar</Button>
	</Card>
{:else if status === 'ready' && session}
	<PageHeader title="Mi perfil" eyebrow="Cuenta" description={PERFIL_DESCRIPTION} />

	<div class="mt-6 grid gap-6 lg:grid-cols-3">
		<div class="space-y-6 lg:col-span-2">
			<Card title="Identidad">
				<div class="mt-4 flex flex-wrap items-center gap-6 rounded-lg bg-surface-muted p-5">
					<Avatar avatar={session.avatar} own name={session.nombre ?? ''} size="lg" />
					<div class="min-w-[240px] flex-1">
						<p class="text-lg font-semibold text-foreground">{session.nombre || 'Usuario'}</p>
						<p class="text-sm break-all text-muted-foreground">{session.email}</p>
						{#if session.avatar}
							<p class="mt-2 text-xs text-muted-foreground">
								{session.avatar.mime} · {avatarSizeKb} KB
								{#if avatarUpdatedLabel}
									· actualizado el {avatarUpdatedLabel}
								{/if}
							</p>
						{:else}
							<p class="mt-2 text-xs text-muted-foreground">
								Aún no tienes avatar; se muestra tu inicial.
							</p>
						{/if}
					</div>
				</div>
			</Card>

			<Card title="Actualizar avatar">
				<form onsubmit={handleSubmit} class="mt-4 space-y-4">
					<p class="text-sm text-muted-foreground">
						Formatos admitidos: PNG, JPEG o WebP, con un máximo de 512 KB. El servidor valida la
						firma y decodifica la imagen; no se aceptan SVG ni contenido activo.
					</p>

					<FormField label="Imagen del avatar" htmlFor="avatar-file" error={uploadError}>
						<FileInput
							bind:inputEl={avatarInput}
							inputId="avatar-file"
							accept="image/png,image/jpeg,image/webp"
							onchange={handleFileChange}
							disabled={uploading}
							invalid={Boolean(uploadError)}
						/>
					</FormField>

					<div class="flex flex-wrap gap-3">
						<Button type="submit" loading={uploading} disabled={!selectedFile}>
							Guardar avatar
						</Button>
						<Button variant="outline" href="/">Volver al inicio</Button>
					</div>
				</form>
			</Card>
		</div>

		<Card title="Datos de la cuenta">
			<dl class="mt-4 space-y-4 text-sm">
				<div>
					<dt class="text-xs font-semibold tracking-wide text-muted-foreground uppercase">
						Identificador (sub)
					</dt>
					<dd class="mt-1 font-mono text-sm break-all text-foreground">{session.sub}</dd>
				</div>
				{#if session.estado}
					<div>
						<dt class="text-xs font-semibold tracking-wide text-muted-foreground uppercase">
							Estado
						</dt>
						<dd class="mt-1">
							<Badge variant={session.estado === 'activo' ? 'success' : 'danger'}>
								{session.estado}
							</Badge>
						</dd>
					</div>
				{/if}
				{#if session.roles}
					<div>
						<dt class="text-xs font-semibold tracking-wide text-muted-foreground uppercase">
							Roles
						</dt>
						<dd class="mt-1 flex flex-wrap gap-1.5">
							{#each session.roles as role (role.id)}
								<Badge variant={role.activo ? 'primary' : 'neutral'}>
									{role.nombre}{role.activo ? '' : ' (inactivo)'}
								</Badge>
							{:else}
								<span class="text-sm text-muted-foreground">Sin roles asignados</span>
							{/each}
						</dd>
					</div>
				{/if}
			</dl>
		</Card>
	</div>
{/if}
