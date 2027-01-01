<script lang="ts">
	import { cn } from '../../design/cn';

	let {
		inputId,
		accept,
		disabled = false,
		invalid = false,
		class: className = '',
		inputEl = $bindable<HTMLInputElement | null>(null),
		onchange
	}: {
		inputId?: string;
		accept?: string;
		disabled?: boolean;
		invalid?: boolean;
		class?: string;
		/** Referencia al `<input>` para poder limpiarlo tras una subida correcta. */
		inputEl?: HTMLInputElement | null;
		onchange?: (event: Event) => void;
	} = $props();
</script>

<input
	bind:this={inputEl}
	id={inputId}
	type="file"
	{accept}
	{disabled}
	aria-invalid={invalid || undefined}
	{onchange}
	class={cn(
		'block w-full text-sm text-foreground file:mr-3 file:rounded-lg file:border-0 file:bg-primary file:px-3 file:py-1.5 file:text-sm file:font-medium file:text-emphasis-foreground hover:file:bg-primary/90 disabled:cursor-not-allowed disabled:opacity-60',
		className
	)}
/>
