/**
 * Avisos efímeros (toasts) de toda la aplicación.
 *
 * Estado global mínimo: las páginas llaman a `toast.success(...)`,
 * `toast.info(...)`, `toast.warning(...)` o `toast.danger(...)` y
 * `<ToastViewport />` (montado una sola vez en el shell) los dibuja.
 * Sustituye a los `alert()` del navegador y a los mensajes sueltos por página.
 */
export type ToastKind = 'success' | 'info' | 'warning' | 'danger';

export interface ToastMessage {
	id: number;
	kind: ToastKind;
	message: string;
}

const DEFAULT_DURATION = 5000;

function createToastStore() {
	let messages = $state<ToastMessage[]>([]);
	let nextId = 1;

	function dismiss(id: number) {
		messages = messages.filter((item) => item.id !== id);
	}

	function push(kind: ToastKind, message: string, duration = DEFAULT_DURATION) {
		const id = nextId++;
		messages = [...messages, { id, kind, message }];
		if (duration > 0) {
			setTimeout(() => dismiss(id), duration);
		}
		return id;
	}

	return {
		get messages() {
			return messages;
		},
		success: (message: string) => push('success', message),
		info: (message: string) => push('info', message),
		warning: (message: string) => push('warning', message),
		danger: (message: string) => push('danger', message),
		dismiss
	};
}

export const toast = createToastStore();
