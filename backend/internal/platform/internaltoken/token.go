// Package internaltoken protege los endpoints internos que usan los servicios
// de SCISIE para comunicarse entre sí (directorio, validación de equipos).
// El token se comparte por variable de entorno y nunca se expone al frontend
// ni se registra en los logs (RNF-19).
package internaltoken

import (
	"crypto/subtle"
	"log/slog"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// Header es el nombre de la cabecera que transporta el token servicio a
// servicio. Se usa una cabecera propia para no confundirla con el JWT de
// usuario ni con el esquema Authorization.
const Header = "X-Internal-Token"

// Middleware exige que la cabecera X-Internal-Token coincida en tiempo
// constante con el token configurado. Si el token del servidor está vacío,
// falla cerrado y rechaza todas las peticiones (RNF-20).
func Middleware(expected string, logger *slog.Logger) gin.HandlerFunc {
	expected = strings.TrimSpace(expected)
	return func(c *gin.Context) {
		if expected == "" {
			if logger != nil {
				logger.Error("INTERNAL_API_TOKEN no está configurado; endpoint interno bloqueado")
			}
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "autenticación interna requerida"})
			return
		}
		provided := strings.TrimSpace(c.GetHeader(Header))
		if subtle.ConstantTimeCompare([]byte(provided), []byte(expected)) != 1 {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "autenticación interna requerida"})
			return
		}
		c.Next()
	}
}
