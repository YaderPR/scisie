/**
 * Fábrica de variantes tipada (equivalente mínimo a `cva`, sin dependencias).
 *
 * Recibe un mapa de variantes y clases, y devuelve una función que compone la
 * clase base, la variante elegida y las clases extra del consumidor. El tipo
 * restringe cada valor a las claves definidas, de modo que un nombre de variante
 * erróneo falla en `svelte-check` en vez de ignorarse en silencio.
 */
export type VariantMap = Record<string, Record<string, string>>;

export type VariantValues<V extends VariantMap> = {
	[K in keyof V]: keyof V[K] & string;
};

export interface VariantsConfig<V extends VariantMap> {
	base?: string;
	variants: V;
	defaultVariants: Partial<VariantValues<V>>;
}

export function variants<V extends VariantMap>(config: VariantsConfig<V>) {
	return (props: Partial<VariantValues<V>> & { class?: string } = {}): string => {
		const classes: string[] = [config.base ?? ''];

		for (const key of Object.keys(config.variants) as (keyof V)[]) {
			const value = props[key] ?? config.defaultVariants[key];
			if (value === undefined) continue;
			const variantClasses = config.variants[key][value as string];
			if (variantClasses) classes.push(variantClasses);
		}

		if (props.class) classes.push(props.class);
		return classes.filter(Boolean).join(' ');
	};
}
