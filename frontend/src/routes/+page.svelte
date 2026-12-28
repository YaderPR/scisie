<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import Avatar from '../lib/components/Avatar.svelte';
	import { ApiError, fetchCurrentUser, type CurrentUserResponse } from '../lib/api/client';
	import {
		clearLocalSession,
		getCurrentUser,
		hasSessionHint,
		restoreSession,
		signOut
	} from '../lib/auth/oidc';

	type Status = 'loading' | 'ready' | 'error' | 'forbidden';

	let status = $state<Status>('loading');
	let session = $state<CurrentUserResponse | null>(null);
	let errorMessage = $state('');
	let loggingOut = $state(false);

	const canManageUsers = $derived(Boolean(session?.permisos?.includes('usuarios.gestionar')));
	const canManageRoles = $derived(Boolean(session?.permisos?.includes('roles.gestionar')));
	const canManageCatalogs = $derived(Boolean(session?.permisos?.includes('catalogos.gestionar')));
	const canViewEquipos = $derived(Boolean(session?.permisos?.includes('equipos.ver')));

	onMount(() => {
		void loadSession();
	});

	async function loadSession() {
		status = 'loading';
		errorMessage = '';

		const user = await getCurrentUser();
		if (!user) {
			await restoreOrLogin();
			return;
		}

		try {
			session = await fetchCurrentUser();
			status = 'ready';
		} catch (error) {
			if (error instanceof ApiError && error.status === 401) {
				await clearLocalSession();
				await goto('/login?error=1', { replace: true });
				return;
			}
			if (error instanceof ApiError && error.status === 403) {
				errorMessage =
					error.message === 'usuario inactivo'
						? 'Tu usuario está inactivo; no puedes acceder al sistema.'
						: error.message;
				status = 'forbidden';
				return;
			}
			errorMessage =
				error instanceof Error ? error.message : 'No se pudo cargar la sesión. Inténtalo de nuevo.';
			status = 'error';
		}
	}

	async function restoreOrLogin() {
		if (hasSessionHint()) {
			try {
				await restoreSession();
				return;
			} catch {
				await clearLocalSession();
			}
		}
		await goto('/login', { replace: true });
	}

	async function handleRetry() {
		await loadSession();
	}

	async function handleLogout() {
		loggingOut = true;
		try {
			await signOut();
		} catch {
			await clearLocalSession();
			await goto('/login', { replace: true });
		}
	}
</script>

<svelte:head>
	<title>SCISIE — Sesión</title>
</svelte:head>

<main class="flex min-h-screen items-center justify-center bg-slate-100 p-6">
	<section class="w-full max-w-3xl rounded-xl bg-white p-8 shadow-sm">
		<p class="text-sm font-semibold tracking-wide text-sky-700 uppercase">SCISIE</p>

		{#if status === 'loading'}
			<h1 class="mt-2 text-2xl font-bold text-slate-900">Verificando sesión…</h1>
			<p class="mt-3 text-slate-600">Consultando la sesión en authz-service.</p>
		{:else if status === 'forbidden'}
			<h1 class="mt-2 text-2xl font-bold text-slate-900">Acceso bloqueado</h1>
			<p role="alert" class="mt-3 rounded-lg border border-red-200 bg-red-50 px-3 py-2 text-red-700">
				{errorMessage}
			</p>
			<p class="mt-3 text-slate-600">
				Un usuario desactivado no puede usar el sistema aunque su token de acceso siga técnicamente
				vigente; authz-service verifica el estado local en cada petición.
			</p>
			<button
				type="button"
				onclick={handleLogout}
				disabled={loggingOut}
				class="mt-6 rounded-lg border border-slate-300 bg-white px-4 py-2.5 font-medium text-slate-800 transition hover:bg-slate-50 disabled:cursor-not-allowed disabled:opacity-60"
			>
				{loggingOut ? 'Cerrando sesión…' : 'Cerrar sesión'}
			</button>
		{:else if status === 'error'}
			<h1 class="mt-2 text-2xl font-bold text-slate-900">No se pudo cargar la sesión</h1>
			<p role="alert" class="mt-3 rounded-lg border border-red-200 bg-red-50 px-3 py-2 text-red-700">
				{errorMessage}
			</p>
			<button
				type="button"
				onclick={handleRetry}
				class="mt-6 rounded-lg bg-sky-700 px-4 py-2.5 font-medium text-white transition hover:bg-sky-800"
			>
				Reintentar
			</button>
		{:else if session}
			<div class="flex items-center gap-4">
				<Avatar avatar={session.avatar} own name={session.nombre ?? ''} size="lg" />
				<div>
					<h1 class="mt-2 text-2xl font-bold text-slate-900">Sesión iniciada</h1>
					<p class="mt-1 text-sm text-slate-600">
						{session.nombre || 'Usuario'}{session.email ? ` · ${session.email}` : ''}
					</p>
				</div>
			</div>
			<p class="mt-3 text-slate-600">
				Tu identidad fue autenticada por Rauthy y el token fue validado por authz-service contra el
				JWKS del proveedor. Los roles y permisos mostrados provienen del espejo local.
			</p>

			<dl class="mt-6 grid gap-4 rounded-lg border border-slate-200 bg-slate-50 p-4 sm:grid-cols-2">
				<div>
					<dt class="text-xs font-semibold tracking-wide text-slate-500 uppercase">
						Identificador (sub)
					</dt>
					<dd class="mt-1 font-mono text-sm break-all text-slate-900">{session.sub}</dd>
				</div>
				{#if session.nombre}
					<div>
						<dt class="text-xs font-semibold tracking-wide text-slate-500 uppercase">Nombre</dt>
						<dd class="mt-1 text-sm text-slate-900">{session.nombre}</dd>
					</div>
				{/if}
				{#if session.email}
					<div>
						<dt class="text-xs font-semibold tracking-wide text-slate-500 uppercase">Correo</dt>
						<dd class="mt-1 text-sm break-all text-slate-900">{session.email}</dd>
					</div>
				{/if}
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
				{#if session.permisos}
					<div class="sm:col-span-2">
						<dt class="text-xs font-semibold tracking-wide text-slate-500 uppercase">
							Permisos efectivos ({session.permisos.length})
						</dt>
						<dd class="mt-1">
							<details>
								<summary class="cursor-pointer text-sm font-medium text-sky-700">
									Ver claves de permiso
								</summary>
								<div class="mt-2 flex flex-wrap gap-1.5">
									{#each session.permisos as permission (permission)}
										<span
											class="rounded bg-white px-2 py-0.5 font-mono text-xs text-slate-700 ring-1 ring-slate-200"
										>
											{permission}
										</span>
									{:else}
										<span class="text-sm text-slate-500">Sin permisos</span>
									{/each}
								</div>
							</details>
						</dd>
					</div>
				{/if}
			</dl>

			{#if canViewEquipos}
				<div class="mt-6 rounded-lg border border-slate-200 p-4">
					<h2 class="text-sm font-semibold tracking-wide text-slate-500 uppercase">Inventario</h2>
					<p class="mt-2 text-sm text-slate-600">
						Consulta el listado de equipos, su detalle y el historial de movimientos.
					</p>
					<div class="mt-3 flex flex-wrap gap-3">
						<a
							href="/equipos"
							class="rounded-lg bg-sky-700 px-4 py-2.5 font-medium text-white transition hover:bg-sky-800"
						>
							Ir a equipos
						</a>
					</div>
				</div>
			{/if}

			{#if canManageUsers || canManageRoles || canManageCatalogs}
				<div class="mt-6 rounded-lg border border-slate-200 p-4">
					<h2 class="text-sm font-semibold tracking-wide text-slate-500 uppercase">
						Administración
					</h2>
					<div class="mt-3 flex flex-wrap gap-3">
						{#if canManageUsers}
							<a
								href="/admin/usuarios"
								class="rounded-lg bg-sky-700 px-4 py-2.5 font-medium text-white transition hover:bg-sky-800"
							>
								Gestionar usuarios
							</a>
						{/if}
						{#if canManageRoles}
							<a
								href="/admin/roles"
								class="rounded-lg border border-slate-300 bg-white px-4 py-2.5 font-medium text-slate-800 transition hover:bg-slate-50"
							>
								Gestionar roles y permisos
							</a>
						{/if}
						{#if canManageCatalogs}
							<a
								href="/catalogos"
								class="rounded-lg border border-slate-300 bg-white px-4 py-2.5 font-medium text-slate-800 transition hover:bg-slate-50"
							>
								Gestionar catálogos
							</a>
						{/if}
					</div>
				</div>
			{/if}

			<p class="mt-4 text-sm text-slate-500">
				El token de acceso permanece solo en memoria; al recargar se intenta restaurar la sesión
				contra Rauthy.
			</p>

			<div class="mt-6 flex flex-wrap gap-3">
				<a
					href="/perfil"
					class="rounded-lg bg-sky-700 px-4 py-2.5 font-medium text-white transition hover:bg-sky-800"
				>
					Mi perfil
				</a>
				<button
					type="button"
					onclick={handleLogout}
					disabled={loggingOut}
					class="rounded-lg border border-slate-300 bg-white px-4 py-2.5 font-medium text-slate-800 transition hover:bg-slate-50 disabled:cursor-not-allowed disabled:opacity-60"
				>
					{loggingOut ? 'Cerrando sesión…' : 'Cerrar sesión'}
				</button>
			</div>
		{/if}
	</section>
</main>
