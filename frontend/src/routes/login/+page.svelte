<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { getCurrentUser, signIn } from '../../lib/auth/oidc';
	import { consumeReturnTo } from '../../lib/auth/return-to';

	let signingIn = $state(false);
	let errorMessage = $state('');

	const hasCallbackError = $derived(page.url.searchParams.has('error'));
	const visibleError = $derived(
		errorMessage ||
			(hasCallbackError ? 'No se pudo completar el inicio de sesión. Inténtalo de nuevo.' : '')
	);

	onMount(() => {
		void (async () => {
			const user = await getCurrentUser();
			if (user) {
				await goto(consumeReturnTo() ?? '/', { replace: true });
			}
		})();
	});

	async function handleSignIn() {
		signingIn = true;
		errorMessage = '';
		try {
			await signIn();
		} catch {
			signingIn = false;
			errorMessage = 'No se pudo iniciar sesión. Inténtalo de nuevo.';
		}
	}
</script>

<svelte:head>
	<title>Iniciar sesión — SCISIE</title>
</svelte:head>

<main class="flex min-h-screen items-center justify-center bg-surface-muted p-6">
	<section class="w-full max-w-md rounded-xl bg-surface p-8 shadow-sm">
		<p class="text-sm font-semibold tracking-wide text-primary uppercase">SCISIE</p>
		<h1 class="mt-2 text-2xl font-bold text-foreground">Iniciar sesión</h1>
		<p class="mt-3 text-muted-foreground">
			La autenticación se gestiona mediante Rauthy con OpenID Connect (Authorization Code +
			PKCE). No se almacenan tokens en el navegador.
		</p>

		{#if visibleError}
			<p
				role="alert"
				class="mt-4 rounded-lg border border-danger-border bg-danger-muted px-3 py-2 text-sm text-danger-foreground"
			>
				{visibleError}
			</p>
		{/if}

		<button
			type="button"
			onclick={handleSignIn}
			disabled={signingIn}
			class="mt-6 w-full rounded-lg bg-primary px-4 py-2.5 font-medium text-emphasis-foreground transition hover:bg-primary/90 disabled:cursor-not-allowed disabled:opacity-60"
		>
			{signingIn ? 'Redirigiendo…' : 'Iniciar sesión con Rauthy'}
		</button>
	</section>
</main>
