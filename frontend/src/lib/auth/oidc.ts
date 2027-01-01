import {
	InMemoryWebStorage,
	OidcClient,
	UserManager,
	WebStorageStateStore,
	type User,
	type UserManagerSettings
} from 'oidc-client-ts';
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

// Todos los endpoints del IdP se consumen por el proxy same-origin `/auth/v1`:
// el navegador nunca llama directamente a Rauthy ni ve su URL en la red.
// El `issuer` se mantiene igual porque es el valor que validan los tokens.
function proxied(path: string): string {
	return `${appOrigin()}/auth/v1${path}`;
}

const oidcSettings: UserManagerSettings = {
	authority: issuer,
	metadata: {
		issuer,
		authorization_endpoint: proxied('/oidc/authorize'),
		token_endpoint: proxied('/oidc/token'),
		end_session_endpoint: proxied('/oidc/logout'),
		jwks_uri: proxied('/oidc/certs'),
		userinfo_endpoint: proxied('/oidc/userinfo'),
		revocation_endpoint: proxied('/oidc/token/revoke')
	},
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
// propio llama a la API JSON de Rauthy y canjea el código en la misma página
// cuando ya está emitido. El canje lo sigue haciendo `userManager`.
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

export interface AuthorizeRequestOptions {
	/** Parámetro OIDC extra, por ejemplo `prompt: 'none'` para restaurar sin salir de la SPA. */
	prompt?: string;
}

export async function createAuthorizeRequest(
	options: AuthorizeRequestOptions = {}
): Promise<AuthorizeRequest> {
	const request = await protocolClient.createSigninRequest(
		options.prompt ? { prompt: options.prompt } : {}
	);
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

export async function completeSignIn(callbackUrl?: string): Promise<User> {
	const user = await userManager.signinRedirectCallback(callbackUrl);
	markSessionActive();
	return user;
}

export async function clearLocalSession(): Promise<void> {
	clearSessionHint();
	await userManager.removeUser();
}

// Cierre de sesión sin salir de la SPA: se llama al endpoint de end-session a
// través del proxy same-origin (el navegador lo trata como una petición más),
// Rauthy limpia su cookie y responde con una redirección que no se sigue. Si
// la petición falla por red, se recurre a la navegación de nivel superior.
export async function signOut(): Promise<void> {
	clearSessionHint();
	const user = await userManager.getUser();
	const url = new URL(proxied('/oidc/logout'));
	if (user?.id_token) url.searchParams.set('id_token_hint', user.id_token);
	url.searchParams.set('post_logout_redirect_uri', `${appOrigin()}/login`);
	clearReturnTo();
	try {
		const response = await fetch(url, {
			method: 'GET',
			credentials: 'same-origin',
			redirect: 'manual',
			cache: 'no-store'
		});
		if (response.type !== 'opaqueredirect' && response.status !== 0 && !response.ok) {
			throw new Error(`end-session respondió ${response.status}`);
		}
		await userManager.removeUser();
	} catch (error) {
		try {
			await userManager.signoutRedirect();
		} catch {
			await userManager.removeUser();
			throw error;
		}
	}
}

export { clearSessionHint };
