<script lang="ts">
	import { DropdownMenu as Menu } from 'bits-ui';
	import type { Snippet } from 'svelte';
	import { cn } from '../../design/cn';
	import Icon from '../icons/Icon.svelte';
	import type { IconName } from '../icons/icons';

	export interface MenuItem {
		id: string;
		label: string;
		icon?: IconName;
		disabled?: boolean;
		separatorBefore?: boolean;
		onselect?: () => void;
	}

	let {
		items,
		align = 'end',
		label = 'Abrir menú',
		class: className = '',
		children
	}: {
		items: MenuItem[];
		align?: 'start' | 'center' | 'end';
		label?: string;
		class?: string;
		children?: Snippet;
	} = $props();

	let open = $state(false);

	function select(item: MenuItem) {
		open = false;
		item.onselect?.();
	}
</script>

<Menu.Root bind:open>
	<Menu.Trigger aria-label={label} class={cn('inline-flex items-center rounded-lg', className)}>
		{@render children?.()}
	</Menu.Trigger>

	<Menu.Portal>
		<Menu.Content
			{align}
			class="z-dropdown min-w-56 rounded-xl border border-border bg-surface p-1 shadow-popover"
		>
			{#each items as item (item.id)}
				{#if item.separatorBefore}
					<Menu.Separator class="my-1 h-px border-0 bg-border" />
				{/if}
				<Menu.Item
					disabled={item.disabled}
					onclick={() => select(item)}
					class="flex w-full items-center gap-2 rounded-lg px-3 py-2 text-left text-sm text-foreground transition hover:bg-surface-muted data-[disabled]:cursor-not-allowed data-[disabled]:opacity-60"
				>
					{#if item.icon}
						<Icon name={item.icon} size="sm" class="text-muted-foreground" />
					{/if}
					{item.label}
				</Menu.Item>
			{/each}
		</Menu.Content>
	</Menu.Portal>
</Menu.Root>
