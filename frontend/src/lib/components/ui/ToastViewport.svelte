<script lang="ts">
	import { toast, type ToastKind } from '../../design/toast.svelte';
	import { cn } from '../../design/cn';
	import Icon from '../icons/Icon.svelte';
	import type { IconName } from '../icons/icons';
	import IconButton from './IconButton.svelte';

	const KINDS: Record<ToastKind, { icon: IconName; class: string }> = {
		success: { icon: 'check', class: 'bg-success-muted text-success-foreground border-success-border' },
		info: { icon: 'info', class: 'bg-info-muted text-info-foreground border-info-border' },
		warning: { icon: 'alert-triangle', class: 'bg-warning-muted text-warning-foreground border-warning-border' },
		danger: { icon: 'alert-triangle', class: 'bg-danger-muted text-danger-foreground border-danger-border' }
	};
</script>

<div
	class="fixed bottom-4 right-4 z-toast flex w-[min(22rem,calc(100vw-2rem))] flex-col gap-2"
	aria-live="polite"
	aria-atomic="false"
>
	{#each toast.messages as item (item.id)}
		<div
			class={cn(
				'flex items-start gap-2 rounded-xl border px-3 py-2 text-sm shadow-popover',
				KINDS[item.kind].class
			)}
		>
			<Icon name={KINDS[item.kind].icon} size="sm" class="mt-0.5" />
			<p class="flex-1">{item.message}</p>
			<IconButton
				icon="x"
				label="Cerrar aviso"
				size="sm"
				onclick={() => toast.dismiss(item.id)}
			/>
		</div>
	{/each}
</div>
