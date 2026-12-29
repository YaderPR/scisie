<script lang="ts">
	import { cn } from '../../design/cn';
	import Icon from '../icons/Icon.svelte';
	import type { IconName } from '../icons/icons';
	import Button from './Button.svelte';

	let {
		icon = 'package',
		title,
		description,
		actionLabel,
		onaction,
		class: className = ''
	}: {
		icon?: IconName;
		title: string;
		description?: string;
		actionLabel?: string;
		onaction?: () => void;
		class?: string;
	} = $props();
</script>

<div class={cn('flex flex-col items-center justify-center gap-2 rounded-xl border border-dashed border-border bg-surface px-6 py-10 text-center', className)}>
	<span class="rounded-full bg-surface-muted p-3 text-muted-foreground">
		<Icon name={icon} size="lg" />
	</span>
	<h3 class="text-base font-semibold text-foreground">{title}</h3>
	{#if description}
		<p class="max-w-md text-sm text-muted-foreground">{description}</p>
	{/if}
	{#if actionLabel && onaction}
		<Button variant="outline" size="sm" class="mt-2" onclick={onaction}>
			{actionLabel}
		</Button>
	{/if}
</div>
