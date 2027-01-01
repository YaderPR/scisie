import { fetchContadores, type Contadores } from '../api/client';

/**
 * Contadores globales de no leídos (notificaciones y mensajes).
 *
 * La barra superior los consulta al cambiar de ruta y cada 30 s; las páginas
 * llaman a `countersStore.refresh()` después de marcar como leído o enviar un
 * mensaje para que el contador reaccione sin recargar la página.
 */
let notificaciones = $state(0);
let mensajes = $state(0);
let disponible = $state(false);

export const countersStore = {
	get notificacionesNoLeidas() {
		return notificaciones;
	},
	get mensajesNoLeidos() {
		return mensajes;
	},
	get disponible() {
		return disponible;
	},
	set(value: Contadores) {
		notificaciones = value.notificaciones_no_leidas;
		mensajes = value.mensajes_no_leidos;
		disponible = true;
	},
	clear() {
		notificaciones = 0;
		mensajes = 0;
		disponible = false;
	},
	async refresh() {
		try {
			const value = await fetchContadores();
			countersStore.set(value);
			return value;
		} catch {
			// Si communication-service no responde, la barra superior sigue
			// funcionando sin contadores; la página mostrará el error concreto.
			return null;
		}
	}
};
