import type { IconName } from '../icons/icons';

/**
 * Única definición de la navegación principal.
 *
 * La barra lateral y cualquier otra superficie de navegación (por ejemplo, la
 * página de accesos rápidos del panel) se construyen a partir de esta lista, de
 * modo que no existan dos menús que puedan divergir. Cada entrada declara el
 * permiso requerido: si el usuario no lo tiene, la entrada no se muestra.
 */
export interface NavItemDefinition {
	href: string;
	label: string;
	icon: IconName;
	permission: string;
	description: string;
	/** Rutas que también deben marcarse como activas (subrutas). */
	prefixes?: string[];
}

export const NAV_ITEMS: NavItemDefinition[] = [
	{
		href: '/',
		label: 'Panel',
		icon: 'layout-dashboard',
		permission: 'dashboard.ver',
		description: 'Resumen del inventario y accesos rápidos'
	},
	{
		href: '/equipos',
		label: 'Equipos',
		icon: 'laptop',
		permission: 'equipos.ver',
		description: 'Inventario, detalle e historial de movimientos',
		prefixes: ['/equipos']
	},
	{
		href: '/catalogos',
		label: 'Catálogos',
		icon: 'layers',
		permission: 'catalogos.gestionar',
		description: 'Categorías, ubicaciones, departamentos y responsables'
	},
	{
		href: '/admin/usuarios',
		label: 'Usuarios',
		icon: 'users',
		permission: 'usuarios.gestionar',
		description: 'Altas, bajas y roles de los usuarios del sistema'
	},
	{
		href: '/admin/roles',
		label: 'Roles y permisos',
		icon: 'shield-check',
		permission: 'roles.gestionar',
		description: 'Composición de roles y permisos efectivos'
	}
];

/** Indica si una entrada de navegación corresponde a la ruta actual. */
export function isNavItemActive(item: NavItemDefinition, pathname: string): boolean {
	if (item.href === '/') return pathname === '/';
	if (pathname === item.href) return true;
	return (item.prefixes ?? []).some((prefix) => pathname.startsWith(`${prefix}/`));
}

/**
 * Título que muestra la barra superior según la ruta. Se resuelve con la misma
 * lista de navegación para que el menú y el encabezado nunca se contradigan.
 */
export function resolveSectionTitle(pathname: string): string {
	const item = NAV_ITEMS.find((entry) => isNavItemActive(entry, pathname));
	if (item) return item.label;
	if (pathname.startsWith('/equipos/')) return 'Detalle de equipo';
	if (pathname.startsWith('/perfil')) return 'Mi perfil';
	return 'SCISIE';
}
