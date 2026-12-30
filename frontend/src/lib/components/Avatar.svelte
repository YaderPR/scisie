<script lang="ts">
	import {
		fetchOwnAvatarBlob,
		fetchUserAvatarBlob,
		type Avatar
	} from '../api/client';

	let {
		avatar = null,
		sub = '',
		own = false,
		name = '',
		alt,
		size = 'md'
	}: {
		avatar?: Avatar | null;
		sub?: string;
		own?: boolean;
		name?: string;
		alt?: string;
		size?: 'sm' | 'md' | 'lg';
	} = $props();

	let objectUrl = $state<string | null>(null);

	const imageAlt = $derived(alt ?? (name ? `Avatar de ${name}` : 'Avatar'));
	const initials = $derived.by(() => {
		const parts = name.trim().split(/\s+/).filter(Boolean);
		if (parts.length === 0) return '?';
		const first = parts[0][0] ?? '';
		const last = parts.length > 1 ? (parts[parts.length - 1][0] ?? '') : '';
		return `${first}${last}`.toUpperCase();
	});
	const sizeClass = $derived(
		size === 'sm' ? 'h-9 w-9 text-xs' : size === 'lg' ? 'h-24 w-24 text-2xl' : 'h-12 w-12 text-base'
	);

	// Descarga el avatar con el Bearer en memoria y lo muestra desde una URL
	// temporal `blob:`. Se libera la URL anterior al cambiar de avatar o
	// desmontar el componente. Sin metadatos de avatar no se llama a la API.
	$effect(() => {
		const version = avatar?.sha256 ?? '';
		const targetSub = sub;
		const fetchOwn = own;
		let cancelled = false;
		let createdUrl: string | null = null;
		objectUrl = null;

		if (!version || (!fetchOwn && !targetSub)) {
			return;
		}

		void (async () => {
			try {
				const blob = fetchOwn ? await fetchOwnAvatarBlob() : await fetchUserAvatarBlob(targetSub);
				if (cancelled) return;
				createdUrl = URL.createObjectURL(blob);
				objectUrl = createdUrl;
			} catch {
				if (!cancelled) objectUrl = null;
			}
		})();

		return () => {
			cancelled = true;
			if (createdUrl) URL.revokeObjectURL(createdUrl);
		};
	});
</script>

{#if objectUrl}
	<img
		src={objectUrl}
		alt={imageAlt}
		class="{sizeClass} shrink-0 rounded-full bg-border object-cover ring-1 ring-input"
	/>
{:else}
	<span
		role="img"
		aria-label={imageAlt}
		class="{sizeClass} inline-flex shrink-0 items-center justify-center rounded-full bg-border font-semibold text-muted-foreground ring-1 ring-input"
	>
		{initials}
	</span>
{/if}
