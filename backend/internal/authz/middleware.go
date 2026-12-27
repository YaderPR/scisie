package authz

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	platformauth "scisie/backend/internal/platform/auth"
)

const claimsContextKey = "claims"

// AuthMiddleware exige el header Authorization con esquema Bearer y valida el
// JWT contra el JWKS de Rauthy (firma, iss, aud, exp, nbf y sub). Cualquier
// fallo se rechaza con 401 (fail-closed, RNF-20): nunca se acepta un token sin
// haber verificado su firma y sus claims.
func AuthMiddleware(validator *platformauth.Validator) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := strings.TrimSpace(c.GetHeader("Authorization"))
		if authHeader == "" {
			abortUnauthorized(c, "header Authorization requerido")
			return
		}

		fields := strings.Fields(authHeader)
		if len(fields) != 2 || !strings.EqualFold(fields[0], "Bearer") {
			abortUnauthorized(c, "formato de Authorization inválido; se espera 'Bearer <token>'")
			return
		}

		if validator == nil {
			abortUnauthorized(c, "token inválido o expirado")
			return
		}

		claims, err := validator.Validate(c.Request.Context(), fields[1])
		if err != nil {
			abortUnauthorized(c, "token inválido o expirado")
			return
		}

		c.Set(claimsContextKey, claims)
		c.Next()
	}
}

func abortUnauthorized(c *gin.Context, message string) {
	c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": message})
}
