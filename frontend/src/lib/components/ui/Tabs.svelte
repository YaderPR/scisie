<script lang="ts">
	import { cn } from '../../design/cn';

	export interface TabItem {
		key: string;
		label: string;
		count?: number;
	}

	let {
		items,
		value,
		label,
		panelId,
		onchange,
		class: className = ''
	}: {
		items: TabItem[];
		value: string;
		label: string;
		/** Id del panel controlado; si se indica, los tabs se asocian con `aria-controls`. */
		panelId?: string;
		onchange?: (key: string) => void;
		class?: string;
	} = $props();

	// Navegación con flechas según el patrón WAI-ARIA de pestañas: solo la
	// pestaña activa está en el orden de tabulación y las flechas mueven foco y
	// selección.
	function handleKeydown(event: KeyboardEvent) {
		const keys = ['ArrowLeft', 'ArrowRight', 'Home', 'End'];
		if (!keys.includes(event.key) || items.length === 0) return;
		event.preventDefault();
		const current = Math.max(
			0,
			items.findIndex((item) => item.key === value)
		);
		let next = current;
		if (event.key === 'ArrowLeft') next = (current - 1 + items.length) % items.length;
		if (event.key === 'ArrowRight') next = (current + 1) % items.length;
		if (event.key === 'Home') next = 0;
		if (event.key === 'End') next = items.length - 1;
		const tablist = (event.currentTarget as HTMLElement).closest('[role="tablist"]');
		const button = tablist?.querySelectorAll<HTMLButtonElement>('[role="tab"]')[next];
		onchange?.(items[next].key);
		button?.focus();
	}
</script>

<div
	role="tablist"
	aria-label={label}
	class={cn('flex flex-wrap gap-2 border-b border-border pb-3', className)}
>
	{#each items as item (item.key)}
		<button
			type="button"
			role="tab"
			id={panelId ? `${panelId}-tab-${item.key}` : undefined}
			aria-controls={panelId}
			aria-selected={value === item.key}
			tabindex={value === item.key ? 0 : -1}
			onclick={() => onchange?.(item.key)}
			onkeydown={handleKeydown}
			class={cn(
				'inline-flex items-center gap-1.5 rounded-lg px-3 py-1.5 text-sm font-medium transition',
				value === item.key
					? 'bg-primary text-emphasis-foreground'
					: 'bg-surface-muted text-foreground hover:bg-border'
			)}
		>
			{item.label}
			{#if item.count !== undefined}
				<span
					class={cn(
						'rounded-full px-1.5 text-xs',
						value === item.key
							? 'bg-primary text-emphasis-foreground'
							: 'bg-surface text-muted-foreground ring-1 ring-border'
					)}
				>
					{item.count}
				</span>
			{/if}
		</button>
	{/each}
</div>
