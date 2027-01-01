<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { clearSessionHint, completeSignIn } from '../../../lib/auth/oidc';
	import { sessionStore } from '../../../lib/auth/session.svelte';
	import { consumeReturnTo } from '../../../lib/auth/return-to';

	// Ruta técnica de redirect_uri: solo se alcanza cuando el usuario completa
	// el acceso en la página hospedada del IdP (MFA, passkey, consentimiento).
	// En el login propio y en la restauración el código se canjea dentro de la
	// SPA y esta página no se muestra. No dibuja contenido visible para no
	// actuar como pantalla intermedia.

	onMount(() => {
		void complete();
	});

	async function complete() {
		try {
			await completeSignIn();
			sessionStore.clear();
			await goto(consumeReturnTo() ?? '/', { replace: true });
		} catch {
			clearSessionHint();
			await goto('/login?error=1', { replace: true });
		}
	}
</script>

<svelte:head>
	<title>SCISIE</title>
</svelte:head>

<main class="min-h-screen bg-surface-muted" aria-hidden="true"></main>
