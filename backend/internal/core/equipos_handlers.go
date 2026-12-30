package core

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

type equiposHandler struct {
	service EquiposService
	logger  *slog.Logger
}

type equipoRequest struct {
	CodigoPatrimonial         string `json:"codigo_patrimonial"`
	Nombre                    string `json:"nombre"`
	CategoriaID               string `json:"categoria_id"`
	Marca                     string `json:"marca"`
	Modelo                    string `json:"modelo"`
	Estado                    string `json:"estado"`
	UbicacionID               string `json:"ubicacion_id"`
	DepartamentoID            string `json:"departamento_id"`
	ResponsableID             string `json:"responsable_id"`
	FechaAdquisicion          string `json:"fecha_adquisicion"`
	FechaFinGarantia          string `json:"fecha_fin_garantia"`
	FechaProximoMantenimiento string `json:"fecha_proximo_mantenimiento"`
	Observaciones             string `json:"observaciones"`
}

type bajaEquipoRequest struct {
	Confirmar bool `json:"confirmar"`
}

type observacionEquipoRequest struct {
	Observaciones string `json:"observaciones"`
}

func (req equipoRequest) toInput() EquipoInput {
	return EquipoInput{
		CodigoPatrimonial:         req.CodigoPatrimonial,
		Nombre:                    req.Nombre,
		CategoriaID:               req.CategoriaID,
		Marca:                     req.Marca,
		Modelo:                    req.Modelo,
		Estado:                    req.Estado,
		UbicacionID:               req.UbicacionID,
		DepartamentoID:            req.DepartamentoID,
		ResponsableID:             req.ResponsableID,
		FechaAdquisicion:          req.FechaAdquisicion,
		FechaFinGarantia:          req.FechaFinGarantia,
		FechaProximoMantenimiento: req.FechaProximoMantenimiento,
		Observaciones:             req.Observaciones,
	}
}

func requireActor(c *gin.Context) (string, bool) {
	identity, ok := CurrentIdentity(c)
	if !ok || identity == nil || strings.TrimSpace(identity.Sub) == "" {
		abortUnauthorized(c, "autenticación requerida")
		return "", false
	}
	return identity.Sub, true
}

func (h *equiposHandler) listEquipos(c *gin.Context) {
	filter, err := parseEquipoListFilter(c.Request.URL.Query())
	if err != nil {
		h.fail(c, err, "")
		return
	}
	page, err := h.service.ListEquipos(c.Request.Context(), filter)
	if err != nil {
		h.fail(c, err, "")
		return
	}
	c.JSON(http.StatusOK, page)
}

func (h *equiposHandler) getEquipo(c *gin.Context) {
	item, err := h.service.GetEquipo(c.Request.Context(), c.Param("id"))
	if err != nil {
		h.fail(c, err, "El equipo no existe")
		return
	}
	c.JSON(http.StatusOK, item)
}

func (h *equiposHandler) createEquipo(c *gin.Context) {
	actorSub, ok := requireActor(c)
	if !ok {
		return
	}
	var req equipoRequest
	if err := decodeJSON(c, &req); err != nil {
		h.fail(c, err, "")
		return
	}
	item, err := h.service.CreateEquipo(c.Request.Context(), req.toInput(), actorSub)
	if err != nil {
		h.fail(c, err, "")
		return
	}
	c.JSON(http.StatusCreated, item)
}

func (h *equiposHandler) updateEquipo(c *gin.Context) {
	actorSub, ok := requireActor(c)
	if !ok {
		return
	}
	var req equipoRequest
	if err := decodeJSON(c, &req); err != nil {
		h.fail(c, err, "")
		return
	}
	item, err := h.service.UpdateEquipo(c.Request.Context(), c.Param("id"), req.toInput(), actorSub)
	if err != nil {
		h.fail(c, err, "El equipo no existe")
		return
	}
	c.JSON(http.StatusOK, item)
}

func (h *equiposHandler) darDeBaja(c *gin.Context) {
	actorSub, ok := requireActor(c)
	if !ok {
		return
	}
	var req bajaEquipoRequest
	if err := decodeJSON(c, &req); err != nil {
		h.fail(c, err, "")
		return
	}
	if !req.Confirmar {
		h.fail(c, invalid("Debes confirmar la baja del equipo"), "")
		return
	}
	item, err := h.service.DarDeBajaEquipo(c.Request.Context(), c.Param("id"), actorSub)
	if err != nil {
		h.fail(c, err, "El equipo no existe")
		return
	}
	c.JSON(http.StatusOK, item)
}

func (h *equiposHandler) agregarObservacion(c *gin.Context) {
	actorSub, ok := requireActor(c)
	if !ok {
		return
	}
	var req observacionEquipoRequest
	if err := decodeJSON(c, &req); err != nil {
		h.fail(c, err, "")
		return
	}
	item, err := h.service.AgregarObservacion(c.Request.Context(), c.Param("id"), req.Observaciones, actorSub)
	if err != nil {
		h.fail(c, err, "El equipo no existe")
		return
	}
	c.JSON(http.StatusCreated, item)
}

func (h *equiposHandler) listMovimientos(c *gin.Context) {
	filter, err := parseMovimientoListFilter(c.Request.URL.Query())
	if err != nil {
		h.fail(c, err, "")
		return
	}
	page, err := h.service.ListMovimientos(c.Request.Context(), c.Param("id"), filter)
	if err != nil {
		h.fail(c, err, "El equipo no existe")
		return
	}
	c.JSON(http.StatusOK, page)
}

func (h *equiposHandler) fail(c *gin.Context, err error, notFoundMessage string) {
	var validationErr *ValidationError
	switch {
	case errors.As(err, &validationErr):
		c.JSON(http.StatusBadRequest, gin.H{"error": validationErr.Message})
	case errors.Is(err, ErrEquipoNotFound):
		message := notFoundMessage
		if message == "" {
			message = "El equipo no existe"
		}
		c.JSON(http.StatusNotFound, gin.H{"error": message})
	case errors.Is(err, ErrEquipoExists):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	case errors.Is(err, ErrEquipoDadoDeBaja), errors.Is(err, ErrEquipoYaDadoDeBaja):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	case errors.Is(err, ErrCategoriaNotFound), errors.Is(err, ErrCategoriaInactiva),
		errors.Is(err, ErrUbicacionNotFound), errors.Is(err, ErrUbicacionInactiva),
		errors.Is(err, ErrDepartamentoNotFound), errors.Is(err, ErrDepartamentoInactivo),
		errors.Is(err, ErrResponsableNotFound), errors.Is(err, ErrResponsableInactivo),
		errors.Is(err, ErrResponsableDepartamento):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	default:
		if h.logger != nil {
			h.logger.Error("error interno en core-api", "error", err)
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error interno del servidor"})
	}
}
