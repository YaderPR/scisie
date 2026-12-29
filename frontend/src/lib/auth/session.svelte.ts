import type { CurrentUserResponse } from '../api/client';

/**
 * Sesión de la aplicación.
 *
 * La carga ocurre una sola vez en el layout del grupo de rutas internas
 * (`src/routes/(app)/+layout.svelte`) y se comparte con todas las páginas a
 * través de este estado modular, en lugar de que cada página vuelva a llamar a
 * `/auth/me`. Las páginas solo leen la sesión y comprueban sus permisos.
 */
export type SessionStatus = 'loading' | 'ready' | 'forbidden' | 'error';

let current = $state<CurrentUserResponse | null>(null);
let status = $state<SessionStatus>('loading');
let message = $state('');

function set(value: CurrentUserResponse | null, nextStatus: SessionStatus, text = '') {
	current = value;
	status = nextStatus;
	message = text;
}

export const sessionStore = {
	get session() {
		return current;
	},
	get status() {
		return status;
	},
	get message() {
		return message;
	},
	setReady(value: CurrentUserResponse) {
		set(value, 'ready');
	},
	setForbidden(text: string) {
		set(null, 'forbidden', text);
	},
	setError(text: string) {
		set(null, 'error', text);
	},
	/** Limpia la sesión tras un 401 produced durante una acción. */
	clear() {
		set(null, 'loading');
	}
};

/** Permiso efectivo del usuario autenticado (false si aún no hay sesión). */
export function hasPermission(permission: string): boolean {
	return Boolean(sessionStore.session?.permisos?.includes(permission));
}
