package core

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"scisie/backend/internal/platform/internaltoken"
)

type internalEquipoResponse struct {
	ID                string `json:"id"`
	CodigoPatrimonial string `json:"codigo_patrimonial"`
	Nombre            string `json:"nombre"`
	Estado            string `json:"estado"`
}

// RegisterInternalRoutes expone consultas mínimas para otros servicios,
// autenticadas con el token interno. communication-service valida el vínculo
// opcional de un hilo a un equipo sin acceder al esquema core (RF-47).
func RegisterInternalRoutes(router *gin.Engine, equipos EquiposService, token string, logger *slog.Logger) {
	internal := router.Group("/internal")
	internal.Use(internaltoken.Middleware(token, logger))
	internal.GET("/equipos/:id", func(c *gin.Context) {
		item, err := equipos.GetEquipo(c.Request.Context(), c.Param("id"))
		if err != nil {
			if errors.Is(err, ErrEquipoNotFound) {
				c.JSON(http.StatusNotFound, gin.H{"error": "El equipo no existe"})
				return
			}
			if logger != nil {
				logger.Error("error interno al consultar equipo para otro servicio", "error", err)
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error interno del servidor"})
			return
		}
		c.JSON(http.StatusOK, internalEquipoResponse{
			ID:                item.ID,
			CodigoPatrimonial: item.CodigoPatrimonial,
			Nombre:            item.Nombre,
			Estado:            item.Estado,
		})
	})
}
