<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { clearSessionHint, completeSignIn } from '../../../lib/auth/oidc';

	onMount(() => {
		void complete();
	});

	async function complete() {
		try {
			await completeSignIn();
			await goto('/', { replace: true });
		} catch {
			clearSessionHint();
			await goto('/login?error=1', { replace: true });
		}
	}
</script>

<svelte:head>
	<title>Completando inicio de sesión — SCISIE</title>
</svelte:head>

<main class="flex min-h-screen items-center justify-center bg-slate-100 p-6">
	<section class="w-full max-w-md rounded-xl bg-white p-8 text-center shadow-sm">
		<p class="text-sm font-semibold tracking-wide text-sky-700 uppercase">SCISIE</p>
		<h1 class="mt-2 text-xl font-semibold text-slate-900">Completando inicio de sesión…</h1>
		<p class="mt-3 text-sm text-slate-600">Validando la respuesta de Rauthy y obteniendo la sesión.</p>
	</section>
</main>
