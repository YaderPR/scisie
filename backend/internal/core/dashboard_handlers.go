package core

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
)

type dashboardHandler struct {
	service DashboardService
	logger  *slog.Logger
}

// getDashboard responde el resumen completo del panel (RF-26 a RF-30). Un
// inventario vacío es un 200 con ceros y listas vacías; cualquier fallo de
// base de datos se registra y se devuelve 500 genérico sin filtrar detalles.
func (h *dashboardHandler) getDashboard(c *gin.Context) {
	resumen, err := h.service.GetDashboard(c.Request.Context())
	if err != nil {
		if h.logger != nil {
			h.logger.Error("no se pudo calcular el resumen del panel", "error", err)
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error interno del servidor"})
		return
	}
	c.JSON(http.StatusOK, resumen)
}
