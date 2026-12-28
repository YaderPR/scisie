package core

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
)

const maxRequestBodyBytes = 1 << 20

type handler struct {
	service CatalogService
	logger  *slog.Logger
}

type categoriaRequest struct {
	Nombre      string `json:"nombre"`
	Descripcion string `json:"descripcion"`
}

type categoriaUpdateRequest struct {
	Nombre      string `json:"nombre"`
	Descripcion string `json:"descripcion"`
	Activo      *bool  `json:"activo"`
}

type ubicacionRequest struct {
	Nombre      string `json:"nombre"`
	Edificio    string `json:"edificio"`
	Piso        string `json:"piso"`
	Descripcion string `json:"descripcion"`
}

type ubicacionUpdateRequest struct {
	Nombre      string `json:"nombre"`
	Edificio    string `json:"edificio"`
	Piso        string `json:"piso"`
	Descripcion string `json:"descripcion"`
	Activo      *bool  `json:"activo"`
}

type departamentoRequest struct {
	Nombre      string `json:"nombre"`
	Descripcion string `json:"descripcion"`
}

type departamentoUpdateRequest struct {
	Nombre      string `json:"nombre"`
	Descripcion string `json:"descripcion"`
	Activo      *bool  `json:"activo"`
}

type responsableRequest struct {
	NombreCompleto string `json:"nombre_completo"`
	Cargo          string `json:"cargo"`
	DepartamentoID string `json:"departamento_id"`
}

type responsableUpdateRequest struct {
	NombreCompleto string `json:"nombre_completo"`
	Cargo          string `json:"cargo"`
	DepartamentoID string `json:"departamento_id"`
	Activo         *bool  `json:"activo"`
}

// --- Categorías ---

func (h *handler) listCategorias(c *gin.Context) {
	items, err := h.service.ListCategorias(c.Request.Context())
	if err != nil {
		h.fail(c, err, "")
		return
	}
	c.JSON(http.StatusOK, gin.H{"categorias": items})
}

func (h *handler) createCategoria(c *gin.Context) {
	var req categoriaRequest
	if err := decodeJSON(c, &req); err != nil {
		h.fail(c, err, "")
		return
	}
	item, err := h.service.CreateCategoria(c.Request.Context(), CategoriaInput{
		Nombre:      req.Nombre,
		Descripcion: req.Descripcion,
	})
	if err != nil {
		h.fail(c, err, "")
		return
	}
	c.JSON(http.StatusCreated, item)
}

func (h *handler) updateCategoria(c *gin.Context) {
	var req categoriaUpdateRequest
	if err := decodeJSON(c, &req); err != nil {
		h.fail(c, err, "")
		return
	}
	if req.Activo == nil {
		h.fail(c, invalid("El campo «activo» es obligatorio"), "")
		return
	}
	item, err := h.service.UpdateCategoria(c.Request.Context(), c.Param("id"), CategoriaInput{
		Nombre:      req.Nombre,
		Descripcion: req.Descripcion,
	}, *req.Activo)
	if err != nil {
		h.fail(c, err, "La categoría no existe")
		return
	}
	c.JSON(http.StatusOK, item)
}

// --- Ubicaciones ---

func (h *handler) listUbicaciones(c *gin.Context) {
	items, err := h.service.ListUbicaciones(c.Request.Context())
	if err != nil {
		h.fail(c, err, "")
		return
	}
	c.JSON(http.StatusOK, gin.H{"ubicaciones": items})
}

func (h *handler) createUbicacion(c *gin.Context) {
	var req ubicacionRequest
	if err := decodeJSON(c, &req); err != nil {
		h.fail(c, err, "")
		return
	}
	item, err := h.service.CreateUbicacion(c.Request.Context(), UbicacionInput{
		Nombre:      req.Nombre,
		Edificio:    req.Edificio,
		Piso:        req.Piso,
		Descripcion: req.Descripcion,
	})
	if err != nil {
		h.fail(c, err, "")
		return
	}
	c.JSON(http.StatusCreated, item)
}

func (h *handler) updateUbicacion(c *gin.Context) {
	var req ubicacionUpdateRequest
	if err := decodeJSON(c, &req); err != nil {
		h.fail(c, err, "")
		return
	}
	if req.Activo == nil {
		h.fail(c, invalid("El campo «activo» es obligatorio"), "")
		return
	}
	item, err := h.service.UpdateUbicacion(c.Request.Context(), c.Param("id"), UbicacionInput{
		Nombre:      req.Nombre,
		Edificio:    req.Edificio,
		Piso:        req.Piso,
		Descripcion: req.Descripcion,
	}, *req.Activo)
	if err != nil {
		h.fail(c, err, "La ubicación no existe")
		return
	}
	c.JSON(http.StatusOK, item)
}

// --- Departamentos ---

func (h *handler) listDepartamentos(c *gin.Context) {
	items, err := h.service.ListDepartamentos(c.Request.Context())
	if err != nil {
		h.fail(c, err, "")
		return
	}
	c.JSON(http.StatusOK, gin.H{"departamentos": items})
}

func (h *handler) createDepartamento(c *gin.Context) {
	var req departamentoRequest
	if err := decodeJSON(c, &req); err != nil {
		h.fail(c, err, "")
		return
	}
	item, err := h.service.CreateDepartamento(c.Request.Context(), DepartamentoInput{
		Nombre:      req.Nombre,
		Descripcion: req.Descripcion,
	})
	if err != nil {
		h.fail(c, err, "")
		return
	}
	c.JSON(http.StatusCreated, item)
}

func (h *handler) updateDepartamento(c *gin.Context) {
	var req departamentoUpdateRequest
	if err := decodeJSON(c, &req); err != nil {
		h.fail(c, err, "")
		return
	}
	if req.Activo == nil {
		h.fail(c, invalid("El campo «activo» es obligatorio"), "")
		return
	}
	item, err := h.service.UpdateDepartamento(c.Request.Context(), c.Param("id"), DepartamentoInput{
		Nombre:      req.Nombre,
		Descripcion: req.Descripcion,
	}, *req.Activo)
	if err != nil {
		h.fail(c, err, "El departamento no existe")
		return
	}
	c.JSON(http.StatusOK, item)
}

// --- Responsables ---

func (h *handler) listResponsables(c *gin.Context) {
	items, err := h.service.ListResponsables(c.Request.Context())
	if err != nil {
		h.fail(c, err, "")
		return
	}
	c.JSON(http.StatusOK, gin.H{"responsables": items})
}

func (h *handler) createResponsable(c *gin.Context) {
	var req responsableRequest
	if err := decodeJSON(c, &req); err != nil {
		h.fail(c, err, "")
		return
	}
	item, err := h.service.CreateResponsable(c.Request.Context(), ResponsableInput{
		NombreCompleto: req.NombreCompleto,
		Cargo:          req.Cargo,
		DepartamentoID: req.DepartamentoID,
	})
	if err != nil {
		h.fail(c, err, "")
		return
	}
	c.JSON(http.StatusCreated, item)
}

func (h *handler) updateResponsable(c *gin.Context) {
	var req responsableUpdateRequest
	if err := decodeJSON(c, &req); err != nil {
		h.fail(c, err, "")
		return
	}
	if req.Activo == nil {
		h.fail(c, invalid("El campo «activo» es obligatorio"), "")
		return
	}
	item, err := h.service.UpdateResponsable(c.Request.Context(), c.Param("id"), ResponsableInput{
		NombreCompleto: req.NombreCompleto,
		Cargo:          req.Cargo,
		DepartamentoID: req.DepartamentoID,
	}, *req.Activo)
	if err != nil {
		h.fail(c, err, "El responsable no existe")
		return
	}
	c.JSON(http.StatusOK, item)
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
	case errors.Is(err, ErrDepartamentoNotFound), errors.Is(err, ErrDepartamentoInactivo):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case errors.Is(err, ErrCategoriaExists),
		errors.Is(err, ErrUbicacionExists),
		errors.Is(err, ErrDepartamentoExists),
		errors.Is(err, ErrResponsableExists):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	default:
		if h.logger != nil {
			h.logger.Error("error interno en core-api", "error", err)
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error interno del servidor"})
	}
}
