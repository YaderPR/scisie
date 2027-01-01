<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import {
		ApiError,
		createHilo,
		listDirectorioUsuarios,
		listEquipos,
		listHilos,
		type BandejaPage,
		type DirectorioUsuario,
		type Equipo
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
	import Dialog from '#lib/components/ui/Dialog.svelte';
	import EmptyState from '#lib/components/ui/EmptyState.svelte';
	import Input from '#lib/components/ui/Input.svelte';
	import Pagination from '#lib/components/ui/Pagination.svelte';
	import Select from '#lib/components/ui/Select.svelte';
	import Skeleton from '#lib/components/ui/Skeleton.svelte';
	import Tabs from '#lib/components/ui/Tabs.svelte';
	import Textarea from '#lib/components/ui/Textarea.svelte';
	import { toast } from '#lib/design/toast.svelte';
	import { formatDateTime } from '#lib/utils/format';

	type Carpeta = 'recibidos' | 'enviados';

	let carpeta = $state<Carpeta>('recibidos');
	let loading = $state(true);
	let pageError = $state('');
	let data = $state<BandejaPage | null>(null);
	let pagina = $state(1);

	let dialogOpen = $state(false);
	let usuarios = $state<DirectorioUsuario[]>([]);
	let equipos = $state<Equipo[]>([]);
	let cargandoOpciones = $state(false);
	let opcionesError = $state('');
	let formDestinatario = $state('');
	let formAsunto = $state('');
	let formCuerpo = $state('');
	let formEquipo = $state('');
	let enviando = $state(false);
	let formError = $state('');

	const hilos = $derived(data?.hilos ?? []);
	const puedeVerEquipos = $derived(Boolean(sessionStore.session?.permisos?.includes('equipos.ver')));

	onMount(() => {
		void cargar(1);
	});

	async function cargar(nuevaPagina = 1) {
		loading = true;
		pageError = '';
		try {
			data = await listHilos(carpeta, { pagina: nuevaPagina, por_pagina: 10 });
			pagina = data.pagina;
			await countersStore.refresh();
		} catch (error) {
			pageError = mensajeDe(error, 'No se pudo cargar la bandeja de mensajes.');
		} finally {
			loading = false;
		}
	}

	function cambiarCarpeta(key: string) {
		if (key === carpeta) return;
		carpeta = key as Carpeta;
		void cargar(1);
	}

	async function abrirNuevo() {
		dialogOpen = true;
		formDestinatario = '';
		formAsunto = '';
		formCuerpo = '';
		formEquipo = '';
		formError = '';
		opcionesError = '';
		if (usuarios.length > 0) return;
		cargandoOpciones = true;
		try {
			const [listaUsuarios, listaEquipos] = await Promise.all([
				listDirectorioUsuarios(),
				puedeVerEquipos ? listEquipos({ por_pagina: 100 }) : Promise.resolve(null)
			]);
			const miSub = sessionStore.session?.sub;
			usuarios = listaUsuarios.filter((user) => user.sub !== miSub);
			equipos = listaEquipos?.equipos ?? [];
		} catch (error) {
			opcionesError = mensajeDe(
				error,
				'No se pudo cargar el directorio de usuarios para elegir destinatario.'
			);
		} finally {
			cargandoOpciones = false;
		}
	}

	async function enviarNuevo() {
		formError = '';
		if (!formDestinatario) {
			formError = 'Selecciona un destinatario.';
			return;
		}
		if (!formAsunto.trim()) {
			formError = 'El asunto es obligatorio.';
			return;
		}
		if (!formCuerpo.trim()) {
			formError = 'El mensaje no puede estar vacío.';
			return;
		}
		enviando = true;
		try {
			const creado = await createHilo({
				destinatario_sub: formDestinatario,
				asunto: formAsunto.trim(),
				cuerpo: formCuerpo.trim(),
				equipo_id: formEquipo || undefined
			});
			dialogOpen = false;
			toast.success('Mensaje enviado.');
			await goto(`/mensajes/${creado.id}`);
		} catch (error) {
			formError = mensajeDe(error, 'No se pudo enviar el mensaje.');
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
	<title>Mensajes — SCISIE</title>
</svelte:head>

<PageHeader
	title="Mensajes"
	description="Mensajería interna entre usuarios activos. Cada conversación conserva su hilo completo y puede vincularse a un equipo del inventario."
>
	<Button onclick={abrirNuevo}>
		<Icon name="plus" size="sm" />
		Nuevo mensaje
	</Button>
</PageHeader>

<div class="mt-6">
	<Tabs
		label="Carpetas de mensajes"
		value={carpeta}
		items={[
			{ key: 'recibidos', label: 'Recibidos', count: data?.no_leidos_total },
			{ key: 'enviados', label: 'Enviados' }
		]}
		onchange={cambiarCarpeta}
	/>
</div>

{#if pageError}
	<div class="mt-4"><Alert variant="danger">{pageError}</Alert></div>
{/if}

{#if loading}
	<Card class="mt-4"><Skeleton count={5} /></Card>
{:else if hilos.length === 0}
	<div class="mt-4">
		<EmptyState
			icon="inbox"
			title={carpeta === 'recibidos' ? 'No tienes mensajes recibidos' : 'No has enviado mensajes'}
			description="Puedes escribir a cualquier usuario activo desde «Nuevo mensaje»."
			actionLabel="Nuevo mensaje"
			onaction={abrirNuevo}
		/>
	</div>
{:else}
	<ul class="mt-4 space-y-3" data-testid="lista-hilos">
		{#each hilos as hilo (hilo.id)}
			<li>
				<a
					href={`/mensajes/${hilo.id}`}
					class="block rounded-xl border border-border bg-surface p-4 transition hover:border-primary-border hover:bg-surface-muted/50"
					data-testid={`hilo-${hilo.id}`}
				>
					<div class="flex flex-wrap items-start justify-between gap-3">
						<div class="flex min-w-0 items-start gap-3">
							<span
								class="mt-0.5 flex h-9 w-9 shrink-0 items-center justify-center rounded-full bg-primary-muted text-primary"
							>
								<Icon name="user" size="sm" />
							</span>
							<div class="min-w-0">
								<div class="flex flex-wrap items-center gap-2">
									<span class="text-sm font-semibold text-foreground">
										{hilo.otro_usuario.nombre || 'Usuario'}
									</span>
									{#if hilo.no_leidos > 0}
										<Badge variant="danger">{hilo.no_leidos} sin leer</Badge>
									{/if}
									{#if hilo.contexto_etiqueta}
										<Badge variant="info">{hilo.contexto_etiqueta}</Badge>
									{/if}
								</div>
								<p class="mt-0.5 truncate text-sm font-medium text-foreground">{hilo.asunto}</p>
								<p class="mt-0.5 line-clamp-2 text-sm text-muted-foreground">
									{hilo.ultimo_mensaje}
								</p>
							</div>
						</div>
						<span class="shrink-0 text-xs text-muted-foreground">
							{formatDateTime(hilo.ultimo_mensaje_en)}
						</span>
					</div>
				</a>
			</li>
		{/each}
	</ul>

	{#if data && data.total_paginas > 1}
		<Pagination
			class="mt-4"
			page={data.pagina}
			totalPages={data.total_paginas}
			total={data.total}
			itemLabel="conversación"
			loading={loading}
			onchange={(p) => void cargar(p)}
		/>
	{/if}
{/if}

<Dialog
	open={dialogOpen}
	title="Nuevo mensaje"
	description="El destinatario recibirá una notificación y el correo según sus preferencias."
	size="lg"
	class="max-w-2xl"
>
	{#if opcionesError}
		<Alert variant="danger">{opcionesError}</Alert>
	{:else if cargandoOpciones}
		<Skeleton count={3} />
	{:else}
		<form
			class="space-y-4"
			onsubmit={(event) => {
				event.preventDefault();
				void enviarNuevo();
			}}
		>
			<FormField label="Destinatario" htmlFor="mensaje-destinatario" required>
				<Select
					inputId="mensaje-destinatario"
					bind:value={formDestinatario}
					options={usuarios.map((user) => ({
						value: user.sub,
						label: `${user.nombre} (${user.email})`
					}))}
					placeholder="Selecciona un usuario activo"
				/>
			</FormField>
			<FormField label="Asunto" htmlFor="mensaje-asunto" required>
				<Input
					inputId="mensaje-asunto"
					bind:value={formAsunto}
					maxlength={150}
					placeholder="Motivo del mensaje"
				/>
			</FormField>
			{#if puedeVerEquipos && equipos.length > 0}
				<FormField
					label="Equipo relacionado"
					htmlFor="mensaje-equipo"
					hint="opcional"
				>
					<Select
						inputId="mensaje-equipo"
						bind:value={formEquipo}
						options={equipos.map((equipo) => ({
							value: equipo.id,
							label: `${equipo.codigo_patrimonial} — ${equipo.nombre}`
						}))}
						placeholder="Sin equipo vinculado"
					/>
				</FormField>
			{/if}
			<FormField label="Mensaje" htmlFor="mensaje-cuerpo" required>
				<Textarea
					inputId="mensaje-cuerpo"
					bind:value={formCuerpo}
					rows={5}
					maxlength={4000}
					placeholder="Escribe tu mensaje…"
				/>
			</FormField>

			{#if formError}
				<Alert variant="danger">{formError}</Alert>
			{/if}

			<div class="flex justify-end gap-2">
				<Button variant="outline" disabled={enviando} onclick={() => (dialogOpen = false)}>
					Cancelar
				</Button>
				<Button type="submit" loading={enviando}>Enviar mensaje</Button>
			</div>
		</form>
	{/if}
</Dialog>
