<script lang="ts">
	import type { CurrentUserResponse } from '../../api/client';
	import Icon from '../icons/Icon.svelte';
	import NotificationBell from './NotificationBell.svelte';
	import UserMenu from './UserMenu.svelte';

	/**
	 * Barra superior: navegación móvil, título de la sección, espacio reservado
	 * para el futuro buscador global y zona de usuario.
	 *
	 * El buscador global todavía no existe (decisión de la rebanada del shell);
	 * se deja reservado el hueco para no cambiar la estructura después.
	 */
	let {
		title,
		session,
		menuOpen = false,
		onopenmenu
	}: {
		title?: string;
		session: CurrentUserResponse;
		menuOpen?: boolean;
		onopenmenu?: () => void;
	} = $props();
</script>

<header
	class="sticky top-0 z-topbar flex h-16 items-center gap-3 border-b border-border bg-surface/95 px-4 backdrop-blur sm:px-6"
>
	{#if onopenmenu}
		<button
			type="button"
			class="rounded-lg p-2 text-muted-foreground transition hover:bg-surface-muted hover:text-foreground lg:hidden"
			aria-label="Abrir navegación"
			aria-controls="app-sidebar"
			aria-expanded={menuOpen}
			onclick={onopenmenu}
		>
			<Icon name="menu" size="md" />
		</button>
	{/if}

	{#if title}
		<h1 class="truncate text-sm font-semibold text-foreground sm:text-base">{title}</h1>
	{/if}

	<div class="ml-auto flex items-center gap-2">
		<NotificationBell />
		<UserMenu {session} />
	</div>
</header>
