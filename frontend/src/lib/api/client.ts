import { clearLocalSession, getAccessToken } from '../auth/oidc';

const API_BASE = (import.meta.env.VITE_AUTHZ_API_BASE?.trim() || '/api/authz').replace(/\/+$/, '');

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

export interface CurrentUserResponse {
	sub: string;
	email?: string;
	nombre?: string;
	estado?: 'activo' | 'inactivo';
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
export async function apiFetch<T>(path: string, init: RequestInit = {}): Promise<T> {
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
		response = await fetch(`${API_BASE}${path}`, { ...init, headers });
	} catch {
		throw new ApiError(0, 'No se pudo conectar con el servicio de autenticación');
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
				: 'El servicio de autenticación respondió con un error';
		throw new ApiError(response.status, await readErrorMessage(response, fallback));
	}

	if (response.status === 204) {
		return undefined as T;
	}

	try {
		return (await response.json()) as T;
	} catch {
		throw new ApiError(response.status, 'La respuesta del servicio no es JSON válido');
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
