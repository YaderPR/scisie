<script lang="ts">
	import { onDestroy, onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { completeSignIn, getCurrentUser } from '../../lib/auth/oidc';
	import {
		RauthyLoginError,
		prepareLogin,
		submitLogin,
		type PreparedLogin
	} from '../../lib/auth/rauthy-login';
	import { sessionStore } from '../../lib/auth/session.svelte';
	import FormField from '../../lib/components/domain/FormField.svelte';
	import Brand from '../../lib/components/layout/Brand.svelte';
	import Alert from '../../lib/components/ui/Alert.svelte';
	import Button from '../../lib/components/ui/Button.svelte';
	import Card from '../../lib/components/ui/Card.svelte';
	import Input from '../../lib/components/ui/Input.svelte';
	import PasswordInput from '../../lib/components/ui/PasswordInput.svelte';
	import Spinner from '../../lib/components/ui/Spinner.svelte';
	import { consumeReturnTo } from '../../lib/auth/return-to';

	let email = $state('');
	let password = $state('');
	let login = $state<PreparedLogin | null>(null);
	let preparing = $state(true);
	let submitting = $state(false);
	let redirecting = $state(false);
	let errorMessage = $state(
		page.url.searchParams.has('error')
			? 'No se pudo completar el inicio de sesión. Inténtalo de nuevo.'
			: ''
	);
	let emailError = $state('');
	let passwordError = $state('');

	let controller: AbortController | null = null;

	const busy = $derived(preparing || submitting || redirecting);

	function navigate(url: string, replace: boolean) {
		redirecting = true;
		if (replace) {
			window.location.replace(url);
		} else {
			window.location.assign(url);
		}
	}

	async function enterApp() {
		sessionStore.clear();
		await goto('/', { replace: true });
	}

	async function prepare() {
		preparing = true;
		errorMessage = '';
		try {
			const result = await prepareLogin();
			if (result.kind === 'restored') {
				await enterApp();
				return;
			}
			if (result.kind === 'redirect') {
				navigate(result.url, true);
				return;
			}
			login = result.login;
		} catch (error) {
			login = null;
			errorMessage =
				error instanceof RauthyLoginError
					? error.message
					: 'No se pudo preparar el inicio de sesión. Inténtalo de nuevo.';
		} finally {
			preparing = false;
		}
	}

	onMount(() => {
		void (async () => {
			try {
				const user = await getCurrentUser();
				if (user) {
					await goto(consumeReturnTo() ?? '/', { replace: true });
					return;
				}
			} catch {
				// Si no se puede consultar la sesión local, se muestra el formulario.
			}
			await prepare();
		})();
	});

	onDestroy(() => {
		controller?.abort();
		password = '';
	});

	async function handleSubmit(event: SubmitEvent) {
		event.preventDefault();
		if (busy || !login) return;

		emailError = '';
		passwordError = '';
		errorMessage = '';

		const trimmedEmail = email.trim();
		if (!trimmedEmail) {
			emailError = 'Introduce tu correo electrónico.';
		}
		if (!password) {
			passwordError = 'Introduce tu contraseña.';
		}
		if (emailError || passwordError) return;

		const currentLogin = login;
		submitting = true;
		controller = new AbortController();
		try {
			const result = await submitLogin(
				currentLogin,
				{ email: trimmedEmail, password },
				controller.signal
			);
			password = '';
			if (result.kind === 'redirect') {
				navigate(result.url, false);
				return;
			}
			// El código emitido por Rauthy se canjea aquí mismo: la URL del
			// callback nunca llega a mostrarse como página intermedia.
			try {
				await completeSignIn(result.location);
			} catch {
				errorMessage = 'No se pudo completar el inicio de sesión. Inténtalo de nuevo.';
				login = null;
				return;
			}
			await enterApp();
		} catch (error) {
			if (error instanceof DOMException && error.name === 'AbortError') return;
			if (error instanceof RauthyLoginError) {
				errorMessage = error.message;
				if (
					error.code === 'invalid_credentials' ||
					error.code === 'password_expired' ||
					error.code === 'session_expired' ||
					error.code === 'rate_limited'
				) {
					password = '';
				}
				if (error.code === 'session_expired') {
					// La sesión Init de Rauthy venció o el CSRF ya no es válido: se
					// renueva la preparación sin borrar el mensaje de error.
					preparing = true;
					try {
						const prepared = await prepareLogin();
						if (prepared.kind === 'restored') {
							await enterApp();
							return;
						}
						if (prepared.kind === 'redirect') {
							navigate(prepared.url, true);
							return;
						}
						login = prepared.login;
					} catch {
						login = null;
					} finally {
						preparing = false;
					}
				}
			} else {
				errorMessage = 'No se pudo iniciar sesión. Inténtalo de nuevo.';
			}
		} finally {
			controller = null;
			submitting = false;
		}
	}

	function handleEmailInput() {
		emailError = '';
	}

	function handlePasswordInput() {
		passwordError = '';
	}
</script>

<svelte:head>
	<title>Iniciar sesión — SCISIE</title>
</svelte:head>

<main class="flex min-h-screen items-center justify-center bg-surface-muted p-6">
	<div class="w-full max-w-md">
		<div class="flex flex-col items-center text-center">
			<Brand size="lg" />
			<h1 class="mt-5 text-2xl font-bold text-foreground">Iniciar sesión</h1>
			<p class="mt-2 text-sm text-muted-foreground">
				Accede con tu cuenta para gestionar el inventario de equipos informáticos.
			</p>
		</div>

		<Card padding="lg" class="mt-6">
			{#if preparing}
				<div class="flex items-center justify-center gap-2 py-6 text-sm text-muted-foreground">
					<Spinner size="sm" label="Preparando el inicio de sesión" />
					Preparando el inicio de sesión…
				</div>
			{:else if login}
				{#if errorMessage}
					<Alert variant="danger" class="mb-4">{errorMessage}</Alert>
				{/if}

				<form onsubmit={handleSubmit} novalidate>
					<div class="space-y-4">
						<FormField
							label="Correo electrónico"
							htmlFor="login-email"
							error={emailError}
							required
						>
							<Input
								inputId="login-email"
								name="email"
								type="email"
								autocomplete="username"
								placeholder="nombre@universidad.edu"
								bind:value={email}
								disabled={busy}
								invalid={Boolean(emailError)}
								oninput={handleEmailInput}
							/>
						</FormField>

						<FormField label="Contraseña" htmlFor="login-password" error={passwordError} required>
							<PasswordInput
								inputId="login-password"
								name="password"
								bind:value={password}
								disabled={busy}
								invalid={Boolean(passwordError)}
								oninput={handlePasswordInput}
							/>
						</FormField>
					</div>

					<Button type="submit" class="mt-5 w-full" loading={submitting} disabled={busy}>
						Iniciar sesión
					</Button>
				</form>

				<div class="mt-6 border-t border-border pt-4">
					<p class="text-xs text-muted-foreground">
						¿Necesitas verificación en dos pasos, passkey o recuperar tu contraseña?
					</p>
					<Button variant="outline" class="mt-2 w-full" href={login.hostedUrl}>
						Continuar en el acceso seguro
					</Button>
				</div>
			{:else}
				{#if errorMessage}
					<Alert variant="danger">{errorMessage}</Alert>
				{/if}
				<Button class="mt-4 w-full" onclick={prepare} disabled={preparing}>Reintentar</Button>
			{/if}
		</Card>

		<p class="mt-6 text-center text-xs text-muted-foreground">
			Tu contraseña solo se envía para autenticarte y no se almacena en la aplicación.
		</p>
	</div>
</main>
