package core

import "time"

// Límites de la actividad reciente del dashboard (RF-30). Los últimos
// movimientos son globales (de cualquier equipo) y las altas, los equipos
// creados más recientemente.
const (
	dashboardMovimientosLimit = 10
	dashboardAltasLimit       = 5
)

// dashboardEstadoOrden fija el orden canónico de los estados en los gráficos:
// el mismo de RF-16 y RF-26 (operativo, en reparación, en almacén, baja).
var dashboardEstadoOrden = []string{
	EstadoOperativo,
	EstadoEnReparacion,
	EstadoEnAlmacen,
	EstadoDadoDeBaja,
}

// DashboardIndicadores son los totales clave del inventario (RF-26). El total
// incluye todos los equipos registrados, también los dados de baja.
type DashboardIndicadores struct {
	Total        int64 `json:"total"`
	Operativo    int64 `json:"operativo"`
	EnReparacion int64 `json:"en_reparacion"`
	EnAlmacen    int64 `json:"en_almacen"`
	DadoDeBaja   int64 `json:"dado_de_baja"`
}

// DashboardItem es una fila de distribución (RF-27 a RF-29): estado,
// categoría o ubicación con su cantidad de equipos. `clave` identifica el
// valor original (estado o UUID del catálogo) y `detalle` añade contexto
// cuando existe (el edificio de una ubicación).
type DashboardItem struct {
	Clave    string `json:"clave"`
	Nombre   string `json:"nombre"`
	Detalle  string `json:"detalle,omitempty"`
	Cantidad int64  `json:"cantidad"`
}

// DashboardMovimiento es un movimiento reciente con los datos mínimos del
// equipo para poder enlazarlo desde el dashboard (RF-30).
type DashboardMovimiento struct {
	ID            string    `json:"id"`
	EquipoID      string    `json:"equipo_id"`
	EquipoCodigo  string    `json:"equipo_codigo"`
	EquipoNombre  string    `json:"equipo_nombre"`
	Tipo          string    `json:"tipo"`
	ValorAnterior string    `json:"valor_anterior"`
	ValorNuevo    string    `json:"valor_nuevo"`
	Observaciones string    `json:"observaciones"`
	UsuarioSub    string    `json:"usuario_sub"`
	CreadoEn      time.Time `json:"creado_en"`
}

// DashboardEquipo es un equipo dado de alta recientemente (RF-30).
type DashboardEquipo struct {
	ID                string    `json:"id"`
	CodigoPatrimonial string    `json:"codigo_patrimonial"`
	Nombre            string    `json:"nombre"`
	Estado            string    `json:"estado"`
	CategoriaNombre   string    `json:"categoria_nombre"`
	UbicacionNombre   string    `json:"ubicacion_nombre"`
	UbicacionEdificio string    `json:"ubicacion_edificio"`
	CreadoEn          time.Time `json:"creado_en"`
}

// DashboardResumen es la respuesta completa de GET /dashboard/resumen
// (RF-26 a RF-30). Todas las listas se devuelven siempre como arreglos (nunca
// null) para que un inventario vacío se represente con ceros y listas vacías.
type DashboardResumen struct {
	Indicadores        DashboardIndicadores  `json:"indicadores"`
	PorEstado          []DashboardItem       `json:"por_estado"`
	PorCategoria       []DashboardItem       `json:"por_categoria"`
	PorUbicacion       []DashboardItem       `json:"por_ubicacion"`
	UltimosMovimientos []DashboardMovimiento `json:"ultimos_movimientos"`
	AltasRecientes     []DashboardEquipo     `json:"altas_recientes"`
}
