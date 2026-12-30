package authz

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
)

const (
	maxRequestBodyBytes      = 1 << 20
	maxAvatarMultipartBytes  = maxAvatarBytes + 64*1024
	maxAvatarMultipartMemory = maxAvatarBytes + 64*1024
)

type handler struct {
	service AuthzService
	logger  *slog.Logger
}

type meResponse struct {
	Sub      string    `json:"sub"`
	Email    string    `json:"email"`
	Nombre   string    `json:"nombre"`
	Estado   string    `json:"estado"`
	Avatar   *Avatar   `json:"avatar"`
	Roles    []RoleRef `json:"roles"`
	Permisos []string  `json:"permisos"`
	Message  string    `json:"message"`
}

type createUserRequest struct {
	Email  string   `json:"email"`
	Nombre string   `json:"nombre"`
	Roles  []string `json:"roles"`
}

type updateUserRequest struct {
	Email  string   `json:"email"`
	Nombre string   `json:"nombre"`
	Roles  []string `json:"roles"`
	Activo *bool    `json:"activo"`
}

type createRoleRequest struct {
	Nombre      string   `json:"nombre"`
	Descripcion string   `json:"descripcion"`
	Permisos    []string `json:"permisos"`
}

type updateRoleRequest struct {
	Nombre      string   `json:"nombre"`
	Descripcion string   `json:"descripcion"`
	Permisos    []string `json:"permisos"`
	Activo      *bool    `json:"activo"`
}

func (h *handler) me(c *gin.Context) {
	identity, ok := CurrentIdentity(c)
	if !ok {
		abortUnauthorized(c, "autenticación requerida")
		return
	}
	roles := identity.Roles
	if roles == nil {
		roles = []RoleRef{}
	}
	permisos := identity.Permisos
	if permisos == nil {
		permisos = []string{}
	}
	c.JSON(http.StatusOK, meResponse{
		Sub:      identity.Sub,
		Email:    identity.Email,
		Nombre:   identity.Nombre,
		Estado:   identity.Estado,
		Avatar:   identity.Avatar,
		Roles:    roles,
		Permisos: permisos,
		Message:  "usuario autenticado",
	})
}

func (h *handler) getOwnAvatar(c *gin.Context) {
	identity, ok := CurrentIdentity(c)
	if !ok {
		abortUnauthorized(c, "autenticación requerida")
		return
	}
	h.writeAvatar(c, identity.Sub)
}

func (h *handler) updateOwnAvatar(c *gin.Context) {
	identity, ok := CurrentIdentity(c)
	if !ok {
		abortUnauthorized(c, "autenticación requerida")
		return
	}
	data, err := readAvatarUpload(c)
	if err != nil {
		h.fail(c, err, "")
		return
	}
	avatar, err := h.service.UpdateAvatar(c.Request.Context(), identity.Sub, identity.Sub, data)
	if err != nil {
		h.fail(c, err, "Usuario no encontrado")
		return
	}
	c.JSON(http.StatusOK, avatar)
}

func (h *handler) getUserAvatar(c *gin.Context) {
	h.writeAvatar(c, c.Param("sub"))
}

func (h *handler) updateUserAvatar(c *gin.Context) {
	identity, ok := CurrentIdentity(c)
	if !ok {
		abortUnauthorized(c, "autenticación requerida")
		return
	}
	data, err := readAvatarUpload(c)
	if err != nil {
		h.fail(c, err, "")
		return
	}
	avatar, err := h.service.UpdateAvatar(c.Request.Context(), identity.Sub, c.Param("sub"), data)
	if err != nil {
		h.fail(c, err, "Usuario no encontrado")
		return
	}
	c.JSON(http.StatusOK, avatar)
}

func (h *handler) writeAvatar(c *gin.Context, sub string) {
	avatar, data, err := h.service.GetAvatar(c.Request.Context(), sub)
	if err != nil {
		h.fail(c, err, "El usuario no tiene avatar")
		return
	}
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Cache-Control", "private, no-store")
	c.Data(http.StatusOK, avatar.Mime, data)
}

// readAvatarUpload lee el archivo del campo «avatar» con un límite estricto de
// tamaño. El límite de bytes de la petición completa incluye el pequeño
// sobrehead de multipart/form-data.
func readAvatarUpload(c *gin.Context) ([]byte, error) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxAvatarMultipartBytes)
	if err := c.Request.ParseMultipartForm(maxAvatarMultipartMemory); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			return nil, ErrAvatarTooLarge
		}
		return nil, invalid("Debe enviar el avatar como multipart/form-data en el campo «avatar»")
	}
	if c.Request.MultipartForm != nil {
		defer func() { _ = c.Request.MultipartForm.RemoveAll() }()
	}
	file, header, err := c.Request.FormFile("avatar")
	if err != nil {
		return nil, invalid("Debe seleccionar una imagen en el campo «avatar»")
	}
	defer file.Close()
	if header.Size > maxAvatarBytes {
		return nil, ErrAvatarTooLarge
	}
	data, err := io.ReadAll(io.LimitReader(file, maxAvatarBytes+1))
	if err != nil {
		return nil, invalid("No se pudo leer el archivo del avatar")
	}
	if len(data) == 0 {
		return nil, invalid("El archivo del avatar está vacío")
	}
	if len(data) > maxAvatarBytes {
		return nil, ErrAvatarTooLarge
	}
	return data, nil
}

func (h *handler) listUsers(c *gin.Context) {
	users, err := h.service.ListUsers(c.Request.Context())
	if err != nil {
		h.fail(c, err, "No se pudo obtener el listado de usuarios")
		return
	}
	c.JSON(http.StatusOK, gin.H{"usuarios": users})
}

func (h *handler) createUser(c *gin.Context) {
	identity, ok := CurrentIdentity(c)
	if !ok {
		abortUnauthorized(c, "autenticación requerida")
		return
	}
	var req createUserRequest
	if err := decodeJSON(c, &req); err != nil {
		h.fail(c, err, "")
		return
	}
	user, err := h.service.CreateUser(c.Request.Context(), identity.Sub, CreateUserInput{
		Email:  req.Email,
		Nombre: req.Nombre,
		Roles:  req.Roles,
	})
	if err != nil {
		h.fail(c, err, "")
		return
	}
	c.JSON(http.StatusCreated, user)
}

func (h *handler) updateUser(c *gin.Context) {
	identity, ok := CurrentIdentity(c)
	if !ok {
		abortUnauthorized(c, "autenticación requerida")
		return
	}
	var req updateUserRequest
	if err := decodeJSON(c, &req); err != nil {
		h.fail(c, err, "")
		return
	}
	user, err := h.service.UpdateUser(c.Request.Context(), identity.Sub, c.Param("sub"), UpdateUserInput{
		Email:  req.Email,
		Nombre: req.Nombre,
		Roles:  req.Roles,
		Activo: req.Activo,
	})
	if err != nil {
		h.fail(c, err, "Usuario no encontrado")
		return
	}
	c.JSON(http.StatusOK, user)
}

func (h *handler) listRoles(c *gin.Context) {
	roles, err := h.service.ListRoles(c.Request.Context())
	if err != nil {
		h.fail(c, err, "")
		return
	}
	c.JSON(http.StatusOK, gin.H{"roles": roles})
}

func (h *handler) createRole(c *gin.Context) {
	var req createRoleRequest
	if err := decodeJSON(c, &req); err != nil {
		h.fail(c, err, "")
		return
	}
	role, err := h.service.CreateRole(c.Request.Context(), RoleInput{
		Nombre:      req.Nombre,
		Descripcion: req.Descripcion,
		Permisos:    req.Permisos,
	})
	if err != nil {
		h.fail(c, err, "")
		return
	}
	c.JSON(http.StatusCreated, role)
}

func (h *handler) updateRole(c *gin.Context) {
	var req updateRoleRequest
	if err := decodeJSON(c, &req); err != nil {
		h.fail(c, err, "")
		return
	}
	role, err := h.service.UpdateRole(c.Request.Context(), c.Param("id"), RoleInput{
		Nombre:      req.Nombre,
		Descripcion: req.Descripcion,
		Permisos:    req.Permisos,
		Activo:      req.Activo,
	})
	if err != nil {
		h.fail(c, err, "Rol no encontrado")
		return
	}
	c.JSON(http.StatusOK, role)
}

func (h *handler) listPermissions(c *gin.Context) {
	permissions, err := h.service.ListPermissions(c.Request.Context())
	if err != nil {
		h.fail(c, err, "")
		return
	}
	c.JSON(http.StatusOK, gin.H{"permisos": permissions})
}

func decodeJSON(c *gin.Context, dst any) error {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxRequestBodyBytes)
	decoder := json.NewDecoder(c.Request.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		return invalid("El cuerpo de la petición no es un JSON válido")
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		return invalid("El cuerpo debe contener un único objeto JSON")
	}
	return nil
}

func (h *handler) fail(c *gin.Context, err error, notFoundMessage string) {
	var validationErr *ValidationError
	switch {
	case errors.As(err, &validationErr):
		c.JSON(http.StatusBadRequest, gin.H{"error": validationErr.Message})
	case errors.Is(err, ErrNotFound):
		message := notFoundMessage
		if message == "" {
			message = "El recurso solicitado no existe"
		}
		c.JSON(http.StatusNotFound, gin.H{"error": message})
	case errors.Is(err, ErrAvatarNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "El usuario no tiene avatar"})
	case errors.Is(err, ErrAvatarTooLarge):
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": err.Error()})
	case errors.Is(err, ErrStorage):
		if h.logger != nil {
			h.logger.Warn("almacenamiento de imágenes no disponible", "error", err)
		}
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "El almacenamiento de imágenes no está disponible; inténtalo más tarde"})
	case errors.Is(err, ErrEmailExists),
		errors.Is(err, ErrRoleNameExists),
		errors.Is(err, ErrLastAdmin),
		errors.Is(err, ErrSystemRoleName),
		errors.Is(err, ErrSystemRoleDeactivate),
		errors.Is(err, ErrAdminPermissions),
		errors.Is(err, ErrReservedPermission):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	case errors.Is(err, ErrUpstream):
		if h.logger != nil {
			h.logger.Warn("operación rechazada porque la Admin API de Rauthy no está disponible", "error", err)
		}
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "El servicio de identidad no está disponible; inténtalo más tarde"})
	default:
		if h.logger != nil {
			h.logger.Error("error interno en authz-service", "error", err)
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error interno del servidor"})
	}
}
