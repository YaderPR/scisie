import {
	InMemoryWebStorage,
	OidcClient,
	UserManager,
	WebStorageStateStore,
	type User,
	type UserManagerSettings
} from 'oidc-client-ts';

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

const oidcSettings: UserManagerSettings = {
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
};

export const userManager = new UserManager(oidcSettings);

// Cliente de protocolo con la misma configuración (y por tanto el mismo
// `stateStore`) para crear la solicitud de autorización sin navegar: el login
// propio llama a la API JSON de Rauthy y solo navega al callback cuando el
// código ya está emitido. El canje lo sigue haciendo `userManager`.
const protocolClient = new OidcClient(oidcSettings);

export interface AuthorizeParams {
	clientId: string;
	redirectUri: string;
	scopes: string[];
	state: string | null;
	nonce: string | null;
	codeChallenge: string | null;
	codeChallengeMethod: 'S256' | 'plain' | null;
}

export interface AuthorizeRequest {
	/** URL de autorización en el mismo origen a través del proxy `/auth/v1`. */
	hostedUrl: string;
	params: AuthorizeParams;
}

export async function createAuthorizeRequest(): Promise<AuthorizeRequest> {
	const request = await protocolClient.createSigninRequest({});
	const upstream = new URL(request.url);
	const search = upstream.searchParams;
	const clientParam = search.get('client_id');
	const redirectUri = search.get('redirect_uri');
	if (!clientParam || !redirectUri) {
		throw new Error('La respuesta de descubrimiento de Rauthy está incompleta.');
	}
	const method = search.get('code_challenge_method');
	return {
		hostedUrl: `/auth/v1/oidc/authorize?${search.toString()}`,
		params: {
			clientId: clientParam,
			redirectUri,
			scopes: (search.get('scope') ?? 'openid profile email').split(/\s+/).filter(Boolean),
			state: search.get('state'),
			nonce: search.get('nonce'),
			codeChallenge: search.get('code_challenge'),
			codeChallengeMethod: method === 'S256' || method === 'plain' ? method : null
		}
	};
}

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
	try {
		await userManager.signoutRedirect();
	} catch (error) {
		await userManager.removeUser();
		throw error;
	}
}

export { clearSessionHint };
