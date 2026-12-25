// Package communications agrupará la lógica del servicio communication-service.
package communications

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// RegisterRoutes registra las rutas propias de communication-service.
func RegisterRoutes(router *gin.Engine) {
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "communication-service"})
	})
}
