// Package authz contiene la lógica del servicio authz-service.
package authz

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// JWTClaims representa los claims básicos de un JWT que necesitamos extraer.
// Por ahora solo nos interesa el `sub` (identificador del usuario en Rauthy).
type JWTClaims struct {
	Sub string `json:"sub"`
	Exp int64  `json:"exp"`
	Iat int64  `json:"iat"`
}

// AuthMiddleware retorna un middleware que extrae y decodifica el token JWT del
// header Authorization. Por ahora solo verifica que el header exista y que el
// token tenga el formato correcto (tres partes separadas por puntos). No valida
// la firma contra JWKS de Rauthy; eso se hará en una rebanada posterior.
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "header Authorization requerido",
			})
			c.Abort()
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "formato de Authorization inválido; se espera 'Bearer <token>'",
			})
			c.Abort()
			return
		}

		tokenString := parts[1]
		claims, err := decodeJWTClaims(tokenString)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "token inválido: " + err.Error(),
			})
			c.Abort()
			return
		}

		// Guardar los claims en el contexto para que los handlers los usen.
		c.Set("claims", claims)
		c.Next()
	}
}

// decodeJWTClaims decodifica el payload de un JWT sin verificar la firma.
// Solo se usa para extraer claims básicos; la validación real de firma se hará
// contra JWKS de Rauthy en una rebanada posterior.
func decodeJWTClaims(tokenString string) (*JWTClaims, error) {
	parts := strings.Split(tokenString, ".")
	if len(parts) != 3 {
		return nil, errInvalidTokenFormat
	}

	// Decodificar el payload (segunda parte).
	payload, err := base64URLDecode(parts[1])
	if err != nil {
		return nil, err
	}

	var claims JWTClaims
	if err := json.Unmarshal(payload, &claims); err != nil {
		return nil, err
	}

	return &claims, nil
}

// errInvalidTokenFormat es el error retornado cuando el token no tiene el formato esperado.
var errInvalidTokenFormat = &tokenError{"formato de token inválido"}

type tokenError struct {
	msg string
}

func (e *tokenError) Error() string {
	return e.msg
}

// base64URLDecode decodifica una cadena base64url con padding opcional.
func base64URLDecode(s string) ([]byte, error) {
	// Agregar padding si es necesario.
	switch len(s) % 4 {
	case 2:
		s += "=="
	case 3:
		s += "="
	}
	return base64.URLEncoding.DecodeString(s)
}