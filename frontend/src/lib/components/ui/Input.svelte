<script lang="ts">
	import { cn } from '../../design/cn';

	let {
		value = $bindable(''),
		type = 'text',
		placeholder,
		minlength,
		maxlength,
		required = false,
		disabled = false,
		invalid = false,
		inputId,
		class: className = '',
		oninput,
		onchange
	}: {
		value?: string;
		type?: string;
		placeholder?: string;
		minlength?: number;
		maxlength?: number;
		required?: boolean;
		disabled?: boolean;
		invalid?: boolean;
		inputId?: string;
		class?: string;
		oninput?: (event: Event) => void;
		onchange?: (event: Event) => void;
	} = $props();
</script>

<input
	id={inputId}
	{type}
	bind:value
	{placeholder}
	{minlength}
	{maxlength}
	{required}
	{disabled}
	aria-invalid={invalid || undefined}
	{oninput}
	{onchange}
	class={cn(
		'h-10 w-full rounded-lg border bg-surface px-3 text-sm text-foreground placeholder:text-muted-foreground disabled:cursor-not-allowed disabled:bg-surface-muted',
		invalid ? 'border-danger' : 'border-input',
		className
	)}
/>
