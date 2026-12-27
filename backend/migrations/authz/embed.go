// Package authzmigrations embebe las migraciones SQL versionadas del esquema
// authz para que authz-service las aplique al arrancar sin instalar goose.
package authzmigrations

import "embed"

// Files contiene las migraciones .sql de authz bajo sql/.
//
//go:embed sql/*.sql
var Files embed.FS
