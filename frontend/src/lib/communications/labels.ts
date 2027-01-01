import type { IconName } from '../components/icons/icons';
import type { NotificationType } from '../api/client';

type BadgeVariant = 'neutral' | 'success' | 'warning' | 'danger' | 'info' | 'primary';

export interface NotificationTypeMeta {
	label: string;
	icon: IconName;
	badge: BadgeVariant;
}

export const NOTIFICATION_TYPE_META: Record<NotificationType, NotificationTypeMeta> = {
	alerta_garantia: { label: 'Garantía por vencer', icon: 'alert-triangle', badge: 'warning' },
	alerta_sin_movimiento: { label: 'Sin movimiento', icon: 'activity', badge: 'warning' },
	alerta_mantenimiento: { label: 'Mantenimiento', icon: 'wrench', badge: 'info' },
	comunicado: { label: 'Comunicado', icon: 'megaphone', badge: 'primary' },
	mensaje_nuevo: { label: 'Mensaje nuevo', icon: 'mail', badge: 'info' },
	sistema: { label: 'Sistema', icon: 'info', badge: 'neutral' }
};

export function notificationTypeMeta(tipo: string): NotificationTypeMeta {
	return NOTIFICATION_TYPE_META[tipo as NotificationType] ?? NOTIFICATION_TYPE_META.sistema;
}

export const NOTIFICATION_TYPE_OPTIONS = [
	{ value: '', label: 'Todos los tipos' },
	...Object.entries(NOTIFICATION_TYPE_META).map(([value, meta]) => ({
		value,
		label: meta.label
	}))
];
