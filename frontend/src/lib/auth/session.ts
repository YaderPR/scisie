import { goto } from '$app/navigation';
import { ApiError, fetchCurrentUser, type CurrentUserResponse } from '../api/client';
import { clearLocalSession, getCurrentUser, hasSessionHint } from './oidc';
import { trySilentRestore } from './rauthy-login';
import { rememberCurrentLocation } from './return-to';

// Intenta restaurar la sesión con prompt=none tras una recarga, sin salir de
// la SPA ni pasar por páginas intermedias; si no hay sesión en el IdP, limpia
// la pista local y manda al login.
export async function restoreOrLogin(): Promise<void> {
	rememberCurrentLocation();
	if (hasSessionHint()) {
		try {
			if (await trySilentRestore()) return;
		} catch {
			// Se trata como sesión no restaurable.
		}
		await clearLocalSession();
	}
	await goto('/login', { replace: true });
}

// Carga la sesión verificada contra authz-service. Un 401 limpia la sesión
// local y redirige al login; el resto de errores (por ejemplo 403 de usuario
// inactivo o 503 de verificación) se propagan para que la pantalla los muestre.
export async function loadSessionOrRedirect(): Promise<CurrentUserResponse | null> {
	let user = await getCurrentUser();
	if (!user) {
		await restoreOrLogin();
		// La restauración silenciosa ya deja el usuario en memoria; si no hubo
		// sesión en el IdP, restoreOrLogin navegó a /login y no hay nada que cargar.
		user = await getCurrentUser();
		if (!user) return null;
	}

	try {
		return await fetchCurrentUser();
	} catch (error) {
		if (error instanceof ApiError && error.status === 401) {
			rememberCurrentLocation();
			await clearLocalSession();
			await goto('/login?error=1', { replace: true });
			return null;
		}
		throw error;
	}
}
