package authz

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// JWTClaims representa los claims básicos de un JWT que necesitamos extraer.
// Se usará cuando se implemente la validación de firma contra JWKS de Rauthy.
type JWTClaims struct {
	Sub string `json:"sub"`
	Exp int64  `json:"exp"`
	Iat int64  `json:"iat"`
}

// AuthMiddleware exige el header Authorization con esquema Bearer.
// Mientras la validación de firma contra JWKS de Rauthy no esté implementada,
// rechaza toda petición (fail-closed, RNF-20): nunca se acepta un token cuyos
// claims no hayan sido verificados criptográficamente.
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			abortUnauthorized(c, "header Authorization requerido")
			return
		}

		fields := strings.Fields(authHeader)
		if len(fields) != 2 || !strings.EqualFold(fields[0], "Bearer") {
			abortUnauthorized(c, "formato de Authorization inválido; se espera 'Bearer <token>'")
			return
		}

		// Fail-closed hasta implementar la validación de firma con JWKS.
		abortUnauthorized(c, "validación de JWT no implementada")
	}
}

func abortUnauthorized(c *gin.Context, message string) {
	c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": message})
}
