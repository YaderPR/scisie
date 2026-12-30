package core

import (
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Estados de un equipo (RF-16).
const (
	EstadoOperativo    = "operativo"
	EstadoEnReparacion = "en_reparacion"
	EstadoEnAlmacen    = "en_almacen"
	EstadoDadoDeBaja   = "dado_de_baja"
)

// Límites de longitud de los campos de equipos y movimientos.
const (
	maxCodigoPatrimonial     = 80
	maxNombreEquipo          = 160
	maxMarca                 = 120
	maxModelo                = 120
	maxObservacionesEquipo   = 2000
	maxObservacionMovimiento = 1000
	maxBusquedaEquipo        = 120
	defaultEquipoPageSize    = 10
	maxEquipoPageSize        = 100
)

var estadosEquipo = map[string]string{
	EstadoOperativo:    "Operativo",
	EstadoEnReparacion: "En reparación",
	EstadoEnAlmacen:    "En almacén",
	EstadoDadoDeBaja:   "Dado de baja",
}

var tiposMovimiento = map[string]string{
	"estado":       "Estado",
	"ubicacion":    "Ubicación",
	"departamento": "Departamento",
	"responsable":  "Responsable",
	"observacion":  "Observación",
}

// equipoSortExpressions asocia cada columna visible ordenable con las
// expresiones SQL permitidas. El repositorio solo usa estas cadenas fijas;
// nunca concatena el parámetro recibido del cliente.
var equipoSortExpressions = map[string][]string{
	"codigo_patrimonial":   {"lower(e.codigo_patrimonial)"},
	"nombre":               {"lower(e.nombre)"},
	"categoria":            {"lower(c.nombre)"},
	"marca":                {"lower(COALESCE(e.marca, ''))"},
	"modelo":               {"lower(COALESCE(e.modelo, ''))"},
	"estado":               {"e.estado"},
	"ubicacion":            {"lower(u.edificio)", "lower(u.nombre)"},
	"departamento":         {"lower(d.nombre)"},
	"responsable":          {"lower(r.nombre_completo)"},
	"fecha_adquisicion":    {"e.fecha_adquisicion"},
	"ultimo_movimiento_en": {"e.ultimo_movimiento_en"},
}

// Errores de negocio del dominio de equipos.
var (
	ErrEquipoExists            = errors.New("ya existe un equipo con ese código patrimonial")
	ErrEquipoNotFound          = errors.New("el equipo no existe")
	ErrEquipoDadoDeBaja        = errors.New("el equipo está dado de baja y no puede modificarse")
	ErrEquipoYaDadoDeBaja      = errors.New("el equipo ya está dado de baja")
	ErrCategoriaNotFound       = errors.New("la categoría seleccionada no existe")
	ErrCategoriaInactiva       = errors.New("la categoría seleccionada está inactiva")
	ErrUbicacionNotFound       = errors.New("la ubicación seleccionada no existe")
	ErrUbicacionInactiva       = errors.New("la ubicación seleccionada está inactiva")
	ErrResponsableNotFound     = errors.New("el responsable seleccionado no existe")
	ErrResponsableInactivo     = errors.New("el responsable seleccionado está inactivo")
	ErrResponsableDepartamento = errors.New("el responsable seleccionado no pertenece al departamento indicado")
)

// Equipo representa un equipo informático del inventario (RF-06, RF-11).
type Equipo struct {
	ID                        string     `json:"id"`
	CodigoPatrimonial         string     `json:"codigo_patrimonial"`
	Nombre                    string     `json:"nombre"`
	CategoriaID               string     `json:"categoria_id"`
	CategoriaNombre           string     `json:"categoria_nombre"`
	CategoriaActiva           bool       `json:"categoria_activa"`
	Marca                     string     `json:"marca"`
	Modelo                    string     `json:"modelo"`
	Estado                    string     `json:"estado"`
	UbicacionID               string     `json:"ubicacion_id"`
	UbicacionNombre           string     `json:"ubicacion_nombre"`
	UbicacionEdificio         string     `json:"ubicacion_edificio"`
	UbicacionActiva           bool       `json:"ubicacion_activa"`
	DepartamentoID            string     `json:"departamento_id"`
	DepartamentoNombre        string     `json:"departamento_nombre"`
	DepartamentoActivo        bool       `json:"departamento_activo"`
	ResponsableID             string     `json:"responsable_id"`
	ResponsableNombre         string     `json:"responsable_nombre"`
	ResponsableActivo         bool       `json:"responsable_activo"`
	ResponsableDepartamentoID string     `json:"-"`
	FechaAdquisicion          string     `json:"fecha_adquisicion"`
	FechaFinGarantia          string     `json:"fecha_fin_garantia"`
	FechaProximoMantenimiento string     `json:"fecha_proximo_mantenimiento"`
	Observaciones             string     `json:"observaciones"`
	UltimoMovimientoEn        *time.Time `json:"ultimo_movimiento_en"`
	CreadoPorSub              string     `json:"creado_por_sub"`
	ActualizadoPorSub         string     `json:"actualizado_por_sub"`
	CreadoEn                  time.Time  `json:"creado_en"`
	ActualizadoEn             time.Time  `json:"actualizado_en"`
}

// Movimiento es un registro del historial de un equipo (RF-17 a RF-19).
type Movimiento struct {
	ID            string    `json:"id"`
	EquipoID      string    `json:"equipo_id"`
	Tipo          string    `json:"tipo"`
	ValorAnterior string    `json:"valor_anterior"`
	ValorNuevo    string    `json:"valor_nuevo"`
	Observaciones string    `json:"observaciones"`
	UsuarioSub    string    `json:"usuario_sub"`
	CreadoEn      time.Time `json:"creado_en"`
}

// EquipoInput son los datos validados de alta o edición de un equipo.
type EquipoInput struct {
	CodigoPatrimonial         string
	Nombre                    string
	CategoriaID               string
	Marca                     string
	Modelo                    string
	Estado                    string
	UbicacionID               string
	DepartamentoID            string
	ResponsableID             string
	FechaAdquisicion          string
	FechaFinGarantia          string
	FechaProximoMantenimiento string
	Observaciones             string
}

// EquipoListFilter agrupa búsqueda, filtros combinables, orden y paginación
// del listado de equipos (RF-09, RF-10). Page y PageSize ya llegan validados.
type EquipoListFilter struct {
	Search         string
	CategoriaID    string
	Estado         string
	UbicacionID    string
	DepartamentoID string
	ResponsableID  string
	Page           int
	PageSize       int
	Sort           string
	Direction      string
}

// MovimientoListFilter agrupa los filtros del historial (RF-19).
type MovimientoListFilter struct {
	Tipo     string
	Desde    string
	Hasta    string
	Page     int
	PageSize int
}

// EquipoPage es una página del listado de equipos.
type EquipoPage struct {
	Equipos      []Equipo `json:"equipos"`
	Total        int64    `json:"total"`
	Pagina       int      `json:"pagina"`
	PorPagina    int      `json:"por_pagina"`
	TotalPaginas int      `json:"total_paginas"`
}

// MovimientoPage es una página del historial de un equipo.
type MovimientoPage struct {
	Movimientos  []Movimiento `json:"movimientos"`
	Total        int64        `json:"total"`
	Pagina       int          `json:"pagina"`
	PorPagina    int          `json:"por_pagina"`
	TotalPaginas int          `json:"total_paginas"`
}

func estadoLabel(code string) string {
	if label, ok := estadosEquipo[code]; ok {
		return label
	}
	return code
}

func valorResponsable(nombre string) string {
	nombre = strings.TrimSpace(nombre)
	if nombre == "" {
		return "Sin responsable"
	}
	return nombre
}

func formatUbicacion(nombre, edificio string) string {
	nombre = strings.TrimSpace(nombre)
	edificio = strings.TrimSpace(edificio)
	if edificio == "" {
		return nombre
	}
	return nombre + " (" + edificio + ")"
}

func normalizeDate(raw, label string) (string, error) {
	value := strings.TrimSpace(raw)
	if value == "" {
		return "", nil
	}
	parsed, err := time.Parse("2006-01-02", value)
	if err != nil || parsed.Format("2006-01-02") != value {
		return "", invalid(fmt.Sprintf("El campo «%s» debe tener el formato AAAA-MM-DD", label))
	}
	return value, nil
}

func validateEquipoInput(input EquipoInput) (EquipoInput, error) {
	codigo, err := cleanRequired(input.CodigoPatrimonial, "código patrimonial", maxCodigoPatrimonial)
	if err != nil {
		return EquipoInput{}, err
	}
	nombre, err := cleanRequired(input.Nombre, "nombre", maxNombreEquipo)
	if err != nil {
		return EquipoInput{}, err
	}
	categoriaID, ok := normalizeUUID(input.CategoriaID)
	if !ok {
		return EquipoInput{}, invalid("Debes seleccionar una categoría válida")
	}
	ubicacionID, ok := normalizeUUID(input.UbicacionID)
	if !ok {
		return EquipoInput{}, invalid("Debes seleccionar una ubicación válida")
	}
	departamentoID, ok := normalizeUUID(input.DepartamentoID)
	if !ok {
		return EquipoInput{}, invalid("Debes seleccionar un departamento válido")
	}
	responsableID := ""
	if strings.TrimSpace(input.ResponsableID) != "" {
		responsableID, ok = normalizeUUID(input.ResponsableID)
		if !ok {
			return EquipoInput{}, invalid("Debes seleccionar un responsable válido")
		}
	}

	estado := strings.ToLower(strings.TrimSpace(input.Estado))
	if estado == EstadoDadoDeBaja {
		return EquipoInput{}, invalid("Para dar de baja un equipo debes usar la acción «Dar de baja»")
	}
	if _, ok := estadosEquipo[estado]; !ok {
		return EquipoInput{}, invalid("El estado seleccionado no es válido")
	}

	marca, err := cleanOptional(input.Marca, "marca", maxMarca)
	if err != nil {
		return EquipoInput{}, err
	}
	modelo, err := cleanOptional(input.Modelo, "modelo", maxModelo)
	if err != nil {
		return EquipoInput{}, err
	}
	fechaAdquisicion, err := normalizeDate(input.FechaAdquisicion, "fecha de adquisición")
	if err != nil {
		return EquipoInput{}, err
	}
	fechaFinGarantia, err := normalizeDate(input.FechaFinGarantia, "fecha de fin de garantía")
	if err != nil {
		return EquipoInput{}, err
	}
	fechaProximoMantenimiento, err := normalizeDate(input.FechaProximoMantenimiento, "fecha de próximo mantenimiento")
	if err != nil {
		return EquipoInput{}, err
	}
	if fechaAdquisicion != "" && fechaFinGarantia != "" && fechaFinGarantia < fechaAdquisicion {
		return EquipoInput{}, invalid("La fecha de fin de garantía no puede ser anterior a la fecha de adquisición")
	}
	observaciones, err := cleanOptional(input.Observaciones, "observaciones", maxObservacionesEquipo)
	if err != nil {
		return EquipoInput{}, err
	}

	return EquipoInput{
		CodigoPatrimonial:         codigo,
		Nombre:                    nombre,
		CategoriaID:               categoriaID,
		Marca:                     marca,
		Modelo:                    modelo,
		Estado:                    estado,
		UbicacionID:               ubicacionID,
		DepartamentoID:            departamentoID,
		ResponsableID:             responsableID,
		FechaAdquisicion:          fechaAdquisicion,
		FechaFinGarantia:          fechaFinGarantia,
		FechaProximoMantenimiento: fechaProximoMantenimiento,
		Observaciones:             observaciones,
	}, nil
}

func validateObservacionEquipo(raw string) (string, error) {
	return cleanRequired(raw, "observación", maxObservacionMovimiento)
}

func parsePageParam(raw, label string, fallback int) (int, error) {
	value := strings.TrimSpace(raw)
	if value == "" {
		return fallback, nil
	}
	parsed, err := strconv.Atoi(value)
	if err != nil || parsed < 1 {
		return 0, invalid(fmt.Sprintf("El parámetro «%s» debe ser un entero mayor o igual que 1", label))
	}
	return parsed, nil
}

func parsePageSizeParam(raw string) (int, error) {
	size, err := parsePageParam(raw, "por_pagina", defaultEquipoPageSize)
	if err != nil {
		return 0, err
	}
	if size > maxEquipoPageSize {
		return 0, invalid(fmt.Sprintf("El parámetro «por_pagina» no puede superar %d", maxEquipoPageSize))
	}
	return size, nil
}

// parseEquipoListFilter valida los parámetros de consulta del listado. Los
// filtros de catálogo son UUID; los vacíos simplemente no se aplican.
func parseEquipoListFilter(values url.Values) (EquipoListFilter, error) {
	filter := EquipoListFilter{
		Sort:      "codigo_patrimonial",
		Direction: "asc",
		Page:      1,
		PageSize:  defaultEquipoPageSize,
	}

	search, err := cleanOptional(values.Get("q"), "búsqueda", maxBusquedaEquipo)
	if err != nil {
		return EquipoListFilter{}, err
	}
	filter.Search = search

	uuidFilters := []struct {
		param  string
		label  string
		target *string
	}{
		{"categoria_id", "categoría", &filter.CategoriaID},
		{"ubicacion_id", "ubicación", &filter.UbicacionID},
		{"departamento_id", "departamento", &filter.DepartamentoID},
		{"responsable_id", "responsable", &filter.ResponsableID},
	}
	for _, item := range uuidFilters {
		raw := strings.TrimSpace(values.Get(item.param))
		if raw == "" {
			continue
		}
		id, ok := normalizeUUID(raw)
		if !ok {
			return EquipoListFilter{}, invalid(fmt.Sprintf("El filtro «%s» no es un UUID válido", item.label))
		}
		*item.target = id
	}

	if estado := strings.ToLower(strings.TrimSpace(values.Get("estado"))); estado != "" {
		if _, ok := estadosEquipo[estado]; !ok {
			return EquipoListFilter{}, invalid("El filtro «estado» no es válido")
		}
		filter.Estado = estado
	}

	if sortKey := strings.TrimSpace(values.Get("orden")); sortKey != "" {
		if _, ok := equipoSortExpressions[sortKey]; !ok {
			return EquipoListFilter{}, invalid("El parámetro «orden» no es válido")
		}
		filter.Sort = sortKey
	}
	if direction := strings.ToLower(strings.TrimSpace(values.Get("direccion"))); direction != "" {
		if direction != "asc" && direction != "desc" {
			return EquipoListFilter{}, invalid("El parámetro «direccion» debe ser «asc» o «desc»")
		}
		filter.Direction = direction
	}

	page, err := parsePageParam(values.Get("pagina"), "pagina", 1)
	if err != nil {
		return EquipoListFilter{}, err
	}
	pageSize, err := parsePageSizeParam(values.Get("por_pagina"))
	if err != nil {
		return EquipoListFilter{}, err
	}
	filter.Page = page
	filter.PageSize = pageSize
	return filter, nil
}

// parseMovimientoListFilter valida filtros de tipo y rango de fechas (días
// UTC inclusivos) del historial.
func parseMovimientoListFilter(values url.Values) (MovimientoListFilter, error) {
	filter := MovimientoListFilter{Page: 1, PageSize: defaultEquipoPageSize}

	if tipo := strings.ToLower(strings.TrimSpace(values.Get("tipo"))); tipo != "" {
		if _, ok := tiposMovimiento[tipo]; !ok {
			return MovimientoListFilter{}, invalid("El filtro «tipo» no es válido")
		}
		filter.Tipo = tipo
	}

	desde, err := normalizeDate(values.Get("desde"), "desde")
	if err != nil {
		return MovimientoListFilter{}, err
	}
	hasta, err := normalizeDate(values.Get("hasta"), "hasta")
	if err != nil {
		return MovimientoListFilter{}, err
	}
	if desde != "" && hasta != "" && desde > hasta {
		return MovimientoListFilter{}, invalid("La fecha «desde» no puede ser posterior a «hasta»")
	}
	filter.Desde = desde
	filter.Hasta = hasta

	page, err := parsePageParam(values.Get("pagina"), "pagina", 1)
	if err != nil {
		return MovimientoListFilter{}, err
	}
	pageSize, err := parsePageSizeParam(values.Get("por_pagina"))
	if err != nil {
		return MovimientoListFilter{}, err
	}
	filter.Page = page
	filter.PageSize = pageSize
	return filter, nil
}
