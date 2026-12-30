<script lang="ts">
	import type { Snippet } from 'svelte';
	import { cn } from '../../design/cn';

	let {
		checked = $bindable(false),
		label,
		disabled = false,
		invalid = false,
		inputId,
		class: className = '',
		onchange,
		children
	}: {
		checked?: boolean;
		label?: string;
		disabled?: boolean;
		invalid?: boolean;
		inputId?: string;
		class?: string;
		onchange?: (event: Event) => void;
		/** Contenido enriquecido de la etiqueta; sustituye a `label`. */
		children?: Snippet;
	} = $props();
</script>

<label class={cn('flex items-start gap-2 text-sm text-foreground', disabled && 'opacity-60', className)}>
	<input
		id={inputId}
		type="checkbox"
		bind:checked
		{disabled}
		aria-invalid={invalid || undefined}
		{onchange}
		class="mt-0.5 h-4 w-4 rounded border-input accent-[var(--primary)]"
	/>
	{#if children}
		{@render children()}
	{:else if label}
		<span>{label}</span>
	{/if}
</label>
