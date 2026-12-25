// Package authz agrupará la lógica del servicio authz-service.
package authz

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// RegisterRoutes registra las rutas propias de authz-service.
func RegisterRoutes(router *gin.Engine) {
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "authz-service"})
	})

	// Grupo de rutas protegidas por autenticación JWT.
	auth := router.Group("/auth")
	auth.Use(AuthMiddleware())
	{
		auth.GET("/me", func(c *gin.Context) {
			claims, exists := c.Get("claims")
			if !exists {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "claims no disponibles"})
				return
			}

			jwtClaims := claims.(*JWTClaims)
			c.JSON(http.StatusOK, gin.H{
				"sub":  jwtClaims.Sub,
				"message": "usuario autenticado",
			})
		})
	}
}
