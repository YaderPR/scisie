<script lang="ts">
	import { cn } from '../../design/cn';
	import Icon from '../icons/Icon.svelte';

	export interface SelectOption {
		value: string;
		label: string;
		disabled?: boolean;
	}

	let {
		value = $bindable(''),
		options,
		placeholder = 'Selecciona una opción',
		required = false,
		disabled = false,
		invalid = false,
		inputId,
		class: className = '',
		onchange
	}: {
		value?: string;
		options: SelectOption[];
		/** Texto de la opción vacía; `null` la oculta (selects sin opción vacía). */
		placeholder?: string | null;
		required?: boolean;
		disabled?: boolean;
		invalid?: boolean;
		inputId?: string;
		class?: string;
		onchange?: (event: Event) => void;
	} = $props();
</script>

<div class="relative">
	<select
	id={inputId}
		bind:value
		{required}
		{disabled}
		aria-invalid={invalid || undefined}
		{onchange}
		class={cn(
			'h-10 w-full appearance-none rounded-lg border bg-surface px-3 pr-9 text-sm text-foreground disabled:cursor-not-allowed disabled:bg-surface-muted',
			invalid ? 'border-danger' : 'border-input',
			className
		)}
	>
		{#if placeholder !== null}
			<option value="">{placeholder}</option>
		{/if}
		{#each options as option (option.value)}
			<option value={option.value} disabled={option.disabled}>{option.label}</option>
		{/each}
	</select>
	<Icon
		name="chevron-down"
		size="sm"
		class="pointer-events-none absolute right-3 top-1/2 -translate-y-1/2 text-muted-foreground"
	/>
</div>
