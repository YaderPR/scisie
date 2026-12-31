<script lang="ts">
	import { goto } from '$app/navigation';
	import { clearLocalSession, signOut } from '../../auth/oidc';
	import { sessionStore } from '../../auth/session.svelte';
	import type { CurrentUserResponse } from '../../api/client';
	import Avatar from '../Avatar.svelte';
	import DropdownMenu, { type MenuItem } from '../ui/DropdownMenu.svelte';
	import Icon from '../icons/Icon.svelte';

	let { session }: { session: CurrentUserResponse } = $props();

	let signingOut = $state(false);

	const items: MenuItem[] = [
		{
			id: 'perfil',
			label: 'Mi perfil',
			icon: 'user',
			onselect: () => {
				void goto('/perfil');
			}
		},
		{
			id: 'salir',
			label: 'Cerrar sesión',
			icon: 'log-out',
			separatorBefore: true,
			onselect: () => {
				void handleLogout();
			}
		}
	];

	async function handleLogout() {
		if (signingOut) return;
		signingOut = true;
		try {
			await signOut();
		} catch {
			await clearLocalSession();
		}
		sessionStore.clear();
		await goto('/login', { replace: true });
	}
</script>

<DropdownMenu {items} label="Menú de usuario" class="rounded-xl px-2 py-1.5 hover:bg-surface-muted">
	<span class="flex items-center gap-2">
		<Avatar avatar={session.avatar} own name={session.nombre || ''} size="sm" />
		<span class="hidden text-left sm:block">
			<span class="block text-sm font-medium text-foreground">
				{session.nombre || 'Usuario'}
			</span>
			<span class="block max-w-40 truncate text-xs text-muted-foreground">{session.email}</span>
		</span>
		<Icon name="chevron-down" size="sm" class="text-muted-foreground" />
	</span>
</DropdownMenu>
