<script lang="ts">
	import Icon from '../icons/Icon.svelte';
	import Input from './Input.svelte';

	/**
	 * Campo de contraseña con botón para mostrar u ocultar el valor.
	 * Reutiliza `Input` y mantiene las props habituales del campo; el botón es
	 * un control separado con `aria-pressed` para que los lectores de pantalla
	 * anuncien el estado sin cambiar el tipo del input de forma inesperada.
	 */
	let {
		value = $bindable(''),
		name,
		placeholder,
		autocomplete = 'current-password',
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
		name?: string;
		placeholder?: string;
		autocomplete?: AutoFill;
		maxlength?: number;
		required?: boolean;
		disabled?: boolean;
		invalid?: boolean;
		inputId?: string;
		class?: string;
		oninput?: (event: Event) => void;
		onchange?: (event: Event) => void;
	} = $props();

	let visible = $state(false);
</script>

<div class={['relative', className].join(' ')}>
	<Input
		{inputId}
		{name}
		{placeholder}
		{autocomplete}
		{maxlength}
		{required}
		{disabled}
		{invalid}
		type={visible ? 'text' : 'password'}
		bind:value
		{oninput}
		{onchange}
		class="pr-10"
	/>
	<button
		type="button"
		class="absolute inset-y-0 right-0 flex w-10 items-center justify-center rounded-r-lg text-muted-foreground transition hover:text-foreground disabled:pointer-events-none disabled:opacity-50"
		aria-label={visible ? 'Ocultar contraseña' : 'Mostrar contraseña'}
		aria-pressed={visible}
		aria-controls={inputId}
		{disabled}
		onclick={() => (visible = !visible)}
	>
		<Icon name={visible ? 'eye-off' : 'eye'} size="sm" />
	</button>
</div>
