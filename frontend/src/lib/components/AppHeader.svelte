<script lang="ts">
	import { goto } from '$app/navigation';
	import type { CurrentUserResponse } from '../api/client';
	import { clearLocalSession, signOut } from '../auth/oidc';
	import Avatar from './Avatar.svelte';

	let {
		session,
		current
	}: {
		session: CurrentUserResponse;
		current: 'perfil' | 'usuarios' | 'roles' | 'catalogos' | 'equipos';
	} = $props();

	let loggingOut = $state(false);

	const canManageUsers = $derived(Boolean(session.permisos?.includes('usuarios.gestionar')));
	const canManageRoles = $derived(Boolean(session.permisos?.includes('roles.gestionar')));
	const canManageCatalogs = $derived(Boolean(session.permisos?.includes('catalogos.gestionar')));
	const canViewEquipos = $derived(Boolean(session.permisos?.includes('equipos.ver')));

	async function handleLogout() {
		loggingOut = true;
		try {
			await signOut();
		} catch {
			await clearLocalSession();
			await goto('/login', { replace: true });
		}
	}
</script>

<header class="border-b border-slate-200 bg-white">
	<div class="mx-auto flex max-w-6xl flex-wrap items-center justify-between gap-4 px-6 py-4">
		<div class="flex flex-wrap items-center gap-4">
			<a href="/" class="text-sm font-semibold text-sky-700 hover:text-sky-900">← SCISIE</a>
			<nav aria-label="Navegación principal" class="flex flex-wrap items-center gap-2">
				<a
					href="/perfil"
					aria-current={current === 'perfil' ? 'page' : undefined}
					class="rounded-lg px-3 py-1.5 text-sm font-medium {current === 'perfil'
						? 'bg-sky-700 text-white'
						: 'text-slate-700 hover:bg-slate-100'}"
				>
					Mi perfil
				</a>
				{#if canManageUsers}
					<a
						href="/admin/usuarios"
						aria-current={current === 'usuarios' ? 'page' : undefined}
						class="rounded-lg px-3 py-1.5 text-sm font-medium {current === 'usuarios'
							? 'bg-sky-700 text-white'
							: 'text-slate-700 hover:bg-slate-100'}"
					>
						Usuarios
					</a>
				{/if}
				{#if canManageRoles}
					<a
						href="/admin/roles"
						aria-current={current === 'roles' ? 'page' : undefined}
						class="rounded-lg px-3 py-1.5 text-sm font-medium {current === 'roles'
							? 'bg-sky-700 text-white'
							: 'text-slate-700 hover:bg-slate-100'}"
					>
						Roles y permisos
					</a>
				{/if}
				{#if canViewEquipos}
					<a
						href="/equipos"
						aria-current={current === 'equipos' ? 'page' : undefined}
						class="rounded-lg px-3 py-1.5 text-sm font-medium {current === 'equipos'
							? 'bg-sky-700 text-white'
							: 'text-slate-700 hover:bg-slate-100'}"
					>
						Equipos
					</a>
				{/if}
				{#if canManageCatalogs}
					<a
						href="/catalogos"
						aria-current={current === 'catalogos' ? 'page' : undefined}
						class="rounded-lg px-3 py-1.5 text-sm font-medium {current === 'catalogos'
							? 'bg-sky-700 text-white'
							: 'text-slate-700 hover:bg-slate-100'}"
					>
						Catálogos
					</a>
				{/if}
			</nav>
		</div>

		<div class="flex flex-wrap items-center gap-3">
			<Avatar avatar={session.avatar} own name={session.nombre} size="sm" />
			<div class="text-right">
				<p class="text-sm font-medium text-slate-900">{session.nombre || 'Usuario'}</p>
				<p class="text-xs text-slate-500">{session.email}</p>
			</div>
			<button
				type="button"
				onclick={handleLogout}
				disabled={loggingOut}
				class="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-sm font-medium text-slate-800 transition hover:bg-slate-50 disabled:cursor-not-allowed disabled:opacity-60"
			>
				{loggingOut ? 'Cerrando sesión…' : 'Cerrar sesión'}
			</button>
		</div>
	</div>
</header>
