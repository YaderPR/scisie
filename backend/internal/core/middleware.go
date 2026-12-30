package core

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	platformauth "scisie/backend/internal/platform/auth"
	platformauthz "scisie/backend/internal/platform/authz"
)

const (
	claimsContextKey   = "claims"
	tokenContextKey    = "access_token"
	identityContextKey = "identity"
)

// Authorizer resuelve estado y permisos del usuario autenticado a partir de su
// token. En producción lo implementa el cliente interno de authz-service.
type Authorizer interface {
	Check(ctx context.Context, rawToken string) (*platformauthz.Identity, error)
}

// AuthMiddleware exige Authorization: Bearer y valida el JWT contra el JWKS
// de Rauthy (firma, iss, aud, exp, nbf y sub). Cualquier fallo se rechaza con
// 401 (fail-closed, RNF-20) sin registrar el token.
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
		c.Set(tokenContextKey, fields[1])
		c.Next()
	}
}

// AuthorizationMiddleware consulta a authz-service para obtener el estado y
// los permisos efectivos del usuario. Un usuario inactivo recibe 403; si no
// se puede verificar, se rechaza con 503 (fail-closed, RNF-20).
func AuthorizationMiddleware(authorizer Authorizer, logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		value, ok := c.Get(tokenContextKey)
		token, tokenOK := value.(string)
		if !ok || !tokenOK || strings.TrimSpace(token) == "" {
			abortUnauthorized(c, "autenticación requerida")
			return
		}
		if authorizer == nil {
			abortServiceUnavailable(c)
			return
		}

		identity, err := authorizer.Check(c.Request.Context(), token)
		if err != nil {
			switch {
			case errors.Is(err, platformauthz.ErrUnauthorized):
				abortUnauthorized(c, "token inválido o expirado")
			case errors.Is(err, platformauthz.ErrInactive):
				c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "usuario inactivo"})
			default:
				if logger != nil {
					logger.Error("no se pudo verificar la autorización del usuario", "error", err)
				}
				abortServiceUnavailable(c)
			}
			return
		}
		if identity == nil {
			abortServiceUnavailable(c)
			return
		}

		c.Set(identityContextKey, identity)
		c.Next()
	}
}

// RequirePermission exige que la identidad autenticada posea el permiso
// indicado (RF-05).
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

// CurrentIdentity devuelve la identidad adjuntada por AuthorizationMiddleware.
func CurrentIdentity(c *gin.Context) (*platformauthz.Identity, bool) {
	value, ok := c.Get(identityContextKey)
	if !ok {
		return nil, false
	}
	identity, ok := value.(*platformauthz.Identity)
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
