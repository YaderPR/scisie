<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { CurrentUserResponse } from '../../api/client';
	import ToastViewport from '../ui/ToastViewport.svelte';
	import AppSidebar from './AppSidebar.svelte';
	import TopBar from './TopBar.svelte';

	/**
	 * Marco único de la aplicación: barra lateral, barra superior, zona de
	 * usuario y área de contenido. Toda página interna se renderiza dentro.
	 */
	let {
		session,
		title,
		children
	}: {
		session: CurrentUserResponse;
		title?: string;
		children?: Snippet;
	} = $props();

	let sidebarOpen = $state(false);

	function closeSidebar() {
		sidebarOpen = false;
	}

	function openSidebar() {
		sidebarOpen = true;
	}

	function onKeydown(event: KeyboardEvent) {
		if (event.key === 'Escape' && sidebarOpen) closeSidebar();
	}
</script>

<svelte:window onkeydown={onKeydown} />

<div class="min-h-screen bg-background">
	<AppSidebar open={sidebarOpen} onclose={closeSidebar} />

	{#if sidebarOpen}
		<button
			type="button"
			aria-label="Cerrar navegación"
			class="fixed inset-0 z-overlay bg-foreground/40 lg:hidden"
			onclick={closeSidebar}
		></button>
	{/if}

	<div class="lg:pl-64">
		<TopBar {title} {session} menuOpen={sidebarOpen} onopenmenu={openSidebar} />
		<main class="mx-auto w-full max-w-7xl px-4 py-6 sm:px-6 lg:px-8">
			{@render children?.()}
		</main>
	</div>

	<ToastViewport />
</div>
