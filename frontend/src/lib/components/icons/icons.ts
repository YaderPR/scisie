/**
 * Lista blanca cerrada de iconos permitidos en toda la aplicación.
 *
 * Las páginas y los componentes nunca importan un icono directamente: siempre
 * usan `<Icon name="..." />`. Si un nombre no está en esta lista, `svelte-check`
 * falla al no existir en el tipo `IconName`.
 *
 * Convenciones semánticas:
 * - `archive` para dar de baja (el registro se conserva), nunca `trash`.
 * - `pencil` para editar, `plus` para crear, `history` para el historial.
 */
export const ICON_NAMES = [
	'layout-dashboard',
	'laptop',
	'package',
	'boxes',
	'layers',
	'building-2',
	'users',
	'shield-check',
	'settings',
	'search',
	'menu',
	'x',
	'plus',
	'pencil',
	'archive',
	'clipboard-list',
	'history',
	'alert-triangle',
	'check',
	'info',
	'loader-2',
	'log-out',
	'user',
	'filter',
	'arrow-up-down',
	'chevron-left',
	'chevron-right',
	'chevron-down',
	'image',
	'activity',
	'wrench',
	'database',
	'eye',
	'eye-off',
	'bell',
	'mail',
	'megaphone',
	'message-square',
	'send',
	'reply',
	'inbox'
] as const;

export type IconName = (typeof ICON_NAMES)[number];

export const ICON_SIZES = {
	sm: 16,
	md: 20,
	lg: 24
} as const;

export type IconSize = keyof typeof ICON_SIZES;
