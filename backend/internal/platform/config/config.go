// Package config centraliza la lectura de variables de entorno.
package config

import (
	"os"
	"strings"
)

// String devuelve el valor de la variable de entorno o el valor por defecto
// si la variable no existe o está vacía.
func String(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

// Address devuelve la dirección de escucha de un servicio. El valor puede
// indicarse como ":8081" o "0.0.0.0:8081"; no se antepone ":" para no ocultar
// la dirección real en la documentación y los logs.
func Address(key, fallback string) string {
	return String(key, fallback)
}

// RauthyConfig agrupa la configuración necesaria para conectarse al IdP Rauthy.
type RauthyConfig struct {
	Issuer   string
	JWKSURL  string
	ClientID string
}

// Rauth devuelve la configuración de Rauthy leída desde variables de entorno.
// Si alguna variable no está definida, se usa un valor por defecto adecuado para
// desarrollo local.
func Rauth() RauthyConfig {
	return RauthyConfig{
		Issuer:   String("RAUTHY_ISSUER", "http://localhost:8100/auth/v1/"),
		JWKSURL:  String("RAUTHY_JWKS_URL", "http://localhost:8100/auth/v1/.well-known/jwks.json"),
		ClientID: String("RAUTHY_CLIENT_ID", "scisie-frontend"),
	}
}
