package communications

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

const maxRequestBodyBytes = 1 << 20

type handler struct {
	service *Service
	logger  *slog.Logger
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

func queryInt(c *gin.Context, key string) (int, error) {
	raw := strings.TrimSpace(c.Query(key))
	if raw == "" {
		return 0, nil
	}
	value, err := strconv.Atoi(raw)
	if err != nil || value < 1 {
		return 0, invalid("El parámetro «" + key + "» debe ser un entero positivo")
	}
	return value, nil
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
	case errors.Is(err, ErrSelfRecipient):
		c.JSON(http.StatusBadRequest, gin.H{"error": "No puedes enviarte un mensaje a ti mismo"})
	case errors.Is(err, ErrRecipientInactive):
		c.JSON(http.StatusConflict, gin.H{"error": "El destinatario ya no está activo; el mensaje no se envió"})
	case errors.Is(err, ErrNoRecipients):
		c.JSON(http.StatusConflict, gin.H{"error": "No hay destinatarios activos para el comunicado"})
	case errors.Is(err, ErrUpstream):
		if h.logger != nil {
			h.logger.Warn("dependencia interna no disponible", "error", err)
		}
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Un servicio interno no está disponible; inténtalo más tarde"})
	default:
		if h.logger != nil {
			h.logger.Error("error interno en communication-service", "error", err)
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error interno del servidor"})
	}
}

// --- Notificaciones ---

func (h *handler) listNotificaciones(c *gin.Context) {
	identity, ok := CurrentIdentity(c)
	if !ok {
		abortUnauthorized(c, "autenticación requerida")
		return
	}
	page, err := queryInt(c, "pagina")
	if err != nil {
		h.fail(c, err, "")
		return
	}
	pageSize, err := queryInt(c, "por_pagina")
	if err != nil {
		h.fail(c, err, "")
		return
	}
	result, err := h.service.ListNotificaciones(c.Request.Context(), identity.Sub, NotificacionFilter{
		Page:     page,
		PageSize: pageSize,
		Tipo:     c.Query("tipo"),
		Desde:    c.Query("desde"),
		Hasta:    c.Query("hasta"),
	})
	if err != nil {
		h.fail(c, err, "")
		return
	}
	c.JSON(http.StatusOK, result)
}

type notificationReadRequest struct {
	Leida *bool `json:"leida"`
}

func (h *handler) setNotificationRead(c *gin.Context) {
	identity, ok := CurrentIdentity(c)
	if !ok {
		abortUnauthorized(c, "autenticación requerida")
		return
	}
	var req notificationReadRequest
	if err := decodeJSON(c, &req); err != nil {
		h.fail(c, err, "")
		return
	}
	if req.Leida == nil {
		h.fail(c, invalid("El campo «leida» es obligatorio"), "")
		return
	}
	item, err := h.service.SetNotificationRead(c.Request.Context(), identity.Sub, c.Param("id"), *req.Leida)
	if err != nil {
		h.fail(c, err, "La notificación no existe")
		return
	}
	c.JSON(http.StatusOK, item)
}

func (h *handler) contadores(c *gin.Context) {
	identity, ok := CurrentIdentity(c)
	if !ok {
		abortUnauthorized(c, "autenticación requerida")
		return
	}
	notifs, err := h.service.UnreadNotifications(c.Request.Context(), identity.Sub)
	if err != nil {
		h.fail(c, err, "")
		return
	}
	messages, err := h.service.UnreadMessages(c.Request.Context(), identity.Sub)
	if err != nil {
		h.fail(c, err, "")
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"notificaciones_no_leidas": notifs,
		"mensajes_no_leidos":       messages,
	})
}

// --- Preferencias ---

func (h *handler) getPreferencias(c *gin.Context) {
	identity, ok := CurrentIdentity(c)
	if !ok {
		abortUnauthorized(c, "autenticación requerida")
		return
	}
	prefs, err := h.service.GetPreferences(c.Request.Context(), identity.Sub)
	if err != nil {
		h.fail(c, err, "")
		return
	}
	c.JSON(http.StatusOK, prefs)
}

func (h *handler) updatePreferencias(c *gin.Context) {
	identity, ok := CurrentIdentity(c)
	if !ok {
		abortUnauthorized(c, "autenticación requerida")
		return
	}
	var req PreferenciasInput
	if err := decodeJSON(c, &req); err != nil {
		h.fail(c, err, "")
		return
	}
	prefs, err := h.service.UpdatePreferences(c.Request.Context(), identity.Sub, req)
	if err != nil {
		h.fail(c, err, "")
		return
	}
	c.JSON(http.StatusOK, prefs)
}

// --- Directorio ---

func (h *handler) listDirectorioUsuarios(c *gin.Context) {
	users, err := h.service.ListDirectoryUsers(c.Request.Context())
	if err != nil {
		h.fail(c, err, "")
		return
	}
	c.JSON(http.StatusOK, gin.H{"usuarios": users})
}

func (h *handler) listDirectorioRoles(c *gin.Context) {
	roles, err := h.service.ListDirectoryRoles(c.Request.Context())
	if err != nil {
		h.fail(c, err, "")
		return
	}
	c.JSON(http.StatusOK, gin.H{"roles": roles})
}

// --- Plantillas y entregas (administración) ---

func (h *handler) listPlantillas(c *gin.Context) {
	items, err := h.service.ListPlantillas(c.Request.Context())
	if err != nil {
		h.fail(c, err, "")
		return
	}
	c.JSON(http.StatusOK, gin.H{"plantillas": items})
}

func (h *handler) updatePlantilla(c *gin.Context) {
	identity, ok := CurrentIdentity(c)
	if !ok {
		abortUnauthorized(c, "autenticación requerida")
		return
	}
	var req PlantillaCorreoInput
	if err := decodeJSON(c, &req); err != nil {
		h.fail(c, err, "")
		return
	}
	item, err := h.service.UpdatePlantilla(c.Request.Context(), c.Param("clave"), req, identity.Sub)
	if err != nil {
		h.fail(c, err, "La plantilla no existe")
		return
	}
	c.JSON(http.StatusOK, item)
}

func (h *handler) listEntregas(c *gin.Context) {
	page, err := queryInt(c, "pagina")
	if err != nil {
		h.fail(c, err, "")
		return
	}
	pageSize, err := queryInt(c, "por_pagina")
	if err != nil {
		h.fail(c, err, "")
		return
	}
	result, err := h.service.ListEntregas(c.Request.Context(), page, pageSize)
	if err != nil {
		h.fail(c, err, "")
		return
	}
	c.JSON(http.StatusOK, result)
}

// --- Comunicados ---

func (h *handler) listComunicados(c *gin.Context) {
	page, err := queryInt(c, "pagina")
	if err != nil {
		h.fail(c, err, "")
		return
	}
	pageSize, err := queryInt(c, "por_pagina")
	if err != nil {
		h.fail(c, err, "")
		return
	}
	result, err := h.service.ListComunicados(c.Request.Context(), page, pageSize)
	if err != nil {
		h.fail(c, err, "")
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *handler) publishComunicado(c *gin.Context) {
	identity, ok := CurrentIdentity(c)
	if !ok {
		abortUnauthorized(c, "autenticación requerida")
		return
	}
	var req ComunicadoInput
	if err := decodeJSON(c, &req); err != nil {
		h.fail(c, err, "")
		return
	}
	result, err := h.service.PublishComunicado(c.Request.Context(), req, identity.Sub)
	if err != nil {
		h.fail(c, err, "")
		return
	}
	c.JSON(http.StatusCreated, result)
}

// --- Mensajería ---

func (h *handler) listMensajes(c *gin.Context) {
	identity, ok := CurrentIdentity(c)
	if !ok {
		abortUnauthorized(c, "autenticación requerida")
		return
	}
	page, err := queryInt(c, "pagina")
	if err != nil {
		h.fail(c, err, "")
		return
	}
	pageSize, err := queryInt(c, "por_pagina")
	if err != nil {
		h.fail(c, err, "")
		return
	}
	result, err := h.service.ListHilos(c.Request.Context(), identity.Sub, c.Query("carpeta"), page, pageSize)
	if err != nil {
		h.fail(c, err, "")
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *handler) createHilo(c *gin.Context) {
	identity, ok := CurrentIdentity(c)
	if !ok {
		abortUnauthorized(c, "autenticación requerida")
		return
	}
	var req CrearHiloInput
	if err := decodeJSON(c, &req); err != nil {
		h.fail(c, err, "")
		return
	}
	result, err := h.service.CreateHilo(c.Request.Context(), identity, req)
	if err != nil {
		h.fail(c, err, "")
		return
	}
	c.JSON(http.StatusCreated, result)
}

func (h *handler) getHilo(c *gin.Context) {
	identity, ok := CurrentIdentity(c)
	if !ok {
		abortUnauthorized(c, "autenticación requerida")
		return
	}
	result, err := h.service.GetHilo(c.Request.Context(), identity.Sub, c.Param("id"))
	if err != nil {
		h.fail(c, err, "El hilo de mensajes no existe")
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *handler) responderHilo(c *gin.Context) {
	identity, ok := CurrentIdentity(c)
	if !ok {
		abortUnauthorized(c, "autenticación requerida")
		return
	}
	var req ResponderInput
	if err := decodeJSON(c, &req); err != nil {
		h.fail(c, err, "")
		return
	}
	result, err := h.service.ReplyHilo(c.Request.Context(), identity, c.Param("id"), req)
	if err != nil {
		h.fail(c, err, "El hilo de mensajes no existe")
		return
	}
	c.JSON(http.StatusCreated, result)
}
