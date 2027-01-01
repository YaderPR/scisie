// Package communications implementa communication-service: centro de
// notificaciones in-app (RF-41), plantillas de correo (RF-42), alertas
// automáticas vía NATS (RF-43), comunicados internos (RF-44), mensajería 1:1
// con hilos (RF-45 a RF-47) y preferencias de correo (RF-48).
package communications

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	platformauth "scisie/backend/internal/platform/auth"
)

// RegisterRoutes registra las rutas HTTP de communication-service. Salvo
// /health, todas exigen JWT válido (401) y un usuario espejo activo según
// authz-service (403/503, fail-closed).
//
// Notificaciones, preferencias, directorio y mensajería están disponibles
// para cualquier usuario activo autenticado: los datos se filtran siempre por
// el `sub` del token. Plantillas y bitácora de entregas requieren
// `notificaciones.configurar`; publicar comunicados requiere
// `comunicados.publicar`.
func RegisterRoutes(router *gin.Engine, validator *platformauth.Validator, authorizer Authorizer, service *Service, logger *slog.Logger) {
	h := &handler{service: service, logger: logger}

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "communication-service"})
	})

	protected := router.Group("/")
	protected.Use(AuthMiddleware(validator), AuthorizationMiddleware(authorizer, logger))

	protected.GET("/contadores", h.contadores)

	notificaciones := protected.Group("/notificaciones")
	notificaciones.GET("", h.listNotificaciones)
	notificaciones.PUT("/:id/leida", h.setNotificationRead)

	protected.GET("/preferencias", h.getPreferencias)
	protected.PUT("/preferencias", h.updatePreferencias)

	protected.GET("/directorio/usuarios", h.listDirectorioUsuarios)
	protected.GET("/directorio/roles", h.listDirectorioRoles)

	mensajes := protected.Group("/mensajes")
	mensajes.GET("", h.listMensajes)
	mensajes.POST("", h.createHilo)
	mensajes.GET("/:id", h.getHilo)
	mensajes.POST("/:id/respuestas", h.responderHilo)

	plantillas := protected.Group("/admin/plantillas")
	plantillas.Use(RequirePermission("notificaciones.configurar"))
	{
		plantillas.GET("", h.listPlantillas)
		plantillas.PUT("/:clave", h.updatePlantilla)
	}

	entregas := protected.Group("/admin/correos")
	entregas.Use(RequirePermission("notificaciones.configurar"))
	{
		entregas.GET("", h.listEntregas)
	}

	comunicados := protected.Group("/admin/comunicados")
	comunicados.Use(RequirePermission("comunicados.publicar"))
	{
		comunicados.GET("", h.listComunicados)
		comunicados.POST("", h.publishComunicado)
	}
}
