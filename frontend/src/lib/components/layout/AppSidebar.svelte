<script lang="ts">
	import { page } from '$app/state';
	import { sessionStore } from '../../auth/session.svelte';
	import { cn } from '../../design/cn';
	import Icon from '../icons/Icon.svelte';
	import NavItem from './NavItem.svelte';
	import { NAV_ITEMS, canAccessNavItem, isNavItemActive } from './navigation';

	let {
		open = false,
		onclose
	}: {
		open?: boolean;
		onclose?: () => void;
	} = $props();

	const pathname = $derived(page.url.pathname);
	const session = $derived(sessionStore.session);
	const visibleItems = $derived(
		NAV_ITEMS.filter((item) => canAccessNavItem(item, session?.permisos))
	);

	/**
	 * El desplazamiento fuera de pantalla solo tiene sentido en pantallas
	 * estrechas. Se resuelve con `matchMedia` en lugar de encadenar variantes de
	 * Tailwind (`lg:translate-x-0`), así el estado del drawer y el de escritorio
	 * no compiten por la misma propiedad.
	 */
	let isDesktop = $state(false);

	$effect(() => {
		const query = window.matchMedia('(min-width: 1024px)');
		const update = () => {
			isDesktop = query.matches;
		};
		update();
		query.addEventListener('change', update);
		return () => query.removeEventListener('change', update);
	});

	/** Al navegar (o al cerrar a mano) se oculta el drawer en pantallas estrechas. */
	function closeDrawer() {
		onclose?.();
	}
</script>

<!--
	Barra lateral. En pantallas grandes es fija; en pantallas estrechas se muestra
	como un drawer controlado por `open` (lo gestiona AppShell).
-->
<aside
	id="app-sidebar"
	class={cn(
		'fixed inset-y-0 left-0 z-sidebar flex w-64 flex-col border-r border-border bg-surface transition-transform',
		open || isDesktop ? 'translate-x-0' : '-translate-x-full'
	)}
	aria-label="Navegación principal"
>
	<div class="flex items-center justify-between gap-2 border-b border-border px-4 py-4">
		<a href="/" class="flex items-center gap-2" onclick={closeDrawer}>
			<span class="flex h-8 w-8 items-center justify-center rounded-lg bg-primary text-emphasis-foreground">
				<Icon name="database" size="sm" />
			</span>
			<span>
				<span class="block text-sm font-semibold text-foreground">SCISIE</span>
				<span class="block text-xs text-muted-foreground">Inventario de equipos</span>
			</span>
		</a>
		<button
			type="button"
			class="rounded-lg p-1.5 text-muted-foreground transition hover:bg-surface-muted hover:text-foreground lg:hidden"
			aria-label="Cerrar navegación"
			onclick={closeDrawer}
		>
			<Icon name="x" size="sm" />
		</button>
	</div>

	<nav class="flex-1 space-y-1 overflow-y-auto p-3">
		{#each visibleItems as item (item.href)}
			<NavItem
				href={item.href}
				label={item.label}
				icon={item.icon}
				active={isNavItemActive(item, pathname)}
				onnavigate={closeDrawer}
			/>
		{:else}
			<p class="px-3 py-2 text-sm text-muted-foreground">
				Tu usuario no tiene módulos disponibles.
			</p>
		{/each}
	</nav>

	<div class="border-t border-border px-4 py-3 text-xs text-muted-foreground">
		<p class="truncate" title={session?.email}>{session?.nombre || 'Usuario'}</p>
		<p class="truncate">{session?.email}</p>
	</div>
</aside>
