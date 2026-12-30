<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { clearSessionHint, completeSignIn } from '../../../lib/auth/oidc';
	import { consumeReturnTo } from '../../../lib/auth/return-to';

	onMount(() => {
		void complete();
	});

	async function complete() {
		try {
			await completeSignIn();
			await goto(consumeReturnTo() ?? '/', { replace: true });
		} catch {
			clearSessionHint();
			await goto('/login?error=1', { replace: true });
		}
	}
</script>

<svelte:head>
	<title>Completando inicio de sesión — SCISIE</title>
</svelte:head>

<main class="flex min-h-screen items-center justify-center bg-surface-muted p-6">
	<section class="w-full max-w-md rounded-xl bg-surface p-8 text-center shadow-sm">
		<p class="text-sm font-semibold tracking-wide text-primary uppercase">SCISIE</p>
		<h1 class="mt-2 text-xl font-semibold text-foreground">Completando inicio de sesión…</h1>
		<p class="mt-3 text-sm text-muted-foreground">Validando la respuesta de Rauthy y obteniendo la sesión.</p>
	</section>
</main>
