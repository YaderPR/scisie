// Package core agrupa la lógica del servicio core-api: catálogos base del
// inventario (RF-12 a RF-15) y, en siguientes rebanadas, equipos, movimientos,
// fotos, reportes y respaldos.
package core

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	platformauth "scisie/backend/internal/platform/auth"
)

// RegisterRoutes registra las rutas propias de core-api. Todas las rutas
// salvo /health exigen JWT válido (401) y un usuario espejo activo según
// authz-service (403/503). Leer catálogos requiere catalogos.gestionar o
// equipos.ver; crear y editar requiere catalogos.gestionar (RF-12 a RF-15).
func RegisterRoutes(router *gin.Engine, validator *platformauth.Validator, authorizer Authorizer, service CatalogService, logger *slog.Logger) {
	h := &handler{service: service, logger: logger}

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "core-api"})
	})

	catalogs := router.Group("/catalogos")
	catalogs.Use(AuthMiddleware(validator), AuthorizationMiddleware(authorizer, logger))

	canRead := RequireAnyPermission("catalogos.gestionar", "equipos.ver")
	canWrite := RequirePermission("catalogos.gestionar")

	catalogs.GET("/categorias", canRead, h.listCategorias)
	catalogs.POST("/categorias", canWrite, h.createCategoria)
	catalogs.PUT("/categorias/:id", canWrite, h.updateCategoria)

	catalogs.GET("/ubicaciones", canRead, h.listUbicaciones)
	catalogs.POST("/ubicaciones", canWrite, h.createUbicacion)
	catalogs.PUT("/ubicaciones/:id", canWrite, h.updateUbicacion)

	catalogs.GET("/departamentos", canRead, h.listDepartamentos)
	catalogs.POST("/departamentos", canWrite, h.createDepartamento)
	catalogs.PUT("/departamentos/:id", canWrite, h.updateDepartamento)

	catalogs.GET("/responsables", canRead, h.listResponsables)
	catalogs.POST("/responsables", canWrite, h.createResponsable)
	catalogs.PUT("/responsables/:id", canWrite, h.updateResponsable)
}
