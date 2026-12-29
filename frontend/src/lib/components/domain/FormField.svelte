<script lang="ts">
	import type { Snippet } from 'svelte';

	/**
	 * Envoltorio estándar de campo: etiqueta, ayuda y error.
	 * Asoci `htmlFor` con el `id` del campo para que el clic en la etiqueta lo
	 * enfoque y los lectores de pantalla relacionen ambos.
	 */
	let {
		label,
		htmlFor,
		hint,
		error,
		required = false,
		class: className = '',
		children
	}: {
		label: string;
		htmlFor: string;
		hint?: string;
		error?: string;
		required?: boolean;
		class?: string;
		children: Snippet;
	} = $props();
</script>

<div class={className}>
	<label for={htmlFor} class="block text-sm font-medium text-foreground">
		{label}
		{#if required}
			<span class="text-danger" aria-hidden="true">*</span>
		{/if}
		{#if hint}
			<span class="font-normal text-muted-foreground">({hint})</span>
		{/if}
	</label>
	<div class="mt-1">{@render children()}</div>
	{#if error}
		<p role="alert" class="mt-1 text-xs text-danger-foreground">
			{error}
		</p>
	{/if}
</div>
