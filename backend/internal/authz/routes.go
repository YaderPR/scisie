// Package authz agrupa la lógica del servicio authz-service.
package authz

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	platformauth "scisie/backend/internal/platform/auth"
)

// RegisterRoutes registra las rutas propias de authz-service.
func RegisterRoutes(router *gin.Engine, validator *platformauth.Validator) {
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "authz-service"})
	})

	// Grupo de rutas protegidas por autenticación JWT.
	auth := router.Group("/auth")
	auth.Use(AuthMiddleware(validator))
	{
		auth.GET("/me", func(c *gin.Context) {
			claims, ok := c.Get(claimsContextKey)
			if !ok {
				c.JSON(http.StatusUnauthorized, gin.H{"error": "autenticación requerida"})
				return
			}

			jwtClaims, ok := claims.(*platformauth.Claims)
			if !ok || strings.TrimSpace(jwtClaims.Subject) == "" {
				c.JSON(http.StatusUnauthorized, gin.H{"error": "token sin identidad válida"})
				return
			}

			response := gin.H{
				"sub":     jwtClaims.Subject,
				"message": "usuario autenticado",
			}
			if email := strings.TrimSpace(jwtClaims.Email); email != "" {
				response["email"] = email
			}
			c.JSON(http.StatusOK, response)
		})
	}
}
