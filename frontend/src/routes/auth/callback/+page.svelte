<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { clearSessionHint, completeSignIn } from '../../../lib/auth/oidc';
	import Brand from '../../../lib/components/layout/Brand.svelte';
	import Card from '../../../lib/components/ui/Card.svelte';
	import Spinner from '../../../lib/components/ui/Spinner.svelte';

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

<main class="flex min-h-screen items-center justify-center bg-surface-muted p-6">
	<div class="w-full max-w-md">
		<div class="flex justify-center">
			<Brand size="lg" />
		</div>
		<Card padding="lg" class="mt-6 text-center">
			<div class="flex justify-center">
				<Spinner size="lg" label="Completando inicio de sesión" />
			</div>
			<h1 class="mt-3 text-xl font-semibold text-foreground">Completando inicio de sesión…</h1>
			<p class="mt-2 text-sm text-muted-foreground">
				Validando la respuesta de Rauthy y obteniendo la sesión.
			</p>
		</Card>
	</div>
</main>
