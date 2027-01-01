// Package authz agrupa la lógica del servicio authz-service.
package authz

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	platformauth "scisie/backend/internal/platform/auth"
)

// RegisterRoutes registra las rutas propias de authz-service. Todas las rutas
// salvo /health exigen JWT válido (401) y un usuario espejo activo (403/503);
// los endpoints de administración exigen además el permiso correspondiente
// (403).
func RegisterRoutes(router *gin.Engine, validator *platformauth.Validator, service AuthzService, logger *slog.Logger) {
	h := &handler{service: service, logger: logger}

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "authz-service"})
	})

	authentication := []gin.HandlerFunc{
		AuthMiddleware(validator),
		IdentityMiddleware(service, logger),
	}

	auth := router.Group("/auth")
	auth.Use(authentication...)
	{
		auth.GET("/me", h.me)
		auth.GET("/me/avatar", h.getOwnAvatar)
		auth.PUT("/me/avatar", h.updateOwnAvatar)
	}

	// RF-04: gestión de usuarios. Solo accesible con usuarios.gestionar.
	users := router.Group("/usuarios")
	users.Use(authentication...)
	users.Use(RequirePermission("usuarios.gestionar"))
	{
		users.GET("", h.listUsers)
		users.POST("", h.createUser)
		users.PUT("/:sub", h.updateUser)
		users.GET("/:sub/avatar", h.getUserAvatar)
		users.PUT("/:sub/avatar", h.updateUserAvatar)
	}

	// RF-39: roles y permisos. La lectura de roles sirve tanto al editor de
	// usuarios como al de roles; las mutaciones exigen roles.gestionar.
	roles := router.Group("/roles")
	roles.Use(authentication...)
	{
		roles.GET("", RequireAnyPermission("usuarios.gestionar", "roles.gestionar"), h.listRoles)
		roles.POST("", RequirePermission("roles.gestionar"), h.createRole)
		roles.PUT("/:id", RequirePermission("roles.gestionar"), h.updateRole)
	}

	permissions := router.Group("/permisos")
	permissions.Use(authentication...)
	permissions.Use(RequirePermission("roles.gestionar"))
	{
		permissions.GET("", h.listPermissions)
	}

	// Directorio mínimo para selectores de mensajería y comunicados. Cualquier
	// usuario activo autenticado puede consultarlo; solo expone usuarios
	// activos y roles activos, sin permisos ni datos de auditoría.
	directory := router.Group("/directorio")
	directory.Use(authentication...)
	{
		directory.GET("/usuarios", h.listDirectorioUsuarios)
		directory.GET("/roles", h.listDirectorioRoles)
	}
}
