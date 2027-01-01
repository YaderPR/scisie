<script lang="ts">
	import { cn } from '../../design/cn';
	import Icon from '../icons/Icon.svelte';
	import type { IconName } from '../icons/icons';
	import Card from '../ui/Card.svelte';

	/**
	 * Tarjeta de indicador clave (RF-26).
	 *
	 * Presenta una etiqueta, un valor numérico y un icono con el tono semántico
	 * del estado que resume. Es deliberadamente genérica para reutilizarla en
	 * cualquier panel futuro (reportes, alertas) sin redefinir estilos.
	 */
	type StatTone = 'neutral' | 'primary' | 'success' | 'warning' | 'info' | 'danger';

	let {
		label,
		value,
		icon,
		tone = 'neutral',
		hint,
		class: className = ''
	}: {
		label: string;
		value: number | string;
		icon: IconName;
		tone?: StatTone;
		hint?: string;
		class?: string;
	} = $props();

	const TONE_CLASSES: Record<StatTone, string> = {
		neutral: 'bg-surface-muted text-muted-foreground',
		primary: 'bg-primary-muted text-primary',
		success: 'bg-success-muted text-success-foreground',
		warning: 'bg-warning-muted text-warning-foreground',
		info: 'bg-info-muted text-info-foreground',
		danger: 'bg-danger-muted text-danger-foreground'
	};
</script>

<Card padding="md" class={className}>
	<div class="flex items-start justify-between gap-3">
		<div class="min-w-0">
			<p class="text-xs font-semibold tracking-wide text-muted-foreground uppercase">{label}</p>
			<p class="mt-2 text-3xl font-bold tabular-nums text-foreground">{value}</p>
			{#if hint}
				<p class="mt-1 text-xs text-muted-foreground">{hint}</p>
			{/if}
		</div>
		<span class={cn('shrink-0 rounded-lg p-2', TONE_CLASSES[tone])}>
			<Icon name={icon} size="md" />
		</span>
	</div>
</Card>
