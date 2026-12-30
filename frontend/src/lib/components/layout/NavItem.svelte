<script lang="ts">
	import { cn } from '../../design/cn';
	import Icon from '../icons/Icon.svelte';
	import type { IconName } from '../icons/icons';

	let {
		href,
		label,
		icon,
		active = false,
		onnavigate
	}: {
		href: string;
		label: string;
		icon: IconName;
		active?: boolean;
		onnavigate?: () => void;
	} = $props();
</script>

<a
	{href}
	onclick={onnavigate}
	aria-current={active ? 'page' : undefined}
	class={cn(
		'flex items-center gap-3 rounded-lg px-3 py-2 text-sm font-medium transition',
		active
			? 'bg-primary text-emphasis-foreground'
			: 'text-muted-foreground hover:bg-surface-muted hover:text-foreground'
	)}
>
	<Icon name={icon} size="sm" />
	<span class="truncate">{label}</span>
</a>
