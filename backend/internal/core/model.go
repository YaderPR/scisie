package core

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// Límites de longitud de los campos de los catálogos (en caracteres).
const (
	maxNombre         = 120
	maxEdificio       = 120
	maxPiso           = 40
	maxDescripcion    = 500
	maxNombreCompleto = 160
	maxCargo          = 120
)

var uuidPattern = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

// Errores de negocio del dominio de catálogos. Los handlers los traducen a
// códigos HTTP concretos; nunca se exponen errores internos de base de datos.
var (
	ErrNotFound             = errors.New("recurso no encontrado")
	ErrCategoriaExists      = errors.New("ya existe una categoría con ese nombre")
	ErrUbicacionExists      = errors.New("ya existe una ubicación con ese nombre en el edificio indicado")
	ErrDepartamentoExists   = errors.New("ya existe un departamento con ese nombre")
	ErrResponsableExists    = errors.New("ya existe un responsable con ese nombre en el departamento indicado")
	ErrDepartamentoNotFound = errors.New("el departamento seleccionado no existe")
	ErrDepartamentoInactivo = errors.New("el departamento seleccionado está inactivo")
)

// ValidationError representa una entrada inválida del cliente (HTTP 400).
type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string { return e.Message }

func invalid(message string) error { return &ValidationError{Message: message} }

// Categoria es una categoría o tipo de equipo (RF-12).
type Categoria struct {
	ID            string    `json:"id"`
	Nombre        string    `json:"nombre"`
	Descripcion   string    `json:"descripcion"`
	Activo        bool      `json:"activo"`
	CreadoEn      time.Time `json:"creado_en"`
	ActualizadoEn time.Time `json:"actualizado_en"`
}

// Ubicacion es una ubicación física dentro de la universidad (RF-13).
type Ubicacion struct {
	ID            string    `json:"id"`
	Nombre        string    `json:"nombre"`
	Edificio      string    `json:"edificio"`
	Piso          string    `json:"piso"`
	Descripcion   string    `json:"descripcion"`
	Activo        bool      `json:"activo"`
	CreadoEn      time.Time `json:"creado_en"`
	ActualizadoEn time.Time `json:"actualizado_en"`
}

// Departamento es una unidad organizativa de la universidad (RF-14).
type Departamento struct {
	ID            string    `json:"id"`
	Nombre        string    `json:"nombre"`
	Descripcion   string    `json:"descripcion"`
	Activo        bool      `json:"activo"`
	CreadoEn      time.Time `json:"creado_en"`
	ActualizadoEn time.Time `json:"actualizado_en"`
}

// Responsable es una persona encargada de equipos; no necesita ser usuario
// del sistema (RF-15).
type Responsable struct {
	ID                 string    `json:"id"`
	NombreCompleto     string    `json:"nombre_completo"`
	Cargo              string    `json:"cargo"`
	DepartamentoID     string    `json:"departamento_id"`
	DepartamentoNombre string    `json:"departamento_nombre"`
	Activo             bool      `json:"activo"`
	CreadoEn           time.Time `json:"creado_en"`
	ActualizadoEn      time.Time `json:"actualizado_en"`
}

// CategoriaInput son los datos validados de alta o edición de una categoría.
type CategoriaInput struct {
	Nombre      string
	Descripcion string
}

// UbicacionInput son los datos validados de alta o edición de una ubicación.
type UbicacionInput struct {
	Nombre      string
	Edificio    string
	Piso        string
	Descripcion string
}

// DepartamentoInput son los datos validados de alta o edición de un
// departamento.
type DepartamentoInput struct {
	Nombre      string
	Descripcion string
}

// ResponsableInput son los datos validados de alta o edición de un
// responsable.
type ResponsableInput struct {
	NombreCompleto string
	Cargo          string
	DepartamentoID string
}

func cleanRequired(raw, label string, max int) (string, error) {
	value := strings.TrimSpace(raw)
	if value == "" {
		return "", invalid(fmt.Sprintf("El campo «%s» es obligatorio", label))
	}
	return cleanLengthAndControl(value, label, max)
}

func cleanOptional(raw, label string, max int) (string, error) {
	value := strings.TrimSpace(raw)
	if value == "" {
		return "", nil
	}
	return cleanLengthAndControl(value, label, max)
}

func cleanLengthAndControl(value, label string, max int) (string, error) {
	if utf8.RuneCountInString(value) > max {
		return "", invalid(fmt.Sprintf("El campo «%s» no puede superar %d caracteres", label, max))
	}
	for _, r := range value {
		if unicode.IsControl(r) {
			return "", invalid(fmt.Sprintf("El campo «%s» contiene caracteres no permitidos", label))
		}
	}
	return value, nil
}

func normalizeUUID(raw string) (string, bool) {
	value := strings.ToLower(strings.TrimSpace(raw))
	if !uuidPattern.MatchString(value) {
		return "", false
	}
	return value, true
}

func validateCategoria(input CategoriaInput) (CategoriaInput, error) {
	nombre, err := cleanRequired(input.Nombre, "nombre", maxNombre)
	if err != nil {
		return CategoriaInput{}, err
	}
	descripcion, err := cleanOptional(input.Descripcion, "descripción", maxDescripcion)
	if err != nil {
		return CategoriaInput{}, err
	}
	return CategoriaInput{Nombre: nombre, Descripcion: descripcion}, nil
}

func validateUbicacion(input UbicacionInput) (UbicacionInput, error) {
	nombre, err := cleanRequired(input.Nombre, "nombre", maxNombre)
	if err != nil {
		return UbicacionInput{}, err
	}
	edificio, err := cleanRequired(input.Edificio, "edificio", maxEdificio)
	if err != nil {
		return UbicacionInput{}, err
	}
	piso, err := cleanOptional(input.Piso, "piso", maxPiso)
	if err != nil {
		return UbicacionInput{}, err
	}
	descripcion, err := cleanOptional(input.Descripcion, "descripción", maxDescripcion)
	if err != nil {
		return UbicacionInput{}, err
	}
	return UbicacionInput{Nombre: nombre, Edificio: edificio, Piso: piso, Descripcion: descripcion}, nil
}

func validateDepartamento(input DepartamentoInput) (DepartamentoInput, error) {
	nombre, err := cleanRequired(input.Nombre, "nombre", maxNombre)
	if err != nil {
		return DepartamentoInput{}, err
	}
	descripcion, err := cleanOptional(input.Descripcion, "descripción", maxDescripcion)
	if err != nil {
		return DepartamentoInput{}, err
	}
	return DepartamentoInput{Nombre: nombre, Descripcion: descripcion}, nil
}

func validateResponsable(input ResponsableInput) (ResponsableInput, error) {
	nombreCompleto, err := cleanRequired(input.NombreCompleto, "nombre completo", maxNombreCompleto)
	if err != nil {
		return ResponsableInput{}, err
	}
	cargo, err := cleanRequired(input.Cargo, "cargo", maxCargo)
	if err != nil {
		return ResponsableInput{}, err
	}
	departamentoID, ok := normalizeUUID(input.DepartamentoID)
	if !ok {
		return ResponsableInput{}, invalid("Debes seleccionar un departamento válido")
	}
	return ResponsableInput{
		NombreCompleto: nombreCompleto,
		Cargo:          cargo,
		DepartamentoID: departamentoID,
	}, nil
}
