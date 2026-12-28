package authz

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	platformauth "scisie/backend/internal/platform/auth"
)

const (
	claimsContextKey   = "claims"
	identityContextKey = "identity"
)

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

// IdentityMiddleware sincroniza y consulta el espejo local del usuario
// autenticado, adjunta su identidad (roles y permisos) al contexto y rechaza
// con 403 a los usuarios inactivos aunque su JWT siga técnicamente vigente
// (RNF-20). Si la base de datos no puede verificar el estado, falla cerrado
// con 503 y no permite continuar.
func IdentityMiddleware(service AuthzService, logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		claims, ok := c.Get(claimsContextKey)
		if !ok {
			abortUnauthorized(c, "autenticación requerida")
			return
		}
		jwtClaims, ok := claims.(*platformauth.Claims)
		if !ok || jwtClaims == nil || strings.TrimSpace(jwtClaims.Subject) == "" {
			abortUnauthorized(c, "token sin identidad válida")
			return
		}
		if service == nil {
			abortServiceUnavailable(c)
			return
		}

		identity, err := service.Authenticate(c.Request.Context(), jwtClaims.Subject, jwtClaims.Email)
		if err != nil {
			if errors.Is(err, ErrInvalidIdentity) {
				abortUnauthorized(c, "token sin identidad válida")
				return
			}
			if logger != nil {
				logger.Error("no se pudo verificar el estado o los permisos del usuario", "error", err)
			}
			abortServiceUnavailable(c)
			return
		}
		if identity == nil || identity.Estado != EstadoActivo {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "usuario inactivo"})
			return
		}

		c.Set(identityContextKey, identity)
		c.Next()
	}
}

// RequirePermission exige que la identidad autenticada posea el permiso
// indicado. Sin identidad en el contexto responde 401; con identidad pero sin
// permiso responde 403 (RF-05).
func RequirePermission(permission string) gin.HandlerFunc {
	return func(c *gin.Context) {
		identity, ok := CurrentIdentity(c)
		if !ok {
			abortUnauthorized(c, "autenticación requerida")
			return
		}
		if !identity.HasPermission(permission) {
			abortForbidden(c)
			return
		}
		c.Next()
	}
}

// RequireAnyPermission exige al menos uno de los permisos indicados.
func RequireAnyPermission(permissions ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		identity, ok := CurrentIdentity(c)
		if !ok {
			abortUnauthorized(c, "autenticación requerida")
			return
		}
		for _, permission := range permissions {
			if identity.HasPermission(permission) {
				c.Next()
				return
			}
		}
		abortForbidden(c)
	}
}

// CurrentIdentity devuelve la identidad adjuntada por IdentityMiddleware.
func CurrentIdentity(c *gin.Context) (*Identity, bool) {
	value, ok := c.Get(identityContextKey)
	if !ok {
		return nil, false
	}
	identity, ok := value.(*Identity)
	if !ok || identity == nil {
		return nil, false
	}
	return identity, true
}

func abortUnauthorized(c *gin.Context, message string) {
	c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": message})
}

func abortForbidden(c *gin.Context) {
	c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "no tienes permiso para realizar esta acción"})
}

func abortServiceUnavailable(c *gin.Context) {
	c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{"error": "no se pudo verificar la autorización; inténtalo más tarde"})
}
