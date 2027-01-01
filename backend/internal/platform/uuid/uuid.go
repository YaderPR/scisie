// Package uuid genera identificadores UUID versión 4 con la biblioteca
// estándar. Se usa para claves de idempotencia, eventos y entidades que deben
// conocerse antes de abrir la transacción.
package uuid

import (
	"crypto/rand"
	"encoding/hex"
)

// New devuelve un UUID v4 en formato canónico (8-4-4-4-12). Ante un fallo
// improbable del generador aleatorio devuelve una cadena vacía; los llamadores
// deben tratarla como error de generación.
func New() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return ""
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	var out [36]byte
	hex.Encode(out[0:8], b[0:4])
	out[8] = '-'
	hex.Encode(out[9:13], b[4:6])
	out[13] = '-'
	hex.Encode(out[14:18], b[6:8])
	out[18] = '-'
	hex.Encode(out[19:23], b[8:10])
	out[23] = '-'
	hex.Encode(out[24:36], b[10:16])
	return string(out[:])
}
