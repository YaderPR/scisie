import { InMemoryWebStorage, UserManager, WebStorageStateStore, type User } from 'oidc-client-ts';
import { clearReturnTo } from './return-to';

const issuer = (import.meta.env.VITE_OIDC_ISSUER?.trim() || 'http://localhost:8100/auth/v1/').replace(
	/\/?$/,
	'/'
);
const clientId = import.meta.env.VITE_OIDC_CLIENT_ID?.trim() || 'scisie-frontend';

// Marca de sesión en sessionStorage: solo indica que este tab inició sesión y
// permite intentar la restauración con prompt=none tras recargar. No es un
// token ni contiene identidad.
const SESSION_HINT_KEY = 'scisie.auth.session';
const memoryStore = new InMemoryWebStorage();
const browserSessionStorage = typeof window !== 'undefined' ? window.sessionStorage : memoryStore;

function appOrigin(): string {
	return typeof window !== 'undefined' ? window.location.origin : 'http://localhost:5173';
}

export const userManager = new UserManager({
	authority: issuer,
	client_id: clientId,
	redirect_uri: `${appOrigin()}/auth/callback`,
	post_logout_redirect_uri: `${appOrigin()}/login`,
	response_type: 'code',
	scope: 'openid profile email',
	loadUserInfo: false,
	automaticSilentRenew: false,
	monitorSession: false,
	disablePKCE: false,
	// El usuario (tokens y perfil) vive solo en memoria. El estado transitorio
	// de PKCE/state/nonce se guarda en sessionStorage por oidc-client-ts.
	userStore: new WebStorageStateStore({ store: memoryStore }),
	stateStore: new WebStorageStateStore({ store: browserSessionStorage })
});

export async function getCurrentUser(): Promise<User | null> {
	const user = await userManager.getUser();
	return user && !user.expired ? user : null;
}

export async function getAccessToken(): Promise<string | null> {
	const user = await getCurrentUser();
	return user?.access_token ?? null;
}

export function hasSessionHint(): boolean {
	return typeof window !== 'undefined' && window.sessionStorage.getItem(SESSION_HINT_KEY) === '1';
}

function markSessionActive(): void {
	if (typeof window !== 'undefined') {
		window.sessionStorage.setItem(SESSION_HINT_KEY, '1');
	}
}

function clearSessionHint(): void {
	if (typeof window !== 'undefined') {
		window.sessionStorage.removeItem(SESSION_HINT_KEY);
	}
}

export async function signIn(): Promise<void> {
	await userManager.signinRedirect();
}

// Restauración tras recargar la SPA: navegación de nivel superior con
// prompt=none. Si la sesión de Rauthy sigue activa, vuelve con un código nuevo;
// si no, Rauthy responde login_required y el callback redirige a /login.
export async function restoreSession(): Promise<void> {
	await userManager.signinRedirect({ prompt: 'none' });
}

export async function completeSignIn(): Promise<User> {
	const user = await userManager.signinRedirectCallback();
	markSessionActive();
	return user;
}

export async function clearLocalSession(): Promise<void> {
	clearSessionHint();
	await userManager.removeUser();
}

export async function signOut(): Promise<void> {
	clearSessionHint();
	clearReturnTo();
	try {
		await userManager.signoutRedirect();
	} catch (error) {
		await userManager.removeUser();
		throw error;
	}
}

export { clearSessionHint };
