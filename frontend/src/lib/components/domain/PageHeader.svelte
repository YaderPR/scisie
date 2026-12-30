<script lang="ts">
	import type { Snippet } from 'svelte';

	let {
		title,
		description,
		eyebrow,
		children
	}: {
		title: string;
		description?: string;
		eyebrow?: string;
		children?: Snippet;
	} = $props();
</script>

<header class="flex flex-wrap items-start justify-between gap-4">
	<div>
		{#if eyebrow}
			<p class="text-xs font-semibold tracking-wide text-primary uppercase">{eyebrow}</p>
		{/if}
		<h1 class="mt-1 text-2xl font-bold text-foreground">{title}</h1>
		{#if description}
			<p class="mt-2 max-w-2xl text-sm text-muted-foreground">{description}</p>
		{/if}
	</div>
	{#if children}
		<div class="flex flex-wrap gap-3">{@render children()}</div>
	{/if}
</header>
