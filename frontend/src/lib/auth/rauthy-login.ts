import { completeSignIn, createAuthorizeRequest, type AuthorizeParams } from './oidc';
import { solvePow } from './pow';

/**
 * Cliente del login propio contra la API JSON de Rauthy (0.38.5).
 *
 * Flujo (Authorization Code + PKCE se mantiene en `oidc.ts`):
 * 1. `prepareLogin()` crea la solicitud OIDC con PKCE/state/nonce y hace un GET
 *    al HTML de autorización a través del proxy same-origin `/auth/v1`. Ese GET
 *    crea o reutiliza la sesión `Init` de Rauthy y devuelve el token CSRF en
 *    `<template id="tpl_csrf_token">`. Si la sesión de Rauthy ya está
 *    autenticada, requiere consentimiento o hay un MFA pendiente, el HTML trae
 *    otra acción y se delega en la página hospedada.
 * 2. `submitLogin()` pide un reto PoW (`POST /auth/v1/pow`), lo resuelve en un
 *    Web Worker y envía correo, contraseña y PoW a
 *    `POST /auth/v1/oidc/authorize` con la cookie de sesión y `x-csrf-token`.
 *    Si Rauthy responde 202, la SPA canjea el código con el `Location` sin
 *    salir de la página (el callback OIDC es interno); si el usuario necesita
 *    MFA, actualizar datos, aceptar ToS o consentimiento, se navega a la página
 *    hospedada con la misma solicitud.
 * 3. `trySilentRestore()` repite el mismo intercambio con `prompt=none` para
 *    recuperar la sesión tras recargar sin navegar a ninguna página intermedia.
 */

const AUTHORIZE_PATH = '/auth/v1/oidc/authorize';
const REFRESH_PATH = '/auth/v1/oidc/authorize/refresh';
const POW_PATH = '/auth/v1/pow';

const NETWORK_MESSAGE =
	'No se pudo contactar con el servicio de autenticación. Comprueba tu conexión e inténtalo de nuevo.';
const GENERIC_MESSAGE = 'No se pudo iniciar sesión. Inténtalo de nuevo.';
const SESSION_EXPIRED_MESSAGE = 'La sesión de inicio expiró. Inténtalo de nuevo.';
const PREPARE_MESSAGE =
	'No se pudo preparar el inicio de sesión. Inténtalo de nuevo; si el problema persiste, avisa al administrador.';

export type LoginErrorCode =
	| 'network'
	| 'rate_limited'
	| 'service_unavailable'
	| 'invalid_credentials'
	| 'password_required'
	| 'session_expired'
	| 'password_expired'
	| 'forbidden'
	| 'mfa_not_configured'
	| 'unexpected';

export class RauthyLoginError extends Error {
	readonly code: LoginErrorCode;
	readonly retryAt?: Date;

	constructor(code: LoginErrorCode, message: string, retryAt?: Date) {
		super(message);
		this.name = 'RauthyLoginError';
		this.code = code;
		this.retryAt = retryAt;
	}
}

export interface PreparedLogin {
	/** URL same-origin de la página hospedada de Rauthy para el fallback. */
	hostedUrl: string;
	csrfToken: string;
	params: AuthorizeParams;
}

export type PrepareLoginResult =
	| { kind: 'form'; login: PreparedLogin }
	| { kind: 'restored' }
	| { kind: 'redirect'; url: string };

export interface LoginCredentials {
	email: string;
	password: string;
}

export type LoginResult =
	| { kind: 'code'; location: string }
	| { kind: 'redirect'; url: string; reason: 'mfa' | 'update' | 'tos' | 'consent' };

interface RauthyErrorBody {
	error?: string;
	message?: string;
}

function readTemplate(html: string, id: string): string | null {
	const pattern = new RegExp(`<template\\s+id=["']${id}["']>([\\s\\S]*?)</template>`);
	const match = pattern.exec(html);
	return match ? match[1].trim() : null;
}

function isAbortError(error: unknown): boolean {
	return (
		(typeof DOMException !== 'undefined' &&
			error instanceof DOMException &&
			error.name === 'AbortError') ||
		(typeof error === 'object' && error !== null && (error as { name?: string }).name === 'AbortError')
	);
}

async function readErrorBody(response: Response): Promise<RauthyErrorBody> {
	let text = '';
	try {
		text = await response.text();
	} catch {
		return {};
	}
	if (!text) return {};
	try {
		const parsed: unknown = JSON.parse(text);
		return typeof parsed === 'object' && parsed !== null ? (parsed as RauthyErrorBody) : {};
	} catch {
		return {};
	}
}

function formatRetryTime(date: Date): string {
	const now = new Date();
	const sameDay = date.toDateString() === now.toDateString();
	const options: Intl.DateTimeFormatOptions = sameDay
		? { timeStyle: 'medium' }
		: { dateStyle: 'short', timeStyle: 'medium' };
	try {
		return new Intl.DateTimeFormat('es', options).format(date);
	} catch {
		return date.toLocaleString();
	}
}

function retryAtFromHeaders(headers: Headers): Date | undefined {
	const raw = headers.get('x-retry-not-before');
	if (!raw) return undefined;
	const seconds = Number.parseInt(raw, 10);
	if (!Number.isFinite(seconds) || seconds <= 0) return undefined;
	return new Date(seconds * 1000);
}

function rateLimitError(headers: Headers): RauthyLoginError {
	const retryAt = retryAtFromHeaders(headers);
	const message = retryAt
		? `Demasiados intentos. Vuelve a intentarlo a las ${formatRetryTime(retryAt)}.`
		: 'Demasiados intentos. Espera unos minutos antes de volver a intentarlo.';
	return new RauthyLoginError('rate_limited', message, retryAt);
}

function serviceUnavailableError(headers: Headers): RauthyLoginError {
	const retryAt = retryAtFromHeaders(headers);
	const message = retryAt
		? `El servicio de autenticación está ocupado. Vuelve a intentarlo a las ${formatRetryTime(retryAt)}.`
		: 'El servicio de autenticación está ocupado. Inténtalo de nuevo en unos segundos.';
	return new RauthyLoginError('service_unavailable', message, retryAt);
}

function sessionExpiredError(): RauthyLoginError {
	return new RauthyLoginError('session_expired', SESSION_EXPIRED_MESSAGE);
}

/**
 * Prepara el formulario: crea la solicitud OIDC (PKCE/state/nonce) y obtiene
 * la sesión `Init` y el token CSRF desde el HTML de autorización.
 */
export async function prepareLogin(): Promise<PrepareLoginResult> {
	let request;
	try {
		request = await createAuthorizeRequest();
	} catch {
		throw new RauthyLoginError('network', NETWORK_MESSAGE);
	}

	let response: Response;
	try {
		response = await fetch(request.hostedUrl, {
			method: 'GET',
			credentials: 'same-origin',
			headers: { Accept: 'text/html' },
			cache: 'no-store'
		});
	} catch {
		throw new RauthyLoginError('network', NETWORK_MESSAGE);
	}

	if (response.status === 429) throw rateLimitError(response.headers);
	if (response.status === 503) throw serviceUnavailableError(response.headers);
	if (!response.ok) {
		if (response.status >= 500) throw new RauthyLoginError('network', NETWORK_MESSAGE);
		// 4xx del authorize: la solicitud OIDC misma es inválida (cliente,
		// redirect_uri u origen no registrados). Es un error de configuración, no
		// algo que la página hospedada pueda resolver, así que se muestra en la
		// SPA con opción de reintentar en lugar de salir de ella.
		throw new RauthyLoginError('unexpected', PREPARE_MESSAGE);
	}

	const html = await response.text();
	const csrfToken = readTemplate(html, 'tpl_csrf_token');
	const loginAction = readTemplate(html, 'tpl_login_action');

	// Un HTML de autorización válido siempre trae el CSRF y la acción. Si falta
	// alguno, la respuesta no es la esperada (p. ej. un error redirigido al
	// callback): se informa en la SPA en vez de navegar a una página ajena.
	if (!csrfToken || csrfToken.includes('<') || !loginAction) {
		throw new RauthyLoginError('unexpected', PREPARE_MESSAGE);
	}

	if (loginAction === 'Refresh') {
		// Ya hay una sesión activa en Rauthy (la cookie sigue viva aunque se
		// abriera /login): se emite un código por la API JSON y se canjea sin
		// salir de la SPA, sin pasar por la página hospedada ni por el callback.
		const location = await exchangeRefresh(request.params, csrfToken);
		if (!location) {
			discardStoredState(request.params);
			throw new RauthyLoginError('unexpected', PREPARE_MESSAGE);
		}
		try {
			await completeSignIn(location);
		} catch {
			discardStoredState(request.params);
			throw new RauthyLoginError('unexpected', PREPARE_MESSAGE);
		}
		return { kind: 'restored' };
	}

	if (loginAction !== 'None') {
		// MFA pendiente (`MfaLogin <email>`) o consentimiento: es la única
		// salida explícita a la página hospedada del IdP.
		return { kind: 'redirect', url: request.hostedUrl };
	}

	return {
		kind: 'form',
		login: { hostedUrl: request.hostedUrl, csrfToken, params: request.params }
	};
}

// El estado de PKCE/state vive en sessionStorage con prefijo `oidc.` (lo
// gestiona oidc-client-ts). Si un intento silencioso no se completa, se borra
// la entrada para no dejar basura en la pestaña.
function discardStoredState(params: AuthorizeParams): void {
	if (typeof window === 'undefined' || !params.state) return;
	window.sessionStorage.removeItem(`oidc.${params.state}`);
}

function buildRefreshPayload(params: AuthorizeParams): Record<string, unknown> {
	const payload: Record<string, unknown> = {
		client_id: params.clientId,
		redirect_uri: params.redirectUri,
		scopes: params.scopes
	};
	if (params.state) payload.state = params.state;
	if (params.nonce) payload.nonce = params.nonce;
	if (params.codeChallenge) {
		payload.code_challenge = params.codeChallenge;
		payload.code_challenge_method = params.codeChallengeMethod;
	}
	return payload;
}

// Pide a Rauthy un código nuevo reutilizando su sesión activa (cookie) y
// valida el `Location` devuelto: devuelve la URL del callback interno si la
// respuesta es 202 y null en cualquier otro caso.
async function exchangeRefresh(
	params: AuthorizeParams,
	csrfToken: string
): Promise<string | null> {
	let response: Response;
	try {
		response = await fetch(REFRESH_PATH, {
			method: 'POST',
			credentials: 'same-origin',
			headers: {
				'Content-Type': 'application/json',
				Accept: 'application/json',
				'x-csrf-token': csrfToken
			},
			body: JSON.stringify(buildRefreshPayload(params)),
			redirect: 'manual',
			cache: 'no-store'
		});
	} catch {
		return null;
	}
	if (response.status !== 202) return null;
	const location = response.headers.get('location');
	if (!location) return null;
	try {
		return validateCallbackLocation(location, params.redirectUri);
	} catch {
		return null;
	}
}

/**
 * Intenta recuperar la sesión tras recargar sin salir de la aplicación:
 * `GET authorize?prompt=none` por el proxy same-origin, o se obtiene un código
 * reutilizando la cookie de Rauthy, y se canjea internamente. Si no hay sesión
 * en el IdP devuelve `false` (el layout redirige a `/login`).
 */
export async function trySilentRestore(): Promise<boolean> {
	let request;
	try {
		request = await createAuthorizeRequest({ prompt: 'none' });
	} catch {
		return false;
	}

	let response: Response;
	try {
		response = await fetch(request.hostedUrl, {
			method: 'GET',
			credentials: 'same-origin',
			headers: { Accept: 'text/html' },
			cache: 'no-store',
			redirect: 'manual'
		});
	} catch {
		discardStoredState(request.params);
		return false;
	}

	// Sin sesión en Rauthy, prompt=none responde una redirección al callback
	// con `error=login_required`; con `redirect: manual` el navegador la
	// convierte en una respuesta opaca (status 0). No se navega a ella.
	if (response.type === 'opaqueredirect' || response.status === 0 || !response.ok) {
		discardStoredState(request.params);
		return false;
	}

	let html: string;
	try {
		html = await response.text();
	} catch {
		discardStoredState(request.params);
		return false;
	}
	const csrfToken = readTemplate(html, 'tpl_csrf_token');
	const loginAction = readTemplate(html, 'tpl_login_action');
	if (!csrfToken || csrfToken.includes('<') || loginAction !== 'Refresh') {
		discardStoredState(request.params);
		return false;
	}

	const location = await exchangeRefresh(request.params, csrfToken);
	if (!location) {
		discardStoredState(request.params);
		return false;
	}
	try {
		await completeSignIn(location);
		return true;
	} catch {
		discardStoredState(request.params);
		return false;
	}
}

async function fetchPowChallenge(csrfToken: string, signal?: AbortSignal): Promise<string> {
	let response: Response;
	try {
		response = await fetch(POW_PATH, {
			method: 'POST',
			credentials: 'same-origin',
			headers: { Accept: 'text/plain', 'x-csrf-token': csrfToken },
			cache: 'no-store',
			signal
		});
	} catch (error) {
		if (isAbortError(error)) throw error;
		throw new RauthyLoginError('network', NETWORK_MESSAGE);
	}

	if (response.status === 429) throw rateLimitError(response.headers);
	if (response.status === 503) throw serviceUnavailableError(response.headers);
	if (response.status === 401 || response.status === 403) throw sessionExpiredError();
	if (!response.ok) throw new RauthyLoginError('unexpected', GENERIC_MESSAGE);

	const challenge = (await response.text()).trim();
	if (!challenge) throw new RauthyLoginError('unexpected', GENERIC_MESSAGE);
	return challenge;
}

function buildAuthorizePayload(
	login: PreparedLogin,
	credentials: LoginCredentials,
	pow: string
): Record<string, unknown> {
	const { params } = login;
	const payload: Record<string, unknown> = {
		email: credentials.email,
		password: credentials.password,
		pow,
		client_id: params.clientId,
		redirect_uri: params.redirectUri,
		scopes: params.scopes
	};
	if (params.state) payload.state = params.state;
	if (params.nonce) payload.nonce = params.nonce;
	if (params.codeChallenge) payload.code_challenge = params.codeChallenge;
	if (params.codeChallengeMethod) payload.code_challenge_method = params.codeChallengeMethod;
	return payload;
}

function validateCallbackLocation(location: string, redirectUri: string): string {
	const expected = new URL(redirectUri);
	const target = new URL(location, expected);
	if (target.origin !== expected.origin || target.pathname !== expected.pathname) {
		throw new RauthyLoginError('unexpected', GENERIC_MESSAGE);
	}
	return target.toString();
}

/**
 * Envía las credenciales a Rauthy. Devuelve `{ kind: 'code' }` con la URL del
 * callback cuando Rauthy emitió el código, o `{ kind: 'redirect' }` cuando hay
 * que continuar en la página hospedada (MFA, actualización de datos, ToS o
 * consentimiento).
 */
export async function submitLogin(
	login: PreparedLogin,
	credentials: LoginCredentials,
	signal?: AbortSignal
): Promise<LoginResult> {
	const challenge = await fetchPowChallenge(login.csrfToken, signal);
	let pow: string;
	try {
		pow = await solvePow(challenge, signal);
	} catch (error) {
		if (isAbortError(error)) throw error;
		throw new RauthyLoginError('unexpected', GENERIC_MESSAGE);
	}

	let response: Response;
	try {
		response = await fetch(AUTHORIZE_PATH, {
			method: 'POST',
			credentials: 'same-origin',
			headers: {
				'Content-Type': 'application/json',
				Accept: 'application/json',
				'x-csrf-token': login.csrfToken
			},
			body: JSON.stringify(buildAuthorizePayload(login, credentials, pow)),
			redirect: 'manual',
			cache: 'no-store',
			signal
		});
	} catch (error) {
		if (isAbortError(error)) throw error;
		throw new RauthyLoginError('network', NETWORK_MESSAGE);
	}

	if (response.status === 202) {
		const location = response.headers.get('location');
		if (!location) throw new RauthyLoginError('unexpected', GENERIC_MESSAGE);
		return { kind: 'code', location: validateCallbackLocation(location, login.params.redirectUri) };
	}
	if (response.status === 200) {
		return { kind: 'redirect', url: login.hostedUrl, reason: 'mfa' };
	}
	if (response.status === 205) {
		return { kind: 'redirect', url: login.hostedUrl, reason: 'update' };
	}
	if (response.status === 206) {
		return { kind: 'redirect', url: login.hostedUrl, reason: 'tos' };
	}
	if (response.status === 400) {
		const body = await readErrorBody(response);
		if (body.error === 'consent_required') {
			return { kind: 'redirect', url: login.hostedUrl, reason: 'consent' };
		}
		if (body.error === 'PasswordRequired') {
			throw new RauthyLoginError(
				'password_required',
				'Esta cuenta no usa contraseña para iniciar sesión. Usa la opción de acceso seguro con tu passkey u otro método configurado.'
			);
		}
		if (body.error === 'InvalidCredentials') {
			throw new RauthyLoginError(
				'invalid_credentials',
				'Correo electrónico o contraseña incorrectos.'
			);
		}
		throw new RauthyLoginError('unexpected', GENERIC_MESSAGE);
	}
	if (response.status === 401) throw sessionExpiredError();
	if (response.status === 403) {
		const body = await readErrorBody(response);
		if (body.error === 'PasswordRefresh') {
			throw new RauthyLoginError(
				'password_expired',
				'Tu contraseña ha caducado. Cámbiala desde la gestión de tu cuenta y vuelve a intentarlo.'
			);
		}
		throw new RauthyLoginError(
			'forbidden',
			'Tu cuenta no tiene permitido el acceso a esta aplicación.'
		);
	}
	if (response.status === 406) {
		throw new RauthyLoginError(
			'mfa_not_configured',
			'Esta aplicación exige verificación en dos pasos y tu cuenta no la tiene configurada. Configúrala desde la gestión de tu cuenta antes de continuar.'
		);
	}
	if (response.status === 429) throw rateLimitError(response.headers);
	if (response.status === 503) throw serviceUnavailableError(response.headers);
	throw new RauthyLoginError('unexpected', GENERIC_MESSAGE);
}
