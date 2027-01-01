<script lang="ts">
	import { onMount } from 'svelte';
	import {
		ApiError,
		listComunicados,
		listDirectorioRoles,
		listEntregasCorreo,
		listPlantillasCorreo,
		listReglasAlerta,
		publicarComunicado,
		updatePlantillaCorreo,
		updateReglaAlerta,
		type ComunicadoPage,
		type DirectorioRol,
		type EntregaPage,
		type PlantillaCorreo,
		type ReglaAlerta
	} from '#lib/api/client';
	import { hasPermission } from '#lib/auth/session.svelte';
	import FormField from '#lib/components/domain/FormField.svelte';
	import PageHeader from '#lib/components/domain/PageHeader.svelte';
	import Icon from '#lib/components/icons/Icon.svelte';
	import Alert from '#lib/components/ui/Alert.svelte';
	import Badge from '#lib/components/ui/Badge.svelte';
	import Button from '#lib/components/ui/Button.svelte';
	import Card from '#lib/components/ui/Card.svelte';
	import Checkbox from '#lib/components/ui/Checkbox.svelte';
	import Dialog from '#lib/components/ui/Dialog.svelte';
	import EmptyState from '#lib/components/ui/EmptyState.svelte';
	import Input from '#lib/components/ui/Input.svelte';
	import Pagination from '#lib/components/ui/Pagination.svelte';
	import Select from '#lib/components/ui/Select.svelte';
	import Skeleton from '#lib/components/ui/Skeleton.svelte';
	import Table, { type TableColumn } from '#lib/components/ui/Table.svelte';
	import Tabs from '#lib/components/ui/Tabs.svelte';
	import Textarea from '#lib/components/ui/Textarea.svelte';
	import { toast } from '#lib/design/toast.svelte';
	import { formatDateTime } from '#lib/utils/format';

	const canConfig = $derived(hasPermission('notificaciones.configurar'));
	const canPublish = $derived(hasPermission('comunicados.publicar'));

	const tabs = $derived([
		...(canConfig
			? [
					{ key: 'reglas', label: 'Reglas de alerta' },
					{ key: 'plantillas', label: 'Plantillas de correo' }
				]
			: []),
		...(canPublish ? [{ key: 'comunicados', label: 'Comunicados' }] : []),
		...(canConfig ? [{ key: 'entregas', label: 'Entregas de correo' }] : [])
	]);

	let selectedTab = $state('');
	const tab = $derived(
		tabs.some((item) => item.key === selectedTab) ? selectedTab : (tabs[0]?.key ?? '')
	);

	// --- Reglas de alerta ---
	let reglas = $state<ReglaAlerta[]>([]);
	let reglasLoading = $state(false);
	let reglasError = $state('');
	let reglasDraft = $state<Record<string, { activa: boolean; dias: string }>>({});
	let guardandoRegla = $state<string | null>(null);

	// --- Plantillas ---
	let plantillas = $state<PlantillaCorreo[]>([]);
	let plantillasLoading = $state(false);
	let plantillasError = $state('');
	let plantillaEditando = $state<PlantillaCorreo | null>(null);
	let dialogPlantilla = $state(false);
	let formAsunto = $state('');
	let formHtml = $state('<p></p>');
	let formTexto = $state('');
	let formPlantillaError = $state('');
	let guardandoPlantilla = $state(false);

	// --- Comunicados ---
	let comunicados = $state<ComunicadoPage | null>(null);
	let comunicadosLoading = $state(false);
	let comunicadosError = $state('');
	let roles = $state<DirectorioRol[]>([]);
	let comTitulo = $state('');
	let comCuerpo = $state('');
	let comDestino = $state<'todos' | 'rol'>('todos');
	let comRol = $state('');
	let comEnviarCorreo = $state(true);
	let publicando = $state(false);
	let comFormError = $state('');
	let paginaCom = $state(1);

	// --- Entregas ---
	let entregas = $state<EntregaPage | null>(null);
	let entregasLoading = $state(false);
	let entregasError = $state('');
	let paginaEnt = $state(1);

	const COMUNICADO_COLUMNS: TableColumn[] = [
		{ key: 'titulo', label: 'Título' },
		{ key: 'destinatario', label: 'Destinatarios' },
		{ key: 'correos', label: 'Correos', align: 'right' },
		{ key: 'fecha', label: 'Publicado', align: 'right' }
	];
	const ENTREGA_COLUMNS: TableColumn[] = [
		{ key: 'destinatario', label: 'Destinatario' },
		{ key: 'asunto', label: 'Asunto' },
		{ key: 'estado', label: 'Estado' },
		{ key: 'intentos', label: 'Intentos', align: 'right' },
		{ key: 'fecha', label: 'Creado', align: 'right' }
	];

	onMount(() => {
		selectedTab = tab;
		void cargarTab(tab);
	});

	function cargarTab(key: string) {
		if (key === 'reglas') void cargarReglas();
		if (key === 'plantillas') void cargarPlantillas();
		if (key === 'comunicados') void cargarComunicados(paginaCom);
		if (key === 'entregas') void cargarEntregas(paginaEnt);
	}

	function cambiarTab(key: string) {
		selectedTab = key;
		cargarTab(key);
	}

	async function cargarReglas() {
		reglasLoading = true;
		reglasError = '';
		try {
			reglas = await listReglasAlerta();
			reglasDraft = Object.fromEntries(
				reglas.map((regla) => [
					regla.clave,
					{ activa: regla.activa, dias: String(regla.dias_umbral) }
				])
			);
		} catch (error) {
			reglasError = mensajeDe(error, 'No se pudieron cargar las reglas de alerta.');
		} finally {
			reglasLoading = false;
		}
	}

	async function guardarRegla(regla: ReglaAlerta) {
		const draft = reglasDraft[regla.clave];
		if (!draft) return;
		const dias = Number(draft.dias);
		if (!Number.isInteger(dias) || dias < 1 || dias > 3650) {
			toast.danger('El umbral debe ser un número entero entre 1 y 3650 días.');
			return;
		}
		guardandoRegla = regla.clave;
		try {
			const actualizada = await updateReglaAlerta(regla.clave, {
				activa: draft.activa,
				dias_umbral: dias
			});
			reglas = reglas.map((item) => (item.clave === actualizada.clave ? actualizada : item));
			reglasDraft = {
				...reglasDraft,
				[regla.clave]: {
					activa: actualizada.activa,
					dias: String(actualizada.dias_umbral)
				}
			};
			toast.success(`Regla «${actualizada.nombre}» actualizada.`);
		} catch (error) {
			toast.danger(mensajeDe(error, 'No se pudo actualizar la regla.'));
		} finally {
			guardandoRegla = null;
		}
	}

	async function cargarPlantillas() {
		plantillasLoading = true;
		plantillasError = '';
		try {
			plantillas = await listPlantillasCorreo();
		} catch (error) {
			plantillasError = mensajeDe(error, 'No se pudieron cargar las plantillas de correo.');
		} finally {
			plantillasLoading = false;
		}
	}

	function abrirEdicionPlantilla(plantilla: PlantillaCorreo) {
		plantillaEditando = plantilla;
		formAsunto = plantilla.asunto;
		formHtml = plantilla.cuerpo_html;
		formTexto = plantilla.cuerpo_texto;
		formPlantillaError = '';
		dialogPlantilla = true;
	}

	async function guardarPlantilla() {
		if (!plantillaEditando) return;
		formPlantillaError = '';
		if (!formAsunto.trim() || !formHtml.trim() || !formTexto.trim()) {
			formPlantillaError = 'Asunto, cuerpo HTML y cuerpo en texto plano son obligatorios.';
			return;
		}
		guardandoPlantilla = true;
		try {
			const actualizada = await updatePlantillaCorreo(plantillaEditando.clave, {
				asunto: formAsunto,
				cuerpo_html: formHtml,
				cuerpo_texto: formTexto
			});
			plantillas = plantillas.map((item) =>
				item.clave === actualizada.clave ? actualizada : item
			);
			dialogPlantilla = false;
			toast.success(`Plantilla «${actualizada.nombre}» actualizada.`);
		} catch (error) {
			formPlantillaError = mensajeDe(error, 'No se pudo guardar la plantilla.');
		} finally {
			guardandoPlantilla = false;
		}
	}

	async function cargarComunicados(pagina = 1) {
		comunicadosLoading = true;
		comunicadosError = '';
		try {
			const [page, rolesList] = await Promise.all([
				listComunicados({ pagina, por_pagina: 10 }),
				roles.length > 0 ? Promise.resolve(roles) : listDirectorioRoles()
			]);
			comunicados = page;
			roles = rolesList;
			paginaCom = page.pagina;
		} catch (error) {
			comunicadosError = mensajeDe(error, 'No se pudieron cargar los comunicados.');
		} finally {
			comunicadosLoading = false;
		}
	}

	async function enviarComunicado() {
		comFormError = '';
		if (!comTitulo.trim()) {
			comFormError = 'El título es obligatorio.';
			return;
		}
		if (!comCuerpo.trim()) {
			comFormError = 'El cuerpo del comunicado es obligatorio.';
			return;
		}
		if (comDestino === 'rol' && !comRol) {
			comFormError = 'Selecciona el rol destinatario.';
			return;
		}
		publicando = true;
		try {
			const resultado = await publicarComunicado({
				titulo: comTitulo.trim(),
				cuerpo: comCuerpo.trim(),
				destinatario_tipo: comDestino,
				rol_id: comDestino === 'rol' ? comRol : undefined,
				enviar_correo: comEnviarCorreo
			});
			comTitulo = '';
			comCuerpo = '';
			comDestino = 'todos';
			comRol = '';
			comEnviarCorreo = true;
			toast.success(
				`Comunicado publicado para ${resultado.destinatarios} destinatario${resultado.destinatarios === 1 ? '' : 's'} · ${resultado.correos_encolados} correo${resultado.correos_encolados === 1 ? '' : 's'} en cola.`
			);
			await cargarComunicados(1);
		} catch (error) {
			comFormError = mensajeDe(error, 'No se pudo publicar el comunicado.');
		} finally {
			publicando = false;
		}
	}

	async function cargarEntregas(pagina = 1) {
		entregasLoading = true;
		entregasError = '';
		try {
			entregas = await listEntregasCorreo({ pagina, por_pagina: 15 });
			paginaEnt = entregas.pagina;
		} catch (error) {
			entregasError = mensajeDe(error, 'No se pudo cargar la bitácora de correos.');
		} finally {
			entregasLoading = false;
		}
	}

	function estadoBadge(estado: string): 'success' | 'warning' | 'danger' {
		if (estado === 'enviado') return 'success';
		if (estado === 'pendiente') return 'warning';
		return 'danger';
	}

	function mensajeDe(error: unknown, fallback: string): string {
		if (error instanceof ApiError) return error.message;
		return fallback;
	}
</script>

<svelte:head>
	<title>Comunicaciones — SCISIE</title>
</svelte:head>

<PageHeader
	title="Comunicaciones"
	description="Configuración de alertas automáticas, plantillas de correo, comunicados internos y bitácora de entregas."
/>

{#if tabs.length === 0}
	<Card class="mt-6">
		<Alert variant="danger">No tienes permiso para administrar comunicaciones.</Alert>
	</Card>
{:else}
	<div class="mt-6">
		<Tabs label="Secciones de administración" value={tab} items={tabs} onchange={cambiarTab} />
	</div>

	{#if tab === 'reglas'}
		<section class="mt-4" aria-label="Reglas de alerta">
			<p class="text-sm text-muted-foreground">
				Cada regla evalúa periódicamente el inventario y genera notificaciones y correos para los
				usuarios con rol administrador. El umbral se expresa en días.
			</p>
			{#if reglasError}
				<div class="mt-4"><Alert variant="danger">{reglasError}</Alert></div>
			{:else if reglasLoading}
				<Card class="mt-4"><Skeleton count={3} /></Card>
			{:else if reglas.length === 0}
				<div class="mt-4"><EmptyState icon="bell" title="No hay reglas configuradas" /></div>
			{:else}
				<div class="mt-4 grid gap-4 lg:grid-cols-3">
					{#each reglas as regla (regla.clave)}
						<Card title={regla.nombre}>
							<p class="text-sm text-muted-foreground">{regla.descripcion}</p>
							<div class="mt-4 space-y-3">
								<Checkbox
									inputId={`regla-activa-${regla.clave}`}
									bind:checked={reglasDraft[regla.clave].activa}
									label="Regla activa"
								/>
								<FormField
									label="Umbral en días"
									htmlFor={`regla-dias-${regla.clave}`}
								>
									<Input
										inputId={`regla-dias-${regla.clave}`}
										type="number"
										bind:value={reglasDraft[regla.clave].dias}
									/>
								</FormField>
								<p class="text-xs text-muted-foreground">
									Clave: <span class="font-mono">{regla.clave}</span>
									{#if regla.actualizado_en}
										· actualizada {formatDateTime(regla.actualizado_en)}
									{/if}
								</p>
								<Button
									size="sm"
									loading={guardandoRegla === regla.clave}
									disabled={guardandoRegla !== null}
									onclick={() => guardarRegla(regla)}
								>
									Guardar regla
								</Button>
							</div>
						</Card>
					{/each}
				</div>
			{/if}
		</section>
	{:else if tab === 'plantillas'}
		<section class="mt-4" aria-label="Plantillas de correo">
			<p class="text-sm text-muted-foreground">
				Las plantillas usan variables simples como <span class="font-mono">{'{{.Titulo}}'}</span>;
				el HTML se escapa automáticamente al renderizar. No se permiten funciones ni bloques de
				control.
			</p>
			{#if plantillasError}
				<div class="mt-4"><Alert variant="danger">{plantillasError}</Alert></div>
			{:else if plantillasLoading}
				<Card class="mt-4"><Skeleton count={4} /></Card>
			{:else}
				<div class="mt-4 grid gap-4 lg:grid-cols-2">
					{#each plantillas as plantilla (plantilla.clave)}
						<Card title={plantilla.nombre}>
							<div class="flex flex-wrap items-center gap-2">
								<Badge variant="neutral">{plantilla.clave}</Badge>
								<span class="text-xs text-muted-foreground">
									Actualizada {formatDateTime(plantilla.actualizado_en)}
								</span>
							</div>
							<p class="mt-2 text-sm text-muted-foreground">{plantilla.descripcion}</p>
							<p class="mt-2 text-sm text-foreground">
								<span class="font-medium">Asunto:</span> {plantilla.asunto}
							</p>
							<div class="mt-3">
								<Button
									variant="outline"
									size="sm"
									onclick={() => abrirEdicionPlantilla(plantilla)}
								>
									<Icon name="pencil" size="sm" />
									Editar plantilla
								</Button>
							</div>
						</Card>
					{/each}
				</div>
			{/if}
		</section>
	{:else if tab === 'comunicados'}
		<section class="mt-4 grid gap-6 lg:grid-cols-5" aria-label="Comunicados">
			<Card class="lg:col-span-2" title="Publicar comunicado">
				<form
					class="space-y-4"
					onsubmit={(event) => {
						event.preventDefault();
						void enviarComunicado();
					}}
				>
					<FormField label="Título" htmlFor="com-titulo" required>
						<Input
							inputId="com-titulo"
							bind:value={comTitulo}
							maxlength={150}
							placeholder="Ej. Corte programado de red"
						/>
					</FormField>
					<FormField label="Mensaje" htmlFor="com-cuerpo" required>
						<Textarea
							inputId="com-cuerpo"
							bind:value={comCuerpo}
							rows={5}
							maxlength={4000}
							placeholder="Detalle del comunicado para los destinatarios…"
						/>
					</FormField>
					<FormField label="Destinatarios" htmlFor="com-destino" required>
						<Select
							inputId="com-destino"
							bind:value={comDestino}
							options={[
								{ value: 'todos', label: 'Todos los usuarios activos' },
								{ value: 'rol', label: 'Usuarios de un rol' }
							]}
							placeholder={null}
						/>
					</FormField>
					{#if comDestino === 'rol'}
						<FormField label="Rol destinatario" htmlFor="com-rol" required>
							<Select
								inputId="com-rol"
								bind:value={comRol}
								options={roles.map((rol) => ({ value: rol.id, label: rol.nombre }))}
								placeholder="Selecciona un rol activo"
							/>
						</FormField>
					{/if}
					<Checkbox
						inputId="com-enviar-correo"
						bind:checked={comEnviarCorreo}
						label="Enviar también por correo a quienes lo tienen habilitado"
					/>
					{#if comFormError}
						<Alert variant="danger">{comFormError}</Alert>
					{/if}
					<Button type="submit" loading={publicando}>Publicar comunicado</Button>
				</form>
			</Card>

			<div class="lg:col-span-3">
				{#if comunicadosError}
					<Alert variant="danger">{comunicadosError}</Alert>
				{:else if comunicadosLoading && !comunicados}
					<Card><Skeleton count={5} /></Card>
				{:else if !comunicados || comunicados.comunicados.length === 0}
					<EmptyState
						icon="megaphone"
						title="Todavía no hay comunicados publicados"
						description="Los comunicados enviados aparecerán aquí con su alcance y correos encolados."
					/>
				{:else}
					<Table columns={COMUNICADO_COLUMNS}>
						{#each comunicados.comunicados as item (item.id)}
							<tr class="border-b border-border align-top last:border-b-0">
								<td class="px-3 py-3">
									<p class="font-medium text-foreground">{item.titulo}</p>
									<p class="mt-0.5 line-clamp-2 text-xs text-muted-foreground">{item.cuerpo}</p>
								</td>
								<td class="px-3 py-3 text-muted-foreground">
									{item.destinatario_tipo === 'todos' ? 'Todos' : 'Rol'} · {item.destinatarios}
								</td>
								<td class="px-3 py-3 text-right text-muted-foreground">{item.correos_encolados}</td>
								<td class="px-3 py-3 text-right text-muted-foreground">
									{formatDateTime(item.creado_en)}
								</td>
							</tr>
						{/each}
					</Table>
					{#if comunicados.total_paginas > 1}
						<Pagination
							class="mt-4"
							page={comunicados.pagina}
							totalPages={comunicados.total_paginas}
							total={comunicados.total}
							itemLabel="comunicado"
							loading={comunicadosLoading}
							onchange={(p) => void cargarComunicados(p)}
						/>
					{/if}
				{/if}
			</div>
		</section>
	{:else if tab === 'entregas'}
		<section class="mt-4" aria-label="Entregas de correo">
			<p class="text-sm text-muted-foreground">
				Bitácora de los correos encolados por notificaciones, comunicados y mensajes. Los fallos se
				reintentan con espera exponencial hasta agotar los intentos.
			</p>
			{#if entregasError}
				<div class="mt-4"><Alert variant="danger">{entregasError}</Alert></div>
			{:else if entregasLoading && !entregas}
				<Card class="mt-4"><Skeleton count={5} /></Card>
			{:else if !entregas || entregas.entregas.length === 0}
				<div class="mt-4">
					<EmptyState
						icon="mail"
						title="Todavía no hay correos registrados"
						description="Cuando se genere una alerta, un comunicado o un mensaje con correo habilitado, verás su entrega aquí."
					/>
				</div>
			{:else}
				<div class="mt-4">
					<Table columns={ENTREGA_COLUMNS}>
						{#each entregas.entregas as entrega (entrega.id)}
							<tr class="border-b border-border align-top last:border-b-0">
								<td class="px-3 py-3 text-foreground">{entrega.destinatario_email}</td>
								<td class="px-3 py-3">
									<p class="text-foreground">{entrega.asunto}</p>
									{#if entrega.plantilla_clave}
										<p class="mt-0.5 font-mono text-xs text-muted-foreground">
											{entrega.plantilla_clave}
										</p>
									{/if}
								</td>
								<td class="px-3 py-3">
									<Badge variant={estadoBadge(entrega.estado)}>{entrega.estado}</Badge>
									{#if entrega.ultimo_error}
										<p class="mt-1 max-w-xs text-xs text-danger-foreground">
											{entrega.ultimo_error}
										</p>
									{/if}
								</td>
								<td class="px-3 py-3 text-right text-muted-foreground">
									{entrega.intentos}/{entrega.max_intentos}
								</td>
								<td class="px-3 py-3 text-right text-muted-foreground">
									{formatDateTime(entrega.creado_en)}
								</td>
							</tr>
						{/each}
					</Table>
					{#if entregas.total_paginas > 1}
						<Pagination
							class="mt-4"
							page={entregas.pagina}
							totalPages={entregas.total_paginas}
							total={entregas.total}
							itemLabel="correo"
							loading={entregasLoading}
							onchange={(p) => void cargarEntregas(p)}
						/>
					{/if}
				</div>
			{/if}
		</section>
	{/if}
{/if}

<Dialog
	open={dialogPlantilla}
	title={plantillaEditando ? `Editar plantilla: ${plantillaEditando.nombre}` : 'Editar plantilla'}
	description={plantillaEditando?.descripcion}
	size="lg"
	class="max-w-3xl"
>
	{#if plantillaEditando}
		<form
			class="space-y-4"
			onsubmit={(event) => {
				event.preventDefault();
				void guardarPlantilla();
			}}
		>
			<FormField
				label="Asunto"
				htmlFor="plantilla-asunto"
				hint="admite variables"
				required
			>
				<Input inputId="plantilla-asunto" bind:value={formAsunto} maxlength={200} />
			</FormField>
			<FormField
				label="Cuerpo HTML"
				htmlFor="plantilla-html"
				hint="se escapa el contenido de las variables"
				required
			>
				<Textarea inputId="plantilla-html" bind:value={formHtml} rows={8} />
			</FormField>
			<FormField
				label="Cuerpo en texto plano"
				htmlFor="plantilla-texto"
				hint="alternativa para clientes sin HTML"
				required
			>
				<Textarea inputId="plantilla-texto" bind:value={formTexto} rows={5} />
			</FormField>
			{#if formPlantillaError}
				<Alert variant="danger">{formPlantillaError}</Alert>
			{/if}
			<div class="flex justify-end gap-2">
				<Button variant="outline" disabled={guardandoPlantilla} onclick={() => (dialogPlantilla = false)}>
					Cancelar
				</Button>
				<Button type="submit" loading={guardandoPlantilla}>Guardar plantilla</Button>
			</div>
		</form>
	{/if}
</Dialog>
