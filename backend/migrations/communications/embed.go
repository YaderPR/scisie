// Package communicationsmigrations embebe las migraciones SQL versionadas del
// esquema communications para que communication-service las aplique al arrancar.
package communicationsmigrations

import "embed"

// Files contiene las migraciones .sql de communications bajo sql/.
//
//go:embed sql/*.sql
var Files embed.FS
