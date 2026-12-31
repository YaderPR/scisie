/**
 * Cliente del solver PoW: lanza `pow.worker.ts`, espera la solución y termina
 * el worker al acabar o al abortar (por ejemplo, si el usuario sale de la
 * pantalla de login mientras se calcula).
 */
export function solvePow(challenge: string, signal?: AbortSignal): Promise<string> {
	return new Promise((resolve, reject) => {
		if (typeof Worker === 'undefined') {
			reject(new Error('Web Worker no disponible en este entorno.'));
			return;
		}
		if (signal?.aborted) {
			reject(new DOMException('La operación se canceló.', 'AbortError'));
			return;
		}

		const worker = new Worker(new URL('./pow.worker.ts', import.meta.url), { type: 'module' });
		let settled = false;

		const cleanup = () => {
			worker.terminate();
			signal?.removeEventListener('abort', onAbort);
		};

		const fail = (error: Error) => {
			if (settled) return;
			settled = true;
			cleanup();
			reject(error);
		};

		const onAbort = () => {
			fail(new DOMException('La operación se canceló.', 'AbortError'));
		};

		signal?.addEventListener('abort', onAbort, { once: true });

		worker.onmessage = (event: MessageEvent<{ id: number; solved?: string; error?: string }>) => {
			if (settled) return;
			settled = true;
			cleanup();
			if (event.data.solved) {
				resolve(event.data.solved);
			} else {
				reject(new Error(event.data.error || 'No se pudo resolver el reto PoW.'));
			}
		};
		worker.onerror = () => {
			fail(new Error('Error en el verificador PoW.'));
		};
		worker.postMessage({ id: 1, challenge });
	});
}
