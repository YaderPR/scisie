/**
 * Solver de Proof-of-Work de Rauthy (`spow` v1 y v2).
 *
 * El backend exige un PoW en `POST /auth/v1/oidc/authorize`. El reto que
 * devuelve `POST /auth/v1/pow` tiene el formato:
 *
 *   `<versión>:<dificultad>:<caducidad>:<salt>:<reto>:`
 *
 * - v1: una sola ronda. Se busca un contador decimal tal que
 *   `SHA-256(reto + contador)` empiece por `<dificultad>` bits en cero.
 * - v2: cuatro rondas encadenadas. Cada ronda busca un contador con
 *   `dificultad - 2` bits en cero sobre lo ya resuelto, y las rondas se unen
 *   con `:` (por eso el reto termina en `:`).
 *
 * Se implementa en TypeScript puro dentro de un Web Worker para no añadir
 * dependencias ni binarios y para no bloquear la interfaz. La validación en el
 * servidor es O(1): solo recalcula el hash de la solución recibida.
 */

export interface ParsedPowChallenge {
	version: 1 | 2;
	difficulty: number;
	rounds: number;
	roundDifficulty: number;
}

const K = new Uint32Array([
	0x428a2f98, 0x71374491, 0xb5c0fbcf, 0xe9b5dba5, 0x3956c25b, 0x59f111f1, 0x923f82a4, 0xab1c5ed5,
	0xd807aa98, 0x12835b01, 0x243185be, 0x550c7dc3, 0x72be5d74, 0x80deb1fe, 0x9bdc06a7, 0xc19bf174,
	0xe49b69c1, 0xefbe4786, 0x0fc19dc6, 0x240ca1cc, 0x2de92c6f, 0x4a7484aa, 0x5cb0a9dc, 0x76f988da,
	0x983e5152, 0xa831c66d, 0xb00327c8, 0xbf597fc7, 0xc6e00bf3, 0xd5a79147, 0x06ca6351, 0x14292967,
	0x27b70a85, 0x2e1b2138, 0x4d2c6dfc, 0x53380d13, 0x650a7354, 0x766a0abb, 0x81c2c92e, 0x92722c85,
	0xa2bfe8a1, 0xa81a664b, 0xc24b8b70, 0xc76c51a3, 0xd192e819, 0xd6990624, 0xf40e3585, 0x106aa070,
	0x19a4c116, 0x1e376c08, 0x2748774c, 0x34b0bcb5, 0x391c0cb3, 0x4ed8aa4a, 0x5b9cca4f, 0x682e6ff3,
	0x748f82ee, 0x78a5636f, 0x84c87814, 0x8cc70208, 0x90befffa, 0xa4506ceb, 0xbef9a3f7, 0xc67178f2
]);

const INITIAL_STATE = new Uint32Array([
	0x6a09e667, 0xbb67ae85, 0x3c6ef372, 0xa54ff53a, 0x510e527f, 0x9b05688c, 0x1f83d9ab, 0x5be0cd19
]);

const MESSAGE_SCHEDULE = new Uint32Array(64);
const BLOCK_BUFFER = new Uint8Array(128);

function compress(state: Uint32Array, block: Uint8Array, offset: number): void {
	for (let i = 0; i < 16; i++) {
		const o = offset + i * 4;
		MESSAGE_SCHEDULE[i] =
			((block[o] << 24) | (block[o + 1] << 16) | (block[o + 2] << 8) | block[o + 3]) >>> 0;
	}
	for (let i = 16; i < 64; i++) {
		const x = MESSAGE_SCHEDULE[i - 15];
		const y = MESSAGE_SCHEDULE[i - 2];
		const s0 = ((x >>> 7) | (x << 25)) ^ ((x >>> 18) | (x << 14)) ^ (x >>> 3);
		const s1 = ((y >>> 17) | (y << 15)) ^ ((y >>> 19) | (y << 13)) ^ (y >>> 10);
		MESSAGE_SCHEDULE[i] = (MESSAGE_SCHEDULE[i - 16] + s0 + MESSAGE_SCHEDULE[i - 7] + s1) >>> 0;
	}

	let a = state[0];
	let b = state[1];
	let c = state[2];
	let d = state[3];
	let e = state[4];
	let f = state[5];
	let g = state[6];
	let h = state[7];

	for (let i = 0; i < 64; i++) {
		const S1 = ((e >>> 6) | (e << 26)) ^ ((e >>> 11) | (e << 21)) ^ ((e >>> 25) | (e << 7));
		const ch = (e & f) ^ (~e & g);
		const t1 = (h + S1 + ch + K[i] + MESSAGE_SCHEDULE[i]) >>> 0;
		const S0 = ((a >>> 2) | (a << 30)) ^ ((a >>> 13) | (a << 19)) ^ ((a >>> 22) | (a << 10));
		const maj = (a & b) ^ (a & c) ^ (b & c);
		const t2 = (S0 + maj) >>> 0;

		h = g;
		g = f;
		f = e;
		e = (d + t1) >>> 0;
		d = c;
		c = b;
		b = a;
		a = (t1 + t2) >>> 0;
	}

	state[0] = (state[0] + a) >>> 0;
	state[1] = (state[1] + b) >>> 0;
	state[2] = (state[2] + c) >>> 0;
	state[3] = (state[3] + d) >>> 0;
	state[4] = (state[4] + e) >>> 0;
	state[5] = (state[5] + f) >>> 0;
	state[6] = (state[6] + g) >>> 0;
	state[7] = (state[7] + h) >>> 0;
}

/** Comprueba si el digest (8 palabras big-endian) tiene `bits` bits iniciales a cero. */
export function hasLeadingZeroBits(state: Uint32Array, bits: number): boolean {
	let wordIndex = 0;
	let remaining = bits;
	while (remaining >= 32) {
		if (state[wordIndex++] !== 0) return false;
		remaining -= 32;
	}
	if (remaining === 0) return true;
	return state[wordIndex] >>> (32 - remaining) === 0;
}

/** Valida y descompone el reto tal como lo entrega Rauthy. */
export function parsePowChallenge(challenge: string): ParsedPowChallenge {
	if (!challenge.endsWith(':')) {
		throw new Error('Reto PoW con formato inválido.');
	}
	const parts = challenge.split(':');
	if (parts.length !== 6) {
		throw new Error('Reto PoW con formato inválido.');
	}
	const version = Number(parts[0]);
	const difficulty = Number(parts[1]);
	if (version !== 1 && version !== 2) {
		throw new Error('Versión de PoW no soportada.');
	}
	if (!Number.isInteger(difficulty) || difficulty < 1 || difficulty > 99) {
		throw new Error('Dificultad de PoW inválida.');
	}
	if (version === 1) {
		return { version, difficulty, rounds: 1, roundDifficulty: difficulty };
	}
	const roundDifficulty = difficulty - 2;
	if (roundDifficulty < 0) {
		throw new Error('Dificultad de PoW inválida.');
	}
	return { version, difficulty, rounds: 4, roundDifficulty };
}

function asciiBytes(text: string): Uint8Array {
	const bytes = new Uint8Array(text.length);
	for (let i = 0; i < text.length; i++) {
		bytes[i] = text.charCodeAt(i);
	}
	return bytes;
}

/**
 * Busca el contador que hace que `SHA-256(prefix + contador)` tenga `bits`
 * bits iniciales en cero. Optimiza el caso real (prefijo de ~80 bytes): la
 * parte que cae en bloques completos de 64 bytes se comprime una sola vez y
 * cada intento solo procesa el último bloque.
 */
function solveRound(prefix: string, bits: number): string {
	const prefixBytes = asciiBytes(prefix);
	const prefixLen = prefixBytes.length;
	const fullBlocks = Math.floor(prefixLen / 64);
	const baseState = new Uint32Array(INITIAL_STATE);
	for (let block = 0; block < fullBlocks; block++) {
		compress(baseState, prefixBytes, block * 64);
	}

	const remainder = prefixBytes.subarray(fullBlocks * 64);
	const remainderLen = remainder.length;
	const state = new Uint32Array(8);

	for (let counter = 0; ; counter++) {
		const counterText = String(counter);
		const digits = counterText.length;
		const tailLen = remainderLen + digits;
		const twoBlocks = tailLen + 9 > 64;
		const blockBytes = twoBlocks ? 128 : 64;

		BLOCK_BUFFER.fill(0);
		BLOCK_BUFFER.set(remainder, 0);
		for (let i = 0; i < digits; i++) {
			BLOCK_BUFFER[remainderLen + i] = counterText.charCodeAt(i);
		}
		BLOCK_BUFFER[tailLen] = 0x80;

		const bitLen = (prefixLen + digits) * 8;
		BLOCK_BUFFER[blockBytes - 4] = (bitLen >>> 24) & 0xff;
		BLOCK_BUFFER[blockBytes - 3] = (bitLen >>> 16) & 0xff;
		BLOCK_BUFFER[blockBytes - 2] = (bitLen >>> 8) & 0xff;
		BLOCK_BUFFER[blockBytes - 1] = bitLen & 0xff;

		state.set(baseState);
		compress(state, BLOCK_BUFFER, 0);
		if (twoBlocks) {
			compress(state, BLOCK_BUFFER, 64);
		}
		if (hasLeadingZeroBits(state, bits)) {
			return counterText;
		}
	}
}

/** Resuelve el reto completo y devuelve la solución que espera Rauthy. */
export function solvePowChallenge(challenge: string): string {
	const parsed = parsePowChallenge(challenge);
	let solved = challenge;
	for (let round = 0; round < parsed.rounds; round++) {
		solved += solveRound(solved, parsed.roundDifficulty);
		if (round < parsed.rounds - 1) {
			solved += ':';
		}
	}
	return solved;
}
