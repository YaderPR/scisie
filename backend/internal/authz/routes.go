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
			claims, ok := c.Get("claims")
			if !ok {
				c.JSON(http.StatusUnauthorized, gin.H{"error": "autenticación requerida"})
				return
			}

			jwtClaims, ok := claims.(*JWTClaims)
			if !ok || jwtClaims.Sub == "" {
				c.JSON(http.StatusUnauthorized, gin.H{"error": "token sin identidad válida"})
				return
			}

			c.JSON(http.StatusOK, gin.H{
				"sub":     jwtClaims.Sub,
				"message": "usuario autenticado",
			})
		})
	}
}
