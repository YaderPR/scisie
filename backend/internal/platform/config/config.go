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
