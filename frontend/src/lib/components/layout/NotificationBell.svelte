<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { countersStore } from '../../communications/counters.svelte';
	import Icon from '../icons/Icon.svelte';

	const POLL_INTERVAL_MS = 30_000;

	const pathname = $derived(page.url.pathname);

	onMount(() => {
		void countersStore.refresh();
		const timer = setInterval(() => {
			void countersStore.refresh();
		}, POLL_INTERVAL_MS);
		return () => clearInterval(timer);
	});

	// Al navegar se actualizan los contadores (por ejemplo, al abrir un hilo se
	// marcan sus mensajes como leídos en el backend).
	$effect(() => {
		void pathname;
		void countersStore.refresh();
	});

	const notifCount = $derived(countersStore.notificacionesNoLeidas);
	const msgCount = $derived(countersStore.mensajesNoLeidos);
</script>

<div class="flex items-center gap-1">
	<a
		href="/notificaciones"
		class="relative rounded-lg p-2 text-muted-foreground transition hover:bg-surface-muted hover:text-foreground"
		aria-label={notifCount > 0
			? `Notificaciones: ${notifCount} sin leer`
			: 'Notificaciones'}
		title="Notificaciones"
		data-testid="bell-notificaciones"
	>
		<Icon name="bell" size="md" />
		{#if notifCount > 0}
			<span
				class="absolute -right-0.5 -top-0.5 flex h-5 min-w-5 items-center justify-center rounded-full bg-danger px-1 text-[10px] font-bold text-emphasis-foreground"
				data-testid="contador-notificaciones"
			>
				{notifCount > 99 ? '99+' : notifCount}
			</span>
		{/if}
	</a>
	<a
		href="/mensajes"
		class="relative rounded-lg p-2 text-muted-foreground transition hover:bg-surface-muted hover:text-foreground"
		aria-label={msgCount > 0 ? `Mensajes: ${msgCount} sin leer` : 'Mensajes'}
		title="Mensajes"
		data-testid="bell-mensajes"
	>
		<Icon name="mail" size="md" />
		{#if msgCount > 0}
			<span
				class="absolute -right-0.5 -top-0.5 flex h-5 min-w-5 items-center justify-center rounded-full bg-primary px-1 text-[10px] font-bold text-emphasis-foreground"
				data-testid="contador-mensajes"
			>
				{msgCount > 99 ? '99+' : msgCount}
			</span>
		{/if}
	</a>
</div>
