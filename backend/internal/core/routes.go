// Package core agrupa la lógica del servicio core-api: catálogos base del
// inventario (RF-12 a RF-15), equipos e historial (RF-06 a RF-11 y RF-16 a
// RF-19), dashboard (RF-26 a RF-30) y, en siguientes rebanadas, fotos,
// reportes, respaldos y auditoría.
package core

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	platformauth "scisie/backend/internal/platform/auth"
)

// RegisterRoutes registra las rutas propias de core-api. Todas las rutas
// salvo /health exigen JWT válido (401) y un usuario espejo activo según
// authz-service (403/503).
//
// Catálogos: leer requiere catalogos.gestionar o equipos.ver; crear y editar
// requiere catalogos.gestionar (RF-12 a RF-15). Equipos: leer requiere
// equipos.ver; crear equipos.crear; editar y agregar observaciones
// equipos.editar; dar de baja equipos.dar_baja (RF-06 a RF-11, RF-16 a RF-19).
// Dashboard: resumen de solo lectura con dashboard.ver (RF-26 a RF-30).
func RegisterRoutes(router *gin.Engine, validator *platformauth.Validator, authorizer Authorizer, catalogService CatalogService, equiposService EquiposService, dashboardService DashboardService, logger *slog.Logger) {
	h := &handler{service: catalogService, logger: logger}
	eh := &equiposHandler{service: equiposService, logger: logger}
	dh := &dashboardHandler{service: dashboardService, logger: logger}

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "core-api"})
	})

	catalogs := router.Group("/catalogos")
	catalogs.Use(AuthMiddleware(validator), AuthorizationMiddleware(authorizer, logger))

	canReadCatalogs := RequireAnyPermission("catalogos.gestionar", "equipos.ver")
	canWriteCatalogs := RequirePermission("catalogos.gestionar")

	catalogs.GET("/categorias", canReadCatalogs, h.listCategorias)
	catalogs.POST("/categorias", canWriteCatalogs, h.createCategoria)
	catalogs.PUT("/categorias/:id", canWriteCatalogs, h.updateCategoria)

	catalogs.GET("/ubicaciones", canReadCatalogs, h.listUbicaciones)
	catalogs.POST("/ubicaciones", canWriteCatalogs, h.createUbicacion)
	catalogs.PUT("/ubicaciones/:id", canWriteCatalogs, h.updateUbicacion)

	catalogs.GET("/departamentos", canReadCatalogs, h.listDepartamentos)
	catalogs.POST("/departamentos", canWriteCatalogs, h.createDepartamento)
	catalogs.PUT("/departamentos/:id", canWriteCatalogs, h.updateDepartamento)

	catalogs.GET("/responsables", canReadCatalogs, h.listResponsables)
	catalogs.POST("/responsables", canWriteCatalogs, h.createResponsable)
	catalogs.PUT("/responsables/:id", canWriteCatalogs, h.updateResponsable)

	equipos := router.Group("/equipos")
	equipos.Use(AuthMiddleware(validator), AuthorizationMiddleware(authorizer, logger))

	canViewEquipos := RequirePermission("equipos.ver")
	canCreateEquipos := RequirePermission("equipos.crear")
	canEditEquipos := RequirePermission("equipos.editar")
	canDarDeBaja := RequirePermission("equipos.dar_baja")

	equipos.GET("", canViewEquipos, eh.listEquipos)
	equipos.POST("", canCreateEquipos, eh.createEquipo)
	equipos.GET("/:id", canViewEquipos, eh.getEquipo)
	equipos.PUT("/:id", canEditEquipos, eh.updateEquipo)
	equipos.POST("/:id/baja", canDarDeBaja, eh.darDeBaja)
	equipos.POST("/:id/observaciones", canEditEquipos, eh.agregarObservacion)
	equipos.GET("/:id/movimientos", canViewEquipos, eh.listMovimientos)

	dashboard := router.Group("/dashboard")
	dashboard.Use(AuthMiddleware(validator), AuthorizationMiddleware(authorizer, logger))
	dashboard.GET("/resumen", RequirePermission("dashboard.ver"), dh.getDashboard)
}
