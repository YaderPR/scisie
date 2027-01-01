import { clearLocalSession, getAccessToken } from '../auth/oidc';

const API_BASE = (import.meta.env.VITE_AUTHZ_API_BASE?.trim() || '/api/authz').replace(/\/+$/, '');
const CORE_API_BASE = (import.meta.env.VITE_CORE_API_BASE?.trim() || '/api/core').replace(/\/+$/, '');
const COMM_API_BASE = (import.meta.env.VITE_COMM_API_BASE?.trim() || '/api/comm').replace(/\/+$/, '');

export class ApiError extends Error {
	constructor(
		readonly status: number,
		message: string
	) {
		super(message);
		this.name = 'ApiError';
	}
}

export interface RoleRef {
	id: string;
	nombre: string;
	activo: boolean;
}

export interface Avatar {
	mime: string;
	tamano_bytes: number;
	sha256: string;
	actualizado_en?: string;
}

export interface CurrentUserResponse {
	sub: string;
	email?: string;
	nombre?: string;
	estado?: 'activo' | 'inactivo';
	avatar?: Avatar | null;
	roles?: RoleRef[];
	permisos?: string[];
	message?: string;
}

export interface User {
	sub: string;
	email: string;
	nombre: string;
	estado: 'activo' | 'inactivo';
	desactivado_en?: string;
	avatar?: Avatar | null;
	roles: RoleRef[];
	creado_en?: string;
	actualizado_en?: string;
}

export interface Role {
	id: string;
	nombre: string;
	descripcion: string;
	es_sistema: boolean;
	activo: boolean;
	permisos: string[];
	creado_en?: string;
	actualizado_en?: string;
}

export interface Permission {
	clave: string;
	modulo: string;
	descripcion: string;
	reservado_administrador: boolean;
}

export interface CreateUserPayload {
	email: string;
	nombre: string;
	roles: string[];
}

export interface UpdateUserPayload extends CreateUserPayload {
	activo: boolean;
}

export interface CreateRolePayload {
	nombre: string;
	descripcion: string;
	permisos: string[];
}

export interface UpdateRolePayload extends CreateRolePayload {
	activo: boolean;
}

export interface Categoria {
	id: string;
	nombre: string;
	descripcion: string;
	activo: boolean;
	creado_en?: string;
	actualizado_en?: string;
}

export interface CategoriaPayload {
	nombre: string;
	descripcion: string;
}

export interface CategoriaUpdatePayload extends CategoriaPayload {
	activo: boolean;
}

export interface Ubicacion {
	id: string;
	nombre: string;
	edificio: string;
	piso: string;
	descripcion: string;
	activo: boolean;
	creado_en?: string;
	actualizado_en?: string;
}

export interface UbicacionPayload {
	nombre: string;
	edificio: string;
	piso: string;
	descripcion: string;
}

export interface UbicacionUpdatePayload extends UbicacionPayload {
	activo: boolean;
}

export interface Departamento {
	id: string;
	nombre: string;
	descripcion: string;
	activo: boolean;
	creado_en?: string;
	actualizado_en?: string;
}

export interface DepartamentoPayload {
	nombre: string;
	descripcion: string;
}

export interface DepartamentoUpdatePayload extends DepartamentoPayload {
	activo: boolean;
}

export interface Responsable {
	id: string;
	nombre_completo: string;
	cargo: string;
	departamento_id: string;
	departamento_nombre: string;
	activo: boolean;
	creado_en?: string;
	actualizado_en?: string;
}

export interface ResponsablePayload {
	nombre_completo: string;
	cargo: string;
	departamento_id: string;
}

export interface ResponsableUpdatePayload extends ResponsablePayload {
	activo: boolean;
}

async function readErrorMessage(response: Response, fallback: string): Promise<string> {
	try {
		const body: unknown = await response.json();
		if (
			body &&
			typeof body === 'object' &&
			'error' in body &&
			typeof body.error === 'string' &&
			body.error.trim()
		) {
			return body.error;
		}
	} catch {
		// El cuerpo no es JSON: se usa el mensaje genérico.
	}
	return fallback;
}

function jsonRequest(method: string, body: unknown): RequestInit {
	return {
		method,
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify(body)
	};
}

// Wrapper de fetch para la API: adjunta el Bearer desde la memoria, no registra
// el token y traduce los errores HTTP a ApiError conservando el mensaje del
// servidor (por ejemplo, la explicación de RF-40 al intentar dejar la
// instalación sin administradores activos).
interface ServiceRequestOptions {
	base?: string;
	serviceLabel?: string;
}

async function authorizedFetch(
	path: string,
	init: RequestInit = {},
	options: ServiceRequestOptions = {}
): Promise<Response> {
	const base = options.base ?? API_BASE;
	const serviceLabel = options.serviceLabel ?? 'servicio de autenticación';
	const token = await getAccessToken();
	if (!token) {
		throw new ApiError(401, 'La sesión no está disponible');
	}

	const headers = new Headers(init.headers);
	headers.set('Authorization', `Bearer ${token}`);
	if (!headers.has('Accept')) {
		headers.set('Accept', 'application/json');
	}

	let response: Response;
	try {
		response = await fetch(`${base}${path}`, { ...init, headers });
	} catch {
		throw new ApiError(0, `No se pudo conectar con el ${serviceLabel}`);
	}

	if (response.status === 401) {
		const message = await readErrorMessage(response, 'La sesión expiró o no es válida');
		await clearLocalSession();
		throw new ApiError(401, message);
	}

	if (!response.ok) {
		const fallback =
			response.status === 403
				? 'No tienes permiso para realizar esta acción'
				: `El ${serviceLabel} respondió con un error`;
		throw new ApiError(response.status, await readErrorMessage(response, fallback));
	}

	return response;
}

export async function apiFetch<T>(
	path: string,
	init: RequestInit = {},
	options: ServiceRequestOptions = {}
): Promise<T> {
	const response = await authorizedFetch(path, init, options);

	if (response.status === 204) {
		return undefined as T;
	}

	try {
		return (await response.json()) as T;
	} catch {
		throw new ApiError(response.status, 'La respuesta del servicio no es JSON válido');
	}
}

// Descarga un binario autenticado (por ejemplo, una imagen de avatar). El
// binario se devuelve como Blob para mostrarlo con una URL temporal `blob:`
// sin exponer tokens ni URLs directas a MinIO (RNF-24).
async function apiFetchBlob(path: string): Promise<Blob> {
	const response = await authorizedFetch(path, { headers: { Accept: 'image/*' } });
	try {
		return await response.blob();
	} catch {
		throw new ApiError(response.status, 'No se pudo leer la imagen recibida');
	}
}

export function fetchCurrentUser(): Promise<CurrentUserResponse> {
	return apiFetch<CurrentUserResponse>('/auth/me');
}

export async function listUsers(): Promise<User[]> {
	const data = await apiFetch<{ usuarios: User[] }>('/usuarios');
	return data.usuarios ?? [];
}

export function createUser(payload: CreateUserPayload): Promise<User> {
	return apiFetch<User>('/usuarios', jsonRequest('POST', payload));
}

export function updateUser(sub: string, payload: UpdateUserPayload): Promise<User> {
	return apiFetch<User>(`/usuarios/${encodeURIComponent(sub)}`, jsonRequest('PUT', payload));
}

export async function listRoles(): Promise<Role[]> {
	const data = await apiFetch<{ roles: Role[] }>('/roles');
	return data.roles ?? [];
}

export function createRole(payload: CreateRolePayload): Promise<Role> {
	return apiFetch<Role>('/roles', jsonRequest('POST', payload));
}

export function updateRole(id: string, payload: UpdateRolePayload): Promise<Role> {
	return apiFetch<Role>(`/roles/${encodeURIComponent(id)}`, jsonRequest('PUT', payload));
}

export async function listPermissions(): Promise<Permission[]> {
	const data = await apiFetch<{ permisos: Permission[] }>('/permisos');
	return data.permisos ?? [];
}

function avatarFormData(file: File): FormData {
	const form = new FormData();
	form.append('avatar', file);
	return form;
}

export function uploadOwnAvatar(file: File): Promise<Avatar> {
	return apiFetch<Avatar>('/auth/me/avatar', {
		method: 'PUT',
		body: avatarFormData(file)
	});
}

export function uploadUserAvatar(sub: string, file: File): Promise<Avatar> {
	return apiFetch<Avatar>(`/usuarios/${encodeURIComponent(sub)}/avatar`, {
		method: 'PUT',
		body: avatarFormData(file)
	});
}

export function fetchOwnAvatarBlob(): Promise<Blob> {
	return apiFetchBlob('/auth/me/avatar');
}

export function fetchUserAvatarBlob(sub: string): Promise<Blob> {
	return apiFetchBlob(`/usuarios/${encodeURIComponent(sub)}/avatar`);
}

const CORE_OPTIONS: ServiceRequestOptions = {
	base: CORE_API_BASE,
	serviceLabel: 'servicio de catálogos'
};

function coreFetch<T>(path: string, init: RequestInit = {}): Promise<T> {
	return apiFetch<T>(path, init, CORE_OPTIONS);
}

export async function listCategorias(): Promise<Categoria[]> {
	const data = await coreFetch<{ categorias: Categoria[] }>('/catalogos/categorias');
	return data.categorias ?? [];
}

export function createCategoria(payload: CategoriaPayload): Promise<Categoria> {
	return coreFetch<Categoria>('/catalogos/categorias', jsonRequest('POST', payload));
}

export function updateCategoria(id: string, payload: CategoriaUpdatePayload): Promise<Categoria> {
	return coreFetch<Categoria>(
		`/catalogos/categorias/${encodeURIComponent(id)}`,
		jsonRequest('PUT', payload)
	);
}

export async function listUbicaciones(): Promise<Ubicacion[]> {
	const data = await coreFetch<{ ubicaciones: Ubicacion[] }>('/catalogos/ubicaciones');
	return data.ubicaciones ?? [];
}

export function createUbicacion(payload: UbicacionPayload): Promise<Ubicacion> {
	return coreFetch<Ubicacion>('/catalogos/ubicaciones', jsonRequest('POST', payload));
}

export function updateUbicacion(id: string, payload: UbicacionUpdatePayload): Promise<Ubicacion> {
	return coreFetch<Ubicacion>(
		`/catalogos/ubicaciones/${encodeURIComponent(id)}`,
		jsonRequest('PUT', payload)
	);
}

export async function listDepartamentos(): Promise<Departamento[]> {
	const data = await coreFetch<{ departamentos: Departamento[] }>('/catalogos/departamentos');
	return data.departamentos ?? [];
}

export function createDepartamento(payload: DepartamentoPayload): Promise<Departamento> {
	return coreFetch<Departamento>('/catalogos/departamentos', jsonRequest('POST', payload));
}

export function updateDepartamento(
	id: string,
	payload: DepartamentoUpdatePayload
): Promise<Departamento> {
	return coreFetch<Departamento>(
		`/catalogos/departamentos/${encodeURIComponent(id)}`,
		jsonRequest('PUT', payload)
	);
}

export async function listResponsables(): Promise<Responsable[]> {
	const data = await coreFetch<{ responsables: Responsable[] }>('/catalogos/responsables');
	return data.responsables ?? [];
}

export function createResponsable(payload: ResponsablePayload): Promise<Responsable> {
	return coreFetch<Responsable>('/catalogos/responsables', jsonRequest('POST', payload));
}

export function updateResponsable(
	id: string,
	payload: ResponsableUpdatePayload
): Promise<Responsable> {
	return coreFetch<Responsable>(
		`/catalogos/responsables/${encodeURIComponent(id)}`,
		jsonRequest('PUT', payload)
	);
}

export type EquipoEstado = 'operativo' | 'en_reparacion' | 'en_almacen' | 'dado_de_baja';

export const EQUIPO_ESTADOS: { value: EquipoEstado; label: string }[] = [
	{ value: 'operativo', label: 'Operativo' },
	{ value: 'en_reparacion', label: 'En reparación' },
	{ value: 'en_almacen', label: 'En almacén' },
	{ value: 'dado_de_baja', label: 'Dado de baja' }
];

export const ESTADO_LABELS: Record<EquipoEstado, string> = {
	operativo: 'Operativo',
	en_reparacion: 'En reparación',
	en_almacen: 'En almacén',
	dado_de_baja: 'Dado de baja'
};

export type MovimientoTipo = 'estado' | 'ubicacion' | 'responsable' | 'departamento' | 'observacion';

export const MOVIMIENTO_TIPOS: { value: MovimientoTipo; label: string }[] = [
	{ value: 'estado', label: 'Estado' },
	{ value: 'ubicacion', label: 'Ubicación' },
	{ value: 'responsable', label: 'Responsable' },
	{ value: 'departamento', label: 'Departamento' },
	{ value: 'observacion', label: 'Observación' }
];

export const TIPO_MOVIMIENTO_LABELS: Record<MovimientoTipo, string> = {
	estado: 'Estado',
	ubicacion: 'Ubicación',
	responsable: 'Responsable',
	departamento: 'Departamento',
	observacion: 'Observación'
};

export interface Equipo {
	id: string;
	codigo_patrimonial: string;
	nombre: string;
	categoria_id: string;
	categoria_nombre: string;
	categoria_activa: boolean;
	marca: string;
	modelo: string;
	estado: EquipoEstado;
	ubicacion_id: string;
	ubicacion_nombre: string;
	ubicacion_edificio: string;
	ubicacion_activa: boolean;
	departamento_id: string;
	departamento_nombre: string;
	departamento_activo: boolean;
	responsable_id: string;
	responsable_nombre: string;
	responsable_activo: boolean;
	fecha_adquisicion: string;
	fecha_fin_garantia: string;
	fecha_proximo_mantenimiento: string;
	observaciones: string;
	ultimo_movimiento_en: string | null;
	creado_por_sub: string;
	actualizado_por_sub: string;
	creado_en: string;
	actualizado_en: string;
}

export interface EquipoPayload {
	codigo_patrimonial: string;
	nombre: string;
	categoria_id: string;
	marca: string;
	modelo: string;
	estado: EquipoEstado;
	ubicacion_id: string;
	departamento_id: string;
	responsable_id: string;
	fecha_adquisicion: string;
	fecha_fin_garantia: string;
	fecha_proximo_mantenimiento: string;
	observaciones: string;
}

export interface EquipoListParams {
	q?: string;
	categoria_id?: string;
	estado?: string;
	ubicacion_id?: string;
	departamento_id?: string;
	responsable_id?: string;
	orden?: string;
	direccion?: 'asc' | 'desc';
	pagina?: number;
	por_pagina?: number;
}

export interface EquipoPage {
	equipos: Equipo[];
	total: number;
	pagina: number;
	por_pagina: number;
	total_paginas: number;
}

export interface Movimiento {
	id: string;
	equipo_id: string;
	tipo: MovimientoTipo;
	valor_anterior: string;
	valor_nuevo: string;
	observaciones: string;
	usuario_sub: string;
	creado_en: string;
}

export interface MovimientoListParams {
	tipo?: string;
	desde?: string;
	hasta?: string;
	pagina?: number;
	por_pagina?: number;
}

export interface MovimientoPage {
	movimientos: Movimiento[];
	total: number;
	pagina: number;
	por_pagina: number;
	total_paginas: number;
}

function buildQuery(params: Record<string, string | number | undefined>): string {
	const search = new URLSearchParams();
	for (const [key, value] of Object.entries(params)) {
		if (value === undefined) continue;
		const text = String(value).trim();
		if (text !== '') search.set(key, text);
	}
	const query = search.toString();
	return query ? `?${query}` : '';
}

export function listEquipos(params: EquipoListParams = {}): Promise<EquipoPage> {
	return coreFetch<EquipoPage>(`/equipos${buildQuery({ ...params })}`);
}

export function getEquipo(id: string): Promise<Equipo> {
	return coreFetch<Equipo>(`/equipos/${encodeURIComponent(id)}`);
}

export function createEquipo(payload: EquipoPayload): Promise<Equipo> {
	return coreFetch<Equipo>('/equipos', jsonRequest('POST', payload));
}

export function updateEquipo(id: string, payload: EquipoPayload): Promise<Equipo> {
	return coreFetch<Equipo>(`/equipos/${encodeURIComponent(id)}`, jsonRequest('PUT', payload));
}

export function darDeBajaEquipo(id: string): Promise<Equipo> {
	return coreFetch<Equipo>(`/equipos/${encodeURIComponent(id)}/baja`, jsonRequest('POST', { confirmar: true }));
}

export function agregarObservacionEquipo(id: string, observaciones: string): Promise<Movimiento> {
	return coreFetch<Movimiento>(
		`/equipos/${encodeURIComponent(id)}/observaciones`,
		jsonRequest('POST', { observaciones })
	);
}

export function listMovimientosEquipo(
	id: string,
	params: MovimientoListParams = {}
): Promise<MovimientoPage> {
	return coreFetch<MovimientoPage>(
		`/equipos/${encodeURIComponent(id)}/movimientos${buildQuery({ ...params })}`
	);
}

export interface DashboardIndicadores {
	total: number;
	operativo: number;
	en_reparacion: number;
	en_almacen: number;
	dado_de_baja: number;
}

export interface DashboardItem {
	clave: string;
	nombre: string;
	detalle?: string;
	cantidad: number;
}

export interface DashboardMovimiento {
	id: string;
	equipo_id: string;
	equipo_codigo: string;
	equipo_nombre: string;
	tipo: MovimientoTipo;
	valor_anterior: string;
	valor_nuevo: string;
	observaciones: string;
	usuario_sub: string;
	creado_en: string;
}

export interface DashboardEquipo {
	id: string;
	codigo_patrimonial: string;
	nombre: string;
	estado: EquipoEstado;
	categoria_nombre: string;
	ubicacion_nombre: string;
	ubicacion_edificio: string;
	creado_en: string;
}

export interface DashboardResumen {
	indicadores: DashboardIndicadores;
	por_estado: DashboardItem[];
	por_categoria: DashboardItem[];
	por_ubicacion: DashboardItem[];
	ultimos_movimientos: DashboardMovimiento[];
	altas_recientes: DashboardEquipo[];
}

export function getDashboardResumen(): Promise<DashboardResumen> {
	return coreFetch<DashboardResumen>('/dashboard/resumen');
}


// ---------------------------------------------------------------------------
// communication-service (RF-41 a RF-48)
// ---------------------------------------------------------------------------

const COMM_OPTIONS: ServiceRequestOptions = {
	base: COMM_API_BASE,
	serviceLabel: 'servicio de comunicaciones'
};

function commFetch<T>(path: string, init: RequestInit = {}): Promise<T> {
	return apiFetch<T>(path, init, COMM_OPTIONS);
}

export type NotificationType =
	| 'alerta_garantia'
	| 'alerta_sin_movimiento'
	| 'alerta_mantenimiento'
	| 'comunicado'
	| 'mensaje_nuevo'
	| 'sistema';

export interface Notificacion {
	id: string;
	tipo: NotificationType;
	titulo: string;
	cuerpo: string;
	referencia_tipo?: 'equipo' | 'hilo' | 'comunicado' | '';
	referencia_id?: string;
	enlace?: string;
	leida: boolean;
	leida_en?: string | null;
	creado_en: string;
}

export interface NotificacionPage {
	notificaciones: Notificacion[];
	total: number;
	pagina: number;
	por_pagina: number;
	total_paginas: number;
	no_leidas: number;
}

export interface NotificacionListParams {
	tipo?: string;
	desde?: string;
	hasta?: string;
	pagina?: number;
	por_pagina?: number;
}

export interface Contadores {
	notificaciones_no_leidas: number;
	mensajes_no_leidos: number;
}

export interface Preferencias {
	correo_mensajes: boolean;
	correo_alertas: boolean;
	correo_comunicados: boolean;
	actualizado_en?: string;
}

export interface PreferenciasPayload {
	correo_mensajes: boolean;
	correo_alertas: boolean;
	correo_comunicados: boolean;
}

export interface DirectorioUsuario {
	sub: string;
	nombre: string;
	email: string;
}

export interface DirectorioRol {
	id: string;
	nombre: string;
}

export interface PlantillaCorreo {
	clave: string;
	nombre: string;
	asunto: string;
	cuerpo_html: string;
	cuerpo_texto: string;
	descripcion: string;
	actualizado_por_sub?: string;
	actualizado_en: string;
}

export interface PlantillaCorreoPayload {
	asunto: string;
	cuerpo_html: string;
	cuerpo_texto: string;
}

export interface ReglaAlerta {
	clave: string;
	nombre: string;
	descripcion: string;
	activa: boolean;
	dias_umbral: number;
	actualizado_por_sub?: string;
	actualizado_en: string;
}

export interface ReglaAlertaPayload {
	activa: boolean;
	dias_umbral: number;
}

export interface ComunicadoPayload {
	titulo: string;
	cuerpo: string;
	destinatario_tipo: 'todos' | 'rol';
	rol_id?: string;
	enviar_correo: boolean;
}

export interface ComunicadoResult {
	id: string;
	titulo: string;
	destinatario_tipo: 'todos' | 'rol';
	rol_id?: string;
	enviar_correo: boolean;
	destinatarios: number;
	correos_encolados: number;
	creado_en: string;
}

export interface ComunicadoResumen {
	id: string;
	titulo: string;
	cuerpo: string;
	destinatario_tipo: 'todos' | 'rol';
	rol_id?: string;
	enviar_correo: boolean;
	destinatarios: number;
	correos_encolados: number;
	creado_por_sub?: string;
	creado_en: string;
}

export interface ComunicadoPage {
	comunicados: ComunicadoResumen[];
	total: number;
	pagina: number;
	por_pagina: number;
	total_paginas: number;
}

export interface EntregaCorreo {
	id: string;
	plantilla_clave?: string;
	destinatario_email: string;
	asunto: string;
	estado: 'pendiente' | 'enviado' | 'fallido';
	intentos: number;
	max_intentos: number;
	ultimo_error?: string;
	enviado_en?: string | null;
	creado_en: string;
}

export interface EntregaPage {
	entregas: EntregaCorreo[];
	total: number;
	pagina: number;
	por_pagina: number;
	total_paginas: number;
}

export interface Participante {
	sub: string;
	nombre: string;
	email: string;
	rol: 'creador' | 'destinatario' | '';
	activo: boolean;
}

export interface Mensaje {
	id: string;
	hilo_id: string;
	autor_sub: string;
	autor_nombre: string;
	cuerpo: string;
	creado_en: string;
}

export interface HiloResumen {
	id: string;
	asunto: string;
	contexto_tipo?: string;
	contexto_id?: string;
	contexto_etiqueta?: string;
	otro_usuario: Participante;
	mi_rol: 'creador' | 'destinatario';
	ultimo_mensaje_en: string;
	ultimo_mensaje: string;
	ultimo_autor_sub: string;
	no_leidos: number;
}

export interface HiloDetalle extends HiloResumen {
	participantes: Participante[];
	mensajes: Mensaje[];
}

export interface BandejaPage {
	carpeta: 'recibidos' | 'enviados';
	hilos: HiloResumen[];
	total: number;
	pagina: number;
	por_pagina: number;
	total_paginas: number;
	no_leidos_total: number;
}

export interface CrearHiloPayload {
	destinatario_sub: string;
	asunto: string;
	cuerpo: string;
	equipo_id?: string;
}

export interface CrearHiloResult {
	id: string;
	asunto: string;
}

export function fetchContadores(): Promise<Contadores> {
	return commFetch<Contadores>('/contadores');
}

export function listNotificaciones(
	params: NotificacionListParams = {}
): Promise<NotificacionPage> {
	return commFetch<NotificacionPage>(`/notificaciones${buildQuery({ ...params })}`);
}

export function setNotificacionLeida(id: string, leida: boolean): Promise<Notificacion> {
	return commFetch<Notificacion>(
		`/notificaciones/${encodeURIComponent(id)}/leida`,
		jsonRequest('PUT', { leida })
	);
}

export function fetchPreferencias(): Promise<Preferencias> {
	return commFetch<Preferencias>('/preferencias');
}

export function updatePreferencias(payload: PreferenciasPayload): Promise<Preferencias> {
	return commFetch<Preferencias>('/preferencias', jsonRequest('PUT', payload));
}

export async function listDirectorioUsuarios(): Promise<DirectorioUsuario[]> {
	const data = await commFetch<{ usuarios: DirectorioUsuario[] }>('/directorio/usuarios');
	return data.usuarios ?? [];
}

export async function listDirectorioRoles(): Promise<DirectorioRol[]> {
	const data = await commFetch<{ roles: DirectorioRol[] }>('/directorio/roles');
	return data.roles ?? [];
}

export function listHilos(
	carpeta: 'recibidos' | 'enviados',
	params: { pagina?: number; por_pagina?: number } = {}
): Promise<BandejaPage> {
	return commFetch<BandejaPage>(`/mensajes${buildQuery({ carpeta, ...params })}`);
}

export function createHilo(payload: CrearHiloPayload): Promise<CrearHiloResult> {
	return commFetch<CrearHiloResult>('/mensajes', jsonRequest('POST', payload));
}

export function getHilo(id: string): Promise<HiloDetalle> {
	return commFetch<HiloDetalle>(`/mensajes/${encodeURIComponent(id)}`);
}

export function responderHilo(id: string, cuerpo: string): Promise<Mensaje> {
	return commFetch<Mensaje>(
		`/mensajes/${encodeURIComponent(id)}/respuestas`,
		jsonRequest('POST', { cuerpo })
	);
}

export async function listPlantillasCorreo(): Promise<PlantillaCorreo[]> {
	const data = await commFetch<{ plantillas: PlantillaCorreo[] }>('/admin/plantillas');
	return data.plantillas ?? [];
}

export function updatePlantillaCorreo(
	clave: string,
	payload: PlantillaCorreoPayload
): Promise<PlantillaCorreo> {
	return commFetch<PlantillaCorreo>(
		`/admin/plantillas/${encodeURIComponent(clave)}`,
		jsonRequest('PUT', payload)
	);
}

export function listEntregasCorreo(
	params: { pagina?: number; por_pagina?: number } = {}
): Promise<EntregaPage> {
	return commFetch<EntregaPage>(`/admin/correos${buildQuery({ ...params })}`);
}

export function listComunicados(
	params: { pagina?: number; por_pagina?: number } = {}
): Promise<ComunicadoPage> {
	return commFetch<ComunicadoPage>(`/admin/comunicados${buildQuery({ ...params })}`);
}

export function publicarComunicado(payload: ComunicadoPayload): Promise<ComunicadoResult> {
	return commFetch<ComunicadoResult>('/admin/comunicados', jsonRequest('POST', payload));
}

export async function listReglasAlerta(): Promise<ReglaAlerta[]> {
	const data = await coreFetch<{ reglas: ReglaAlerta[] }>('/alertas/reglas');
	return data.reglas ?? [];
}

export function updateReglaAlerta(
	clave: string,
	payload: ReglaAlertaPayload
): Promise<ReglaAlerta> {
	return coreFetch<ReglaAlerta>(
		`/alertas/reglas/${encodeURIComponent(clave)}`,
		jsonRequest('PUT', payload)
	);
}
