<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { ApiError, fetchCurrentUser, type CurrentUserResponse } from '../lib/api/client';
	import {
		clearLocalSession,
		getCurrentUser,
		hasSessionHint,
		restoreSession,
		signOut
	} from '../lib/auth/oidc';

	type Status = 'loading' | 'ready' | 'error';

	let status = $state<Status>('loading');
	let session = $state<CurrentUserResponse | null>(null);
	let errorMessage = $state('');
	let loggingOut = $state(false);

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
	<section class="w-full max-w-2xl rounded-xl bg-white p-8 shadow-sm">
		<p class="text-sm font-semibold tracking-wide text-sky-700 uppercase">SCISIE</p>

		{#if status === 'loading'}
			<h1 class="mt-2 text-2xl font-bold text-slate-900">Verificando sesión…</h1>
			<p class="mt-3 text-slate-600">Consultando la sesión en authz-service.</p>
		{:else if status === 'error'}
			<h1 class="mt-2 text-2xl font-bold text-slate-900">No se pudo cargar la sesión</h1>
			<p role="alert" class="mt-3 text-red-700">{errorMessage}</p>
			<button
				type="button"
				onclick={handleRetry}
				class="mt-6 rounded-lg bg-sky-700 px-4 py-2.5 font-medium text-white transition hover:bg-sky-800"
			>
				Reintentar
			</button>
		{:else if session}
			<h1 class="mt-2 text-2xl font-bold text-slate-900">Sesión iniciada</h1>
			<p class="mt-3 text-slate-600">
				Tu identidad fue autenticada por Rauthy y el token fue validado por authz-service contra el
				JWKS del proveedor.
			</p>

			<dl class="mt-6 grid gap-4 rounded-lg border border-slate-200 bg-slate-50 p-4 sm:grid-cols-2">
				<div>
					<dt class="text-xs font-semibold tracking-wide text-slate-500 uppercase">
						Identificador (sub)
					</dt>
					<dd class="mt-1 font-mono text-sm break-all text-slate-900">{session.sub}</dd>
				</div>
				{#if session.email}
					<div>
						<dt class="text-xs font-semibold tracking-wide text-slate-500 uppercase">Correo</dt>
						<dd class="mt-1 text-sm break-all text-slate-900">{session.email}</dd>
					</div>
				{/if}
			</dl>

			<p class="mt-4 text-sm text-slate-500">
				El token de acceso permanece solo en memoria; al recargar se intenta restaurar la sesión
				contra Rauthy.
			</p>

			<button
				type="button"
				onclick={handleLogout}
				disabled={loggingOut}
				class="mt-6 rounded-lg border border-slate-300 bg-white px-4 py-2.5 font-medium text-slate-800 transition hover:bg-slate-50 disabled:cursor-not-allowed disabled:opacity-60"
			>
				{loggingOut ? 'Cerrando sesión…' : 'Cerrar sesión'}
			</button>
		{/if}
	</section>
</main>
