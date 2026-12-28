// Package coremigrations embebe las migraciones SQL versionadas del esquema
// core para que core-api las aplique al arrancar sin instalar goose.
package coremigrations

import "embed"

// Files contiene las migraciones .sql de core bajo sql/.
//
//go:embed sql/*.sql
var Files embed.FS
