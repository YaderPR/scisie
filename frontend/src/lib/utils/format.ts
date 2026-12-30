/**
 * Formateadores compartidos por las vistas.
 * centralizan la presentación de fechas para que todas las pantallas muestren
 * el mismo formato y no dupliquen lógica.
 */

/** Fecha y hora locales (`28 dic 2026, 3:24 p. m.`) o `—` si no hay valor. */
export function formatDateTime(value: string | null | undefined): string {
	if (!value) return '—';
	const date = new Date(value);
	if (Number.isNaN(date.getTime())) return value;
	return date.toLocaleString('es-EC', { dateStyle: 'medium', timeStyle: 'short' });
}

/** Fecha local (`AAAA-MM-DD`) o `—` si no hay valor. */
export function formatDate(value: string | null | undefined): string {
	return value && value.trim() ? value : '—';
}
