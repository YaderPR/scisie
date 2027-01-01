/**
 * Ruta interna pretendida antes de un flujo OIDC.
 *
 * Cuando el usuario abre o recarga una ruta protegida (por ejemplo
 * `/equipos/<id>`), el layout del shell guarda aquí el destino antes de
 * redirigir a Rauthy. El callback consume la ruta tras completar el inicio de
 * sesión, de modo que la recarga profunda no pierda el destino.
 *
 * Solo se guarda una ruta relativa del mismo origen: nunca una URL absoluta ni
 * una ruta de autenticación, para evitar redirecciones abiertas y bucles.
 */
const RETURN_TO_KEY = 'scisie.auth.returnTo';
const AUTH_PATHS = ['/login', '/auth'];

function isAuthPath(pathname: string): boolean {
	return AUTH_PATHS.some((prefix) => pathname === prefix || pathname.startsWith(`${prefix}/`));
}

export function sanitizeReturnTo(raw: string | null | undefined): string | null {
	if (typeof raw !== 'string' || typeof window === 'undefined') return null;
	const candidate = raw.trim();
	if (!candidate.startsWith('/') || candidate.startsWith('//') || candidate.includes('\\')) {
		return null;
	}
	if (/[\u0000-\u001f\u007f]/.test(candidate)) return null;
	try {
		const url = new URL(candidate, window.location.origin);
		if (url.origin !== window.location.origin) return null;
		if (isAuthPath(url.pathname)) return null;
		return `${url.pathname}${url.search}${url.hash}`;
	} catch {
		return null;
	}
}

export function saveReturnTo(path: string): void {
	if (typeof window === 'undefined') return;
	const safe = sanitizeReturnTo(path);
	if (!safe) return;
	try {
		window.sessionStorage.setItem(RETURN_TO_KEY, safe);
	} catch {
		// Si el navegador bloquea el almacenamiento, se pierde el destino pero
		// el inicio de sesión sigue funcionando.
	}
}

export function rememberCurrentLocation(): void {
	if (typeof window === 'undefined') return;
	saveReturnTo(`${window.location.pathname}${window.location.search}${window.location.hash}`);
}

export function consumeReturnTo(): string | null {
	if (typeof window === 'undefined') return null;
	let stored: string | null = null;
	try {
		stored = window.sessionStorage.getItem(RETURN_TO_KEY);
		window.sessionStorage.removeItem(RETURN_TO_KEY);
	} catch {
		return null;
	}
	return sanitizeReturnTo(stored);
}

export function clearReturnTo(): void {
	if (typeof window === 'undefined') return;
	try {
		window.sessionStorage.removeItem(RETURN_TO_KEY);
	} catch {
		// Nada que limpiar si el almacenamiento está bloqueado.
	}
}
