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
	/**
	 * Permisos que habilitan la entrada. Basta con poseer uno de ellos. Una
	 * lista vacía significa que la entrada está disponible para cualquier
	 * usuario activo autenticado (por ejemplo, Notificaciones y Mensajes).
	 */
	permissions: string[];
	description: string;
	/** Rutas que también deben marcarse como activas (subrutas). */
	prefixes?: string[];
}

export const NAV_ITEMS: NavItemDefinition[] = [
	{
		href: '/',
		label: 'Panel',
		icon: 'layout-dashboard',
		permissions: ['dashboard.ver'],
		description: 'Resumen del inventario y accesos rápidos'
	},
	{
		href: '/notificaciones',
		label: 'Notificaciones',
		icon: 'bell',
		permissions: [],
		description: 'Centro de notificaciones y preferencias de correo'
	},
	{
		href: '/mensajes',
		label: 'Mensajes',
		icon: 'mail',
		permissions: [],
		description: 'Mensajería interna con hilos',
		prefixes: ['/mensajes']
	},
	{
		href: '/equipos',
		label: 'Equipos',
		icon: 'laptop',
		permissions: ['equipos.ver'],
		description: 'Inventario, detalle e historial de movimientos',
		prefixes: ['/equipos']
	},
	{
		href: '/catalogos',
		label: 'Catálogos',
		icon: 'layers',
		permissions: ['catalogos.gestionar'],
		description: 'Categorías, ubicaciones, departamentos y responsables'
	},
	{
		href: '/admin/usuarios',
		label: 'Usuarios',
		icon: 'users',
		permissions: ['usuarios.gestionar'],
		description: 'Altas, bajas y roles de los usuarios del sistema'
	},
	{
		href: '/admin/roles',
		label: 'Roles y permisos',
		icon: 'shield-check',
		permissions: ['roles.gestionar'],
		description: 'Composición de roles y permisos efectivos'
	},
	{
		href: '/admin/comunicaciones',
		label: 'Comunicaciones',
		icon: 'megaphone',
		permissions: ['notificaciones.configurar', 'comunicados.publicar'],
		description: 'Reglas de alerta, plantillas de correo y comunicados'
	}
];

/**
 * Indica si el usuario puede ver una entrada de navegación.
 * Las entradas sin permisos declarados son accesibles para cualquier usuario
 * con sesión activa (el backend sigue filtrando los datos por su `sub`).
 */
export function canAccessNavItem(
	item: NavItemDefinition,
	permisos: string[] | undefined
): boolean {
	if (item.permissions.length === 0) return true;
	return item.permissions.some((permission) => permisos?.includes(permission));
}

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
	if (pathname.startsWith('/mensajes/')) return 'Conversación';
	if (pathname.startsWith('/perfil')) return 'Mi perfil';
	return 'SCISIE';
}
