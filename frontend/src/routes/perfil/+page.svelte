<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import AppHeader from '../../lib/components/AppHeader.svelte';
	import Avatar from '../../lib/components/Avatar.svelte';
	import {
		ApiError,
		uploadOwnAvatar,
		type CurrentUserResponse
	} from '../../lib/api/client';
	import { clearLocalSession } from '../../lib/auth/oidc';
	import { loadSessionOrRedirect } from '../../lib/auth/session';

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
			const current = await loadSessionOrRedirect();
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

<div class="min-h-screen bg-slate-100">
	{#if session && status !== 'loading'}
		<AppHeader {session} current="perfil" />
	{/if}

	<main class="mx-auto max-w-3xl px-6 py-8">
		{#if status === 'loading'}
			<section class="rounded-xl bg-white p-8 shadow-sm">
				<p class="text-sm font-semibold tracking-wide text-sky-700 uppercase">SCISIE</p>
				<h1 class="mt-2 text-2xl font-bold text-slate-900">Cargando tu perfil…</h1>
				<p class="mt-3 text-slate-600">Verificando sesión en authz-service.</p>
			</section>
		{:else if status === 'forbidden'}
			<section class="rounded-xl bg-white p-8 shadow-sm">
				<p class="text-sm font-semibold tracking-wide text-sky-700 uppercase">SCISIE</p>
				<h1 class="mt-2 text-2xl font-bold text-slate-900">Acceso bloqueado</h1>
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
				<h1 class="mt-2 text-2xl font-bold text-slate-900">No se pudo cargar tu perfil</h1>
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
			<section class="rounded-xl bg-white p-6 shadow-sm sm:p-8">
				<p class="text-sm font-semibold tracking-wide text-sky-700 uppercase">Cuenta</p>
				<h1 class="mt-1 text-2xl font-bold text-slate-900">Mi perfil</h1>
				<p class="mt-2 text-sm text-slate-600">
					Consulta tus datos de identidad y actualiza tu avatar. Tu rol y tu estado son de solo
					lectura en esta vista: solo un administrador puede modificarlos desde Gestión de usuarios.
				</p>

				<div class="mt-6 flex flex-wrap items-center gap-6 rounded-xl border border-slate-200 bg-slate-50 p-5">
					<Avatar avatar={session.avatar} own name={session.nombre ?? ''} size="lg" />
					<div class="min-w-[240px] flex-1">
						<p class="text-lg font-semibold text-slate-900">{session.nombre || 'Usuario'}</p>
						<p class="text-sm break-all text-slate-600">{session.email}</p>
						{#if session.avatar}
							<p class="mt-2 text-xs text-slate-500">
								{session.avatar.mime} · {avatarSizeKb} KB
								{#if avatarUpdatedLabel}
									· actualizado el {avatarUpdatedLabel}
								{/if}
							</p>
						{:else}
							<p class="mt-2 text-xs text-slate-500">Aún no tienes avatar; se muestra tu inicial.</p>
						{/if}
					</div>
				</div>

				<form onsubmit={handleSubmit} class="mt-6 space-y-4 rounded-xl border border-slate-200 p-5">
					<h2 class="text-lg font-semibold text-slate-900">Actualizar avatar</h2>
					<p class="text-sm text-slate-600">
						Formatos admitidos: PNG, JPEG o WebP, con un máximo de 512 KB. El servidor valida la
						firma y decodifica la imagen; no se aceptan SVG ni contenido activo.
					</p>

					{#if uploadError}
						<p role="alert" class="rounded-lg border border-red-200 bg-red-50 px-3 py-2 text-sm text-red-700">
							{uploadError}
						</p>
					{/if}
					{#if successMessage}
						<p role="status" class="rounded-lg border border-emerald-200 bg-emerald-50 px-3 py-2 text-sm text-emerald-800">
							{successMessage}
						</p>
					{/if}

					<div>
						<label for="avatar-file" class="block text-sm font-medium text-slate-700">
							Imagen del avatar
						</label>
						<input
							bind:this={avatarInput}
							id="avatar-file"
							type="file"
							accept="image/png,image/jpeg,image/webp"
							onchange={handleFileChange}
							disabled={uploading}
							class="mt-1 block w-full text-sm text-slate-700 file:mr-3 file:rounded-lg file:border-0 file:bg-sky-700 file:px-3 file:py-1.5 file:text-sm file:font-medium file:text-white hover:file:bg-sky-800 disabled:opacity-60"
						/>
					</div>

					<div class="flex flex-wrap gap-3">
						<button
							type="submit"
							disabled={uploading || !selectedFile}
							class="rounded-lg bg-sky-700 px-4 py-2.5 font-medium text-white transition hover:bg-sky-800 disabled:cursor-not-allowed disabled:opacity-60"
						>
							{uploading ? 'Subiendo avatar…' : 'Guardar avatar'}
						</button>
						<a
							href="/"
							class="rounded-lg border border-slate-300 bg-white px-4 py-2.5 font-medium text-slate-800 transition hover:bg-slate-50"
						>
							Volver al inicio
						</a>
					</div>
				</form>

				<dl class="mt-6 grid gap-4 rounded-lg border border-slate-200 bg-slate-50 p-4 sm:grid-cols-2">
					<div>
						<dt class="text-xs font-semibold tracking-wide text-slate-500 uppercase">
							Identificador (sub)
						</dt>
						<dd class="mt-1 font-mono text-sm break-all text-slate-900">{session.sub}</dd>
					</div>
					{#if session.estado}
						<div>
							<dt class="text-xs font-semibold tracking-wide text-slate-500 uppercase">Estado</dt>
							<dd class="mt-1 text-sm text-slate-900">{session.estado}</dd>
						</div>
					{/if}
					{#if session.roles}
						<div class="sm:col-span-2">
							<dt class="text-xs font-semibold tracking-wide text-slate-500 uppercase">Roles</dt>
							<dd class="mt-1 flex flex-wrap gap-1.5">
								{#each session.roles as role (role.id)}
									<span
										class="rounded-full px-2 py-0.5 text-xs font-medium ring-1 {role.activo
											? 'bg-sky-50 text-sky-800 ring-sky-200'
											: 'bg-slate-100 text-slate-500 ring-slate-200'}"
									>
										{role.nombre}{role.activo ? '' : ' (inactivo)'}
									</span>
								{:else}
									<span class="text-sm text-slate-500">Sin roles asignados</span>
								{/each}
							</dd>
						</div>
					{/if}
				</dl>
			</section>
		{/if}
	</main>
</div>
