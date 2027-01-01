<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { ApiError } from '../../lib/api/client';
	import { clearLocalSession } from '../../lib/auth/oidc';
	import { rememberCurrentLocation } from '../../lib/auth/return-to';
	import { loadSessionOrRedirect } from '../../lib/auth/session';
	import { sessionStore } from '../../lib/auth/session.svelte';
	import AppShell from '../../lib/components/layout/AppShell.svelte';
	import { resolveSectionTitle } from '../../lib/components/layout/navigation';
	import Alert from '../../lib/components/ui/Alert.svelte';
	import Button from '../../lib/components/ui/Button.svelte';
	import Skeleton from '../../lib/components/ui/Skeleton.svelte';

	let { children } = $props();

	const pathname = $derived(page.url.pathname);
	const title = $derived(resolveSectionTitle(pathname));

	let lastLoadedPath = $state('');

	/**
	 * La sesión se carga en un único lugar para toda la aplicación: el shell la
	 * necesita para la navegación y la zona de usuario, y las páginas la leen de
	 * `sessionStore` en lugar de volver a consultar `/auth/me`.
	 *
	 * Se refresca al cambiar de ruta (sin vaciar la sesión actual, para que la
	 * interfaz no parpadee) de modo que una desactivación o un cambio de rol se
	 * reflejen al navegar, coherente con la autorización sin caché del backend.
	 */
	$effect(() => {
		const currentPath = pathname;
		if (currentPath === lastLoadedPath) return;
		lastLoadedPath = currentPath;
		void loadSession();
	});

	async function loadSession() {
		try {
			const current = await loadSessionOrRedirect();
			if (!current) return;
			sessionStore.setReady(current);
		} catch (error) {
			if (error instanceof ApiError && error.status === 401) {
				rememberCurrentLocation();
				await clearLocalSession();
				await goto('/login?error=1', { replace: true });
				return;
			}
			if (error instanceof ApiError && error.status === 403) {
				sessionStore.setForbidden(
					error.message === 'usuario inactivo'
						? 'Tu usuario está inactivo; no puedes acceder al sistema.'
						: error.message
				);
				return;
			}
			sessionStore.setError(
				error instanceof Error ? error.message : 'No se pudo cargar la sesión. Inténtalo de nuevo.'
			);
		}
	}
</script>

{#if sessionStore.status === 'ready' && sessionStore.session}
	<AppShell session={sessionStore.session} {title}>
		{@render children()}
	</AppShell>
{:else if sessionStore.status === 'loading'}
	<div class="flex min-h-screen items-center justify-center bg-background p-6">
		<div class="w-full max-w-md rounded-xl border border-border bg-surface p-6 shadow-card">
			<p class="text-xs font-semibold tracking-wide text-primary uppercase">SCISIE</p>
			<h1 class="mt-2 text-xl font-bold text-foreground">Verificando sesión…</h1>
			<p class="mt-2 text-sm text-muted-foreground">
				Consultando la identidad y los permisos en authz-service.
			</p>
			<Skeleton class="mt-4" count={3} />
		</div>
	</div>
{:else if sessionStore.status === 'forbidden'}
	<div class="flex min-h-screen items-center justify-center bg-background p-6">
		<div class="w-full max-w-md rounded-xl border border-border bg-surface p-6 shadow-card">
			<p class="text-xs font-semibold tracking-wide text-primary uppercase">SCISIE</p>
			<h1 class="mt-2 text-xl font-bold text-foreground">Acceso bloqueado</h1>
			<Alert variant="danger" class="mt-3">{sessionStore.message}</Alert>
			<p class="mt-3 text-sm text-muted-foreground">
				Un usuario desactivado no puede usar el sistema aunque su token de acceso siga técnicamente
				vigente.
			</p>
			<Button variant="outline" class="mt-5" onclick={() => goto('/login', { replace: true })}>
				Ir al inicio de sesión
			</Button>
		</div>
	</div>
{:else}
	<div class="flex min-h-screen items-center justify-center bg-background p-6">
		<div class="w-full max-w-md rounded-xl border border-border bg-surface p-6 shadow-card">
			<p class="text-xs font-semibold tracking-wide text-primary uppercase">SCISIE</p>
			<h1 class="mt-2 text-xl font-bold text-foreground">No se pudo cargar la sesión</h1>
			<Alert variant="danger" class="mt-3">{sessionStore.message}</Alert>
			<Button class="mt-5" onclick={() => loadSession()}>Reintentar</Button>
		</div>
	</div>
{/if}
