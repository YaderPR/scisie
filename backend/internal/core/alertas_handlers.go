package core

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	platformauth "scisie/backend/internal/platform/auth"
)

type alertasHandler struct {
	service AlertService
	logger  *slog.Logger
}

type reglaAlertaRequest struct {
	Activa     *bool `json:"activa"`
	DiasUmbral int   `json:"dias_umbral"`
}

func (h *alertasHandler) listReglas(c *gin.Context) {
	rules, err := h.service.ListReglas(c.Request.Context())
	if err != nil {
		h.fail(c, err, "")
		return
	}
	c.JSON(http.StatusOK, gin.H{"reglas": rules})
}

func (h *alertasHandler) updateRegla(c *gin.Context) {
	actorSub, ok := requireActor(c)
	if !ok {
		return
	}
	var req reglaAlertaRequest
	if err := decodeJSON(c, &req); err != nil {
		h.fail(c, err, "")
		return
	}
	rule, err := h.service.UpdateRegla(c.Request.Context(), c.Param("clave"), ReglaAlertaInput{
		Activa:     req.Activa,
		DiasUmbral: req.DiasUmbral,
	}, actorSub)
	if err != nil {
		h.fail(c, err, "La regla de alerta no existe")
		return
	}
	c.JSON(http.StatusOK, rule)
}

func (h *alertasHandler) fail(c *gin.Context, err error, notFoundMessage string) {
	var validationErr *ValidationError
	switch {
	case errors.As(err, &validationErr):
		c.JSON(http.StatusBadRequest, gin.H{"error": validationErr.Message})
	case errors.Is(err, ErrReglaNotFound):
		message := notFoundMessage
		if message == "" {
			message = "La regla de alerta no existe"
		}
		c.JSON(http.StatusNotFound, gin.H{"error": message})
	default:
		if h.logger != nil {
			h.logger.Error("error interno en configuración de alertas", "error", err)
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error interno del servidor"})
	}
}

// RegisterAlertRoutes registra la configuración de reglas de alerta (RF-43,
// CU-19). Requiere JWT, usuario activo y permiso notificaciones.configurar.
func RegisterAlertRoutes(router *gin.Engine, validator *platformauth.Validator, authorizer Authorizer, service AlertService, logger *slog.Logger) {
	h := &alertasHandler{service: service, logger: logger}
	alerts := router.Group("/alertas")
	alerts.Use(AuthMiddleware(validator), AuthorizationMiddleware(authorizer, logger))
	alerts.Use(RequirePermission("notificaciones.configurar"))
	{
		alerts.GET("/reglas", h.listReglas)
		alerts.PUT("/reglas/:clave", h.updateRegla)
	}
}
