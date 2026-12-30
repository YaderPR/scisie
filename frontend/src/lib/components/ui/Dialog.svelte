<script lang="ts">
	import { Dialog as DialogPrimitive } from 'bits-ui';
	import type { Snippet } from 'svelte';
	import { cn } from '../../design/cn';
	import IconButton from './IconButton.svelte';

	let {
		open = $bindable(false),
		title,
		description,
		size = 'md',
		class: className = '',
		children
	}: {
		open?: boolean;
		title: string;
		description?: string;
		size?: 'sm' | 'md' | 'lg';
		class?: string;
		children?: Snippet;
	} = $props();

	const widths = $derived(
		{
			sm: 'max-w-sm',
			md: 'max-w-lg',
			lg: 'max-w-2xl'
		}[size]
	);
</script>

<DialogPrimitive.Root bind:open>
	<DialogPrimitive.Portal>
		<DialogPrimitive.Overlay class="fixed inset-0 z-overlay bg-foreground/40" />
		<DialogPrimitive.Content
			class={cn(
				'fixed left-1/2 top-1/2 z-dropdown w-[calc(100vw-2rem)] -translate-x-1/2 -translate-y-1/2 rounded-xl border border-border bg-surface p-5 shadow-popover',
				widths,
				className
			)}
		>
			<DialogPrimitive.Title class="pr-8 text-lg font-semibold text-foreground">
				{title}
			</DialogPrimitive.Title>
			{#if description}
				<DialogPrimitive.Description class="mt-1 text-sm text-muted-foreground">
					{description}
				</DialogPrimitive.Description>
			{/if}
			<div class="mt-4">{@render children?.()}</div>
			<IconButton
				icon="x"
				label="Cerrar"
				size="sm"
				class="absolute right-3 top-3"
				onclick={() => {
					open = false;
				}}
			/>
		</DialogPrimitive.Content>
	</DialogPrimitive.Portal>
</DialogPrimitive.Root>
