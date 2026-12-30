import { goto } from '$app/navigation';
import { ApiError, fetchCurrentUser, type CurrentUserResponse } from '../api/client';
import { clearLocalSession, getCurrentUser, hasSessionHint, restoreSession } from './oidc';
import { rememberCurrentLocation } from './return-to';

// Intenta restaurar la sesión con prompt=none tras una recarga; si no hay
// sesión en Rauthy, limpia la pista local y manda al login. Antes de salir se
// recuerda la ruta actual: la restauración pasa por Rauthy y vuelve por
// `/auth/callback`, que es quien consume el destino guardado.
export async function restoreOrLogin(): Promise<void> {
	rememberCurrentLocation();
	if (hasSessionHint()) {
		try {
			await restoreSession();
			return;
		} catch {
			await clearLocalSession();
		}
	}
	await goto('/login', { replace: true });
}

// Carga la sesión verificada contra authz-service. Un 401 limpia la sesión
// local y redirige al login; el resto de errores (por ejemplo 403 de usuario
// inactivo o 503 de verificación) se propagan para que la pantalla los muestre.
export async function loadSessionOrRedirect(): Promise<CurrentUserResponse | null> {
	const user = await getCurrentUser();
	if (!user) {
		await restoreOrLogin();
		return null;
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
