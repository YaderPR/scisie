<script lang="ts">
	import type { Snippet } from 'svelte';
	import { cn } from '../../design/cn';
	import Icon from '../icons/Icon.svelte';

	export interface TableColumn {
		key: string;
		label: string;
		sortable?: boolean;
		align?: 'left' | 'right';
		class?: string;
	}

	export type SortDirection = 'asc' | 'desc';

	let {
		columns,
		sort = '',
		direction = 'asc',
		onsort,
		class: className = '',
		children
	}: {
		columns: TableColumn[];
		sort?: string;
		direction?: SortDirection;
		onsort?: (key: string) => void;
		class?: string;
		children?: Snippet;
	} = $props();

	function ariaSort(key: string): 'ascending' | 'descending' | 'none' {
		if (sort !== key) return 'none';
		return direction === 'asc' ? 'ascending' : 'descending';
	}

	function indicatorIcon(key: string): { name: 'arrow-up-down' | 'chevron-down'; class: string } {
		if (sort !== key) return { name: 'arrow-up-down', class: 'text-muted-foreground/60' };
		return {
			name: 'chevron-down',
			class: cn('text-primary', direction === 'asc' && 'rotate-180')
		};
	}
</script>

<div class="overflow-x-auto rounded-xl border border-border bg-surface">
	<table class={cn('w-full border-collapse text-left text-sm', className)}>
		<thead>
			<tr class="border-b border-border bg-surface-muted text-xs tracking-wide text-muted-foreground uppercase">
				{#each columns as column (column.key)}
					<th
						scope="col"
						aria-sort={ariaSort(column.key)}
						class={cn('px-3 py-2 font-semibold', column.align === 'right' && 'text-right', column.class)}
					>
						{#if column.sortable && onsort}
							<button
								type="button"
								data-sort={column.key}
								onclick={() => onsort(column.key)}
								class="inline-flex items-center gap-1 font-semibold text-muted-foreground transition hover:text-primary"
							>
								{column.label}
								<Icon name={indicatorIcon(column.key).name} size="sm" class={indicatorIcon(column.key).class} />
							</button>
						{:else}
							{column.label}
						{/if}
					</th>
				{/each}
			</tr>
		</thead>
		<tbody>
			{@render children?.()}
		</tbody>
	</table>
</div>
