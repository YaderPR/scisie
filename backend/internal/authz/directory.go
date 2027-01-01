package authz

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"scisie/backend/internal/platform/internaltoken"
)

type publicDirectoryUser struct {
	Sub    string `json:"sub"`
	Nombre string `json:"nombre"`
	Email  string `json:"email"`
}

// listDirectorioUsuarios alimenta el selector de destinatarios de mensajería.
// Cualquier usuario activo autenticado puede consultarlo; solo devuelve
// usuarios activos y campos mínimos.
func (h *handler) listDirectorioUsuarios(c *gin.Context) {
	users, err := h.service.ListDirectoryUsers(c.Request.Context(), EstadoActivo, "")
	if err != nil {
		h.fail(c, err, "")
		return
	}
	out := make([]publicDirectoryUser, 0, len(users))
	for _, user := range users {
		out = append(out, publicDirectoryUser{Sub: user.Sub, Nombre: user.Nombre, Email: user.Email})
	}
	c.JSON(http.StatusOK, gin.H{"usuarios": out})
}

func (h *handler) listDirectorioRoles(c *gin.Context) {
	roles, err := h.service.ListDirectoryRoles(c.Request.Context())
	if err != nil {
		h.fail(c, err, "")
		return
	}
	c.JSON(http.StatusOK, gin.H{"roles": roles})
}

func (h *handler) internalListUsuarios(c *gin.Context) {
	users, err := h.service.ListDirectoryUsers(c.Request.Context(), c.Query("estado"), c.Query("rol"))
	if err != nil {
		h.fail(c, err, "")
		return
	}
	c.JSON(http.StatusOK, gin.H{"usuarios": users})
}

func (h *handler) internalListRoles(c *gin.Context) {
	roles, err := h.service.ListDirectoryRoles(c.Request.Context())
	if err != nil {
		h.fail(c, err, "")
		return
	}
	c.JSON(http.StatusOK, gin.H{"roles": roles})
}

func (h *handler) internalGetUsuario(c *gin.Context) {
	user, err := h.service.GetDirectoryUser(c.Request.Context(), c.Param("sub"))
	if err != nil {
		h.fail(c, err, "El usuario no existe")
		return
	}
	c.JSON(http.StatusOK, gin.H{"usuario": user})
}

// RegisterInternalRoutes expone el directorio interno autenticado con el token
// servicio a servicio. No valida JWT de usuario porque también lo consume el
// procesador de alertas, que actúa sin sesión (RNF-19, RNF-21).
func RegisterInternalRoutes(router *gin.Engine, service AuthzService, token string, logger *slog.Logger) {
	h := &handler{service: service, logger: logger}
	internal := router.Group("/internal")
	internal.Use(internaltoken.Middleware(token, logger))
	{
		internal.GET("/usuarios", h.internalListUsuarios)
		internal.GET("/usuarios/:sub", h.internalGetUsuario)
		internal.GET("/roles", h.internalListRoles)
	}
}
