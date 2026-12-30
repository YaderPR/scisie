<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import Avatar from '#lib/components/Avatar.svelte';
	import {
		ApiError,
		uploadOwnAvatar,
		type CurrentUserResponse
	} from '#lib/api/client';
	import { clearLocalSession } from '#lib/auth/oidc';
	import { sessionStore } from '#lib/auth/session.svelte';

	type PageStatus = 'loading' | 'ready' | 'forbidden' | 'error';

	let status = $state<PageStatus>('loading');
	let session = $state<CurrentUserResponse | null>(null);
	let pageError = $state('');

	let avatarInput = $state<HTMLInputElement | null>(null);
	let selectedFile = $state<File | null>(null);
	let uploading = $state(false);
	let uploadError = $state('');
	let successMessage = $state('');

	const MAX_AVATAR_BYTES = 512 * 1024;
	const AVATAR_TYPES = ['image/png', 'image/jpeg', 'image/webp'];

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
		successMessage = '';
	}

	async function handleSubmit(event: SubmitEvent) {
		event.preventDefault();
		if (!session || uploading) return;
		uploadError = '';
		successMessage = '';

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
			successMessage = 'Avatar actualizado correctamente.';
			selectedFile = null;
			if (avatarInput) avatarInput.value = '';
		} catch (error) {
			if (error instanceof ApiError && error.status === 401) {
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

	<div>
		{#if status === 'loading'}
			<section class="rounded-xl bg-surface p-8 shadow-sm">
				<p class="text-sm font-semibold tracking-wide text-primary uppercase">SCISIE</p>
				<h1 class="mt-2 text-2xl font-bold text-foreground">Cargando tu perfil…</h1>
				<p class="mt-3 text-muted-foreground">Verificando sesión en authz-service.</p>
			</section>
		{:else if status === 'forbidden'}
			<section class="rounded-xl bg-surface p-8 shadow-sm">
				<p class="text-sm font-semibold tracking-wide text-primary uppercase">SCISIE</p>
				<h1 class="mt-2 text-2xl font-bold text-foreground">Acceso bloqueado</h1>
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
				<h1 class="mt-2 text-2xl font-bold text-foreground">No se pudo cargar tu perfil</h1>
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
			<section class="rounded-xl bg-surface p-6 shadow-sm sm:p-8">
				<p class="text-sm font-semibold tracking-wide text-primary uppercase">Cuenta</p>
				<h1 class="mt-1 text-2xl font-bold text-foreground">Mi perfil</h1>
				<p class="mt-2 text-sm text-muted-foreground">
					Consulta tus datos de identidad y actualiza tu avatar. Tu rol y tu estado son de solo
					lectura en esta vista: solo un administrador puede modificarlos desde Gestión de usuarios.
				</p>

				<div class="mt-6 flex flex-wrap items-center gap-6 rounded-xl border border-border bg-surface-muted p-5">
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
							<p class="mt-2 text-xs text-muted-foreground">Aún no tienes avatar; se muestra tu inicial.</p>
						{/if}
					</div>
				</div>

				<form onsubmit={handleSubmit} class="mt-6 space-y-4 rounded-xl border border-border p-5">
					<h2 class="text-lg font-semibold text-foreground">Actualizar avatar</h2>
					<p class="text-sm text-muted-foreground">
						Formatos admitidos: PNG, JPEG o WebP, con un máximo de 512 KB. El servidor valida la
						firma y decodifica la imagen; no se aceptan SVG ni contenido activo.
					</p>

					{#if uploadError}
						<p role="alert" class="rounded-lg border border-danger-border bg-danger-muted px-3 py-2 text-sm text-danger-foreground">
							{uploadError}
						</p>
					{/if}
					{#if successMessage}
						<p role="status" class="rounded-lg border border-success-border bg-success-muted px-3 py-2 text-sm text-success-foreground">
							{successMessage}
						</p>
					{/if}

					<div>
						<label for="avatar-file" class="block text-sm font-medium text-foreground">
							Imagen del avatar
						</label>
						<input
							bind:this={avatarInput}
							id="avatar-file"
							type="file"
							accept="image/png,image/jpeg,image/webp"
							onchange={handleFileChange}
							disabled={uploading}
							class="mt-1 block w-full text-sm text-foreground file:mr-3 file:rounded-lg file:border-0 file:bg-primary file:px-3 file:py-1.5 file:text-sm file:font-medium file:text-emphasis-foreground hover:file:bg-primary disabled:opacity-60"
						/>
					</div>

					<div class="flex flex-wrap gap-3">
						<button
							type="submit"
							disabled={uploading || !selectedFile}
							class="rounded-lg bg-primary px-4 py-2.5 font-medium text-emphasis-foreground transition hover:bg-primary/90 disabled:cursor-not-allowed disabled:opacity-60"
						>
							{uploading ? 'Subiendo avatar…' : 'Guardar avatar'}
						</button>
						<a
							href="/"
							class="rounded-lg border border-input bg-surface px-4 py-2.5 font-medium text-foreground transition hover:bg-surface-muted"
						>
							Volver al inicio
						</a>
					</div>
				</form>

				<dl class="mt-6 grid gap-4 rounded-lg border border-border bg-surface-muted p-4 sm:grid-cols-2">
					<div>
						<dt class="text-xs font-semibold tracking-wide text-muted-foreground uppercase">
							Identificador (sub)
						</dt>
						<dd class="mt-1 font-mono text-sm break-all text-foreground">{session.sub}</dd>
					</div>
					{#if session.estado}
						<div>
							<dt class="text-xs font-semibold tracking-wide text-muted-foreground uppercase">Estado</dt>
							<dd class="mt-1 text-sm text-foreground">{session.estado}</dd>
						</div>
					{/if}
					{#if session.roles}
						<div class="sm:col-span-2">
							<dt class="text-xs font-semibold tracking-wide text-muted-foreground uppercase">Roles</dt>
							<dd class="mt-1 flex flex-wrap gap-1.5">
								{#each session.roles as role (role.id)}
									<span
										class="rounded-full px-2 py-0.5 text-xs font-medium ring-1 {role.activo
											? 'bg-primary-muted text-primary ring-primary-border'
											: 'bg-surface-muted text-muted-foreground ring-border'}"
									>
										{role.nombre}{role.activo ? '' : ' (inactivo)'}
									</span>
								{:else}
									<span class="text-sm text-muted-foreground">Sin roles asignados</span>
								{/each}
							</dd>
						</div>
					{/if}
				</dl>
			</section>
		{/if}
	</div>
