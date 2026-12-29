<script lang="ts">
	import Button from '../ui/Button.svelte';
	import Checkbox from '../ui/Checkbox.svelte';
	import Dialog from '../ui/Dialog.svelte';

	/**
	 * Confirmación para acciones importantes o terminales (RNF-11).
	 *
	 * Con `confirmText` se muestra un checkbox obligatorio y el botón de
	 * confirmación permanece deshabilitado hasta marcarlo; es el patrón que usan
	 * la baja de un equipo y la desactivación de un catálogo.
	 */
	let {
		open = $bindable(false),
		title,
		message,
		confirmLabel = 'Confirmar',
		confirmText,
		variant = 'danger',
		loading = false,
		onconfirm,
		oncancel
	}: {
		open?: boolean;
		title: string;
		message: string;
		confirmLabel?: string;
		confirmText?: string;
		variant?: 'danger' | 'primary';
		loading?: boolean;
		onconfirm?: () => void;
		oncancel?: () => void;
	} = $props();

	let confirmed = $state(false);

	// Al cerrarse el diálogo (Escape, overlay o botón de cierre) se reinicia la
	// confirmación para que la próxima apertura vuelva a exigirla.
	$effect(() => {
		if (!open) confirmed = false;
	});

	function handleCancel() {
		if (loading) return;
		confirmed = false;
		open = false;
		oncancel?.();
	}

	function handleConfirm() {
		if (loading) return;
		if (confirmText && !confirmed) return;
		onconfirm?.();
	}
</script>

<Dialog bind:open {title} size="sm">
	<p class="text-sm text-muted-foreground">{message}</p>

	{#if confirmText}
		<Checkbox
			bind:checked={confirmed}
			disabled={loading}
			class="mt-3 font-medium text-foreground"
			label={confirmText}
		/>
	{/if}

	<div class="mt-5 flex flex-wrap justify-end gap-3">
		<Button variant="outline" size="sm" disabled={loading} onclick={handleCancel}>
			Cancelar
		</Button>
		<Button
			{variant}
			size="sm"
			loading={loading}
			disabled={Boolean(confirmText) && !confirmed}
			onclick={handleConfirm}
		>
			{confirmLabel}
		</Button>
	</div>
</Dialog>
