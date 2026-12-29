/**
 * Unión de clases sin dependencias externas.
 *
 * Acepta cadenas, números y objetos `{ clase: condición }`; ignora `false`,
 * `null`, `undefined` y cadenas vacías. Se usa en todos los componentes para
 * combinar las clases del sistema con las que aporta la página (`class`).
 */
export type ClassValue =
	| string
	| number
	| null
	| undefined
	| false
	| true
	| Record<string, boolean | null | undefined>;

export function cn(...inputs: ClassValue[]): string {
	const classes: string[] = [];

	for (const input of inputs) {
		if (!input) continue;
		if (typeof input === 'string' || typeof input === 'number') {
			classes.push(String(input));
			continue;
		}
		if (typeof input === 'object') {
			for (const [key, enabled] of Object.entries(input)) {
				if (enabled) classes.push(key);
			}
		}
	}

	return classes.join(' ');
}
