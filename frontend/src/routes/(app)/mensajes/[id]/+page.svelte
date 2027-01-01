<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import {
		ApiError,
		getHilo,
		responderHilo,
		type HiloDetalle
	} from '#lib/api/client';
	import { sessionStore } from '#lib/auth/session.svelte';
	import { countersStore } from '#lib/communications/counters.svelte';
	import FormField from '#lib/components/domain/FormField.svelte';
	import PageHeader from '#lib/components/domain/PageHeader.svelte';
	import Icon from '#lib/components/icons/Icon.svelte';
	import Alert from '#lib/components/ui/Alert.svelte';
	import Badge from '#lib/components/ui/Badge.svelte';
	import Button from '#lib/components/ui/Button.svelte';
	import Card from '#lib/components/ui/Card.svelte';
	import Skeleton from '#lib/components/ui/Skeleton.svelte';
	import Textarea from '#lib/components/ui/Textarea.svelte';
	import { toast } from '#lib/design/toast.svelte';
	import { formatDateTime } from '#lib/utils/format';

	let hilo = $state<HiloDetalle | null>(null);
	let loading = $state(true);
	let pageError = $state('');
	let respuesta = $state('');
	let enviando = $state(false);
	let replyError = $state('');

	const id = $derived(page.params.id ?? '');
	const miSub = $derived(sessionStore.session?.sub ?? '');

	onMount(() => {
		void cargar();
	});

	async function cargar() {
		loading = true;
		pageError = '';
		try {
			hilo = await getHilo(id);
			await countersStore.refresh();
		} catch (error) {
			pageError = mensajeDe(error, 'No se pudo cargar la conversación.');
		} finally {
			loading = false;
		}
	}

	async function enviarRespuesta() {
		replyError = '';
		if (!respuesta.trim()) {
			replyError = 'Escribe una respuesta antes de enviar.';
			return;
		}
		enviando = true;
		try {
			await responderHilo(id, respuesta.trim());
			respuesta = '';
			toast.success('Respuesta enviada.');
			await cargar();
		} catch (error) {
			replyError = mensajeDe(error, 'No se pudo enviar la respuesta.');
		} finally {
			enviando = false;
		}
	}

	function mensajeDe(error: unknown, fallback: string): string {
		if (error instanceof ApiError) return error.message;
		return fallback;
	}
</script>

<svelte:head>
	<title>{hilo?.asunto ?? 'Conversación'} — SCISIE</title>
</svelte:head>

<div class="mb-4">
	<Button href="/mensajes" variant="ghost" size="sm">
		<Icon name="chevron-left" size="sm" />
		Volver a mensajes
	</Button>
</div>

{#if loading}
	<Card><Skeleton count={5} /></Card>
{:else if pageError || !hilo}
	<Alert variant="danger">{pageError || 'La conversación no existe.'}</Alert>
	<div class="mt-4">
		<Button href="/mensajes" variant="outline">Volver a mensajes</Button>
	</div>
{:else}
	<PageHeader
		title={hilo.asunto}
		eyebrow={hilo.mi_rol === 'creador' ? 'Conversación enviada' : 'Conversación recibida'}
		description={`Con ${hilo.otro_usuario.nombre || 'usuario'}${hilo.otro_usuario.email ? ` · ${hilo.otro_usuario.email}` : ''}`}
	/>

	<div class="mt-3 flex flex-wrap items-center gap-2">
		{#if hilo.contexto_etiqueta}
			{#if hilo.contexto_tipo === 'equipo' && hilo.contexto_id}
				<Button href={`/equipos/${hilo.contexto_id}`} variant="outline" size="sm">
					<Icon name="laptop" size="sm" />
					{hilo.contexto_etiqueta}
				</Button>
			{:else}
				<Badge variant="info">{hilo.contexto_etiqueta}</Badge>
			{/if}
		{/if}
		<span class="text-xs text-muted-foreground">
			{hilo.mensajes.length} {hilo.mensajes.length === 1 ? 'mensaje' : 'mensajes'} · último
			{formatDateTime(hilo.ultimo_mensaje_en)}
		</span>
	</div>

	<ol class="mt-5 space-y-3" data-testid="lista-mensajes-hilo">
		{#each hilo.mensajes as mensaje (mensaje.id)}
			<li class={mensaje.autor_sub === miSub ? 'flex justify-end' : 'flex justify-start'}>
				<article
					class={mensaje.autor_sub === miSub
						? 'max-w-[90%] rounded-2xl rounded-br-sm bg-primary px-4 py-3 text-emphasis-foreground sm:max-w-[75%]'
						: 'max-w-[90%] rounded-2xl rounded-bl-sm border border-border bg-surface px-4 py-3 text-foreground sm:max-w-[75%]'}
				>
					<p class={mensaje.autor_sub === miSub ? 'text-xs font-medium opacity-80' : 'text-xs font-medium text-muted-foreground'}>
						{mensaje.autor_nombre || 'Usuario'} · {formatDateTime(mensaje.creado_en)}
					</p>
					<p class="mt-1 whitespace-pre-line text-sm">{mensaje.cuerpo}</p>
				</article>
			</li>
		{/each}
	</ol>

	<Card class="mt-6" title="Responder">
		<form
			class="space-y-3"
			onsubmit={(event) => {
				event.preventDefault();
				void enviarRespuesta();
			}}
		>
			<FormField label="Tu respuesta" htmlFor="hilo-respuesta">
				<Textarea
					inputId="hilo-respuesta"
					bind:value={respuesta}
					rows={4}
					maxlength={4000}
					placeholder="Escribe tu respuesta…"
				/>
			</FormField>
			{#if replyError}
				<Alert variant="danger">{replyError}</Alert>
			{/if}
			<div class="flex justify-end">
				<Button type="submit" loading={enviando}>
					<Icon name="send" size="sm" />
					Enviar respuesta
				</Button>
			</div>
		</form>
	</Card>
{/if}
