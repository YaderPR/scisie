<script lang="ts">
	import { cn } from '../../design/cn';

	let {
		value = $bindable(''),
		rows = 3,
		placeholder,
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
		rows?: number;
		placeholder?: string;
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

<textarea
	id={inputId}
	bind:value
	{rows}
	{placeholder}
	{maxlength}
	{required}
	{disabled}
	aria-invalid={invalid || undefined}
	{oninput}
	{onchange}
	class={cn(
		'w-full rounded-lg border bg-surface px-3 py-2 text-sm text-foreground placeholder:text-muted-foreground disabled:cursor-not-allowed disabled:bg-surface-muted',
		invalid ? 'border-danger' : 'border-input',
		className
	)}
></textarea>
