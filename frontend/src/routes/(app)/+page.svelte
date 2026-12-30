<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { ApiError, listEquipos } from '#lib/api/client';
	import { clearLocalSession } from '#lib/auth/oidc';
	import { rememberCurrentLocation } from '#lib/auth/return-to';
	import { hasPermission, sessionStore } from '#lib/auth/session.svelte';
	import PageHeader from '#lib/components/domain/PageHeader.svelte';
	import Alert from '#lib/components/ui/Alert.svelte';
	import Button from '#lib/components/ui/Button.svelte';
	import Card from '#lib/components/ui/Card.svelte';
	import Icon from '#lib/components/icons/Icon.svelte';
	import Skeleton from '#lib/components/ui/Skeleton.svelte';
	import { NAV_ITEMS } from '#lib/components/layout/navigation';

	let totalEquipos = $state<number | null>(null);
	let inventarioError = $state('');
	let cargandoInventario = $state(false);

	const session = $derived(sessionStore.session);
	const shortcuts = $derived(NAV_ITEMS.filter((item) => hasPermission(item.permission)));
	const puedeVerEquipos = $derived(hasPermission('equipos.ver'));

	onMount(() => {
		void loadInventory();
	});

	async function loadInventory() {
		if (!puedeVerEquipos) return;
		cargandoInventario = true;
		inventarioError = '';
		try {
			// Una sola petición con página de tamaño 1: el backend devuelve el total.
			const page = await listEquipos({ por_pagina: 1, pagina: 1 });
			totalEquipos = page.total;
		} catch (error) {
			if (error instanceof ApiError && error.status === 401) {
				rememberCurrentLocation();
				await clearLocalSession();
				sessionStore.clear();
				await goto('/login?error=1', { replace: true });
				return;
			}
			inventarioError =
				error instanceof Error ? error.message : 'No se pudo cargar el resumen del inventario.';
		} finally {
			cargandoInventario = false;
		}
	}
</script>

<svelte:head>
	<title>Panel — SCISIE</title>
</svelte:head>

<PageHeader
	title="Panel"
	description="Resumen del inventario y accesos a los módulos disponibles para tu usuario. Los indicadores por estado y la actividad reciente llegan con la rebanada de dashboard (RF-26 a RF-30)."
/>

<div class="mt-6 grid gap-4 lg:grid-cols-3">
	<Card title="Inventario" class="lg:col-span-2">
		{#if !puedeVerEquipos}
			<p class="text-sm text-muted-foreground">
				Tu usuario no tiene el permiso `equipos.ver`, por lo que no se muestra el resumen del
				inventario.
			</p>
		{:else if inventarioError}
			<Alert variant="danger">{inventarioError}</Alert>
		{:else if cargandoInventario || totalEquipos === null}
			<Skeleton variant="text" count={2} />
		{:else}
			<p class="text-4xl font-bold text-foreground">{totalEquipos}</p>
			<p class="mt-1 text-sm text-muted-foreground">
				{totalEquipos === 1 ? 'equipo registrado' : 'equipos registrados'} en el inventario.
			</p>
			<Button href="/equipos" class="mt-4">Ir a equipos</Button>
		{/if}
	</Card>

	<Card title="Mi sesión">
		<dl class="space-y-3 text-sm">
			<div>
				<dt class="text-xs font-semibold tracking-wide text-muted-foreground uppercase">Nombre</dt>
				<dd class="mt-0.5 text-foreground">{session?.nombre || 'Usuario'}</dd>
			</div>
			<div>
				<dt class="text-xs font-semibold tracking-wide text-muted-foreground uppercase">Correo</dt>
				<dd class="mt-0.5 break-all text-foreground">{session?.email || '—'}</dd>
			</div>
			<div>
				<dt class="text-xs font-semibold tracking-wide text-muted-foreground uppercase">Roles</dt>
				<dd class="mt-1 flex flex-wrap gap-1.5">
					{#each session?.roles ?? [] as role (role.id)}
						<span
							class="rounded-full border border-border bg-surface-muted px-2 py-0.5 text-xs font-medium text-muted-foreground"
						>
							{role.nombre}{role.activo ? '' : ' (inactivo)'}
						</span>
					{:else}
						<span class="text-muted-foreground">Sin roles asignados</span>
					{/each}
				</dd>
			</div>
			<div>
				<dt class="text-xs font-semibold tracking-wide text-muted-foreground uppercase">
					Permisos efectivos
				</dt>
				<dd class="mt-0.5 text-foreground">{session?.permisos?.length ?? 0}</dd>
			</div>
		</dl>
	</Card>
</div>

<h2 class="mt-8 text-lg font-semibold text-foreground">Módulos disponibles</h2>
<div class="mt-3 grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
	{#each shortcuts as item (item.href)}
		<a
			href={item.href}
			class="group flex items-start gap-3 rounded-xl border border-border bg-surface p-4 shadow-card transition hover:border-primary-border hover:bg-surface-muted"
		>
			<span
				class="rounded-lg bg-primary-muted p-2 text-primary transition group-hover:bg-primary group-hover:text-emphasis-foreground"
			>
				<Icon name={item.icon} size="md" />
			</span>
			<span>
				<span class="block text-sm font-semibold text-foreground">{item.label}</span>
				<span class="mt-0.5 block text-xs text-muted-foreground">{item.description}</span>
			</span>
		</a>
	{:else}
		<Alert variant="info">
			Tu usuario no tiene módulos disponibles; revisa los roles asignados con un administrador.
		</Alert>
	{/each}
</div>
