import { solvePowChallenge } from './pow-solver';

interface PowRequest {
	id: number;
	challenge: string;
}

interface PowResponse {
	id: number;
	solved?: string;
	error?: string;
}

/**
 * Web Worker dedicado a resolver el PoW. Se crea uno por intento de login y se
 * termina al terminar o cancelar, de modo que nunca queda cómputo colgado ni
 * compite con la interfaz.
 */
const scope = self as unknown as {
	onmessage: ((event: MessageEvent<PowRequest>) => void) | null;
	postMessage: (message: PowResponse) => void;
};

scope.onmessage = (event) => {
	const { id, challenge } = event.data;
	try {
		scope.postMessage({ id, solved: solvePowChallenge(challenge) });
	} catch (error) {
		scope.postMessage({
			id,
			error: error instanceof Error ? error.message : 'No se pudo resolver el reto PoW.'
		});
	}
};
