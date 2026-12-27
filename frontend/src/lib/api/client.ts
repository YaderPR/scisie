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

export interface CurrentUserResponse {
	sub: string;
	email?: string;
	message?: string;
}

// Wrapper de fetch para la API: adjunta el Bearer desde la memoria, no registra
// el token y traduce los errores HTTP a ApiError.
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
		await clearLocalSession();
		throw new ApiError(401, 'La sesión expiró o no es válida');
	}

	if (!response.ok) {
		throw new ApiError(response.status, 'El servicio de autenticación respondió con un error');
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
