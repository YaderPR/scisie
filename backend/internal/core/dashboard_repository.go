package core

import (
	"context"

	"github.com/jackc/pgx/v5"
)

// dashboardRepository es el contrato de persistencia del dashboard. Se separa
// del resto para probar el servicio con un doble acotado.
type dashboardRepository interface {
	getDashboard(ctx context.Context) (*DashboardResumen, error)
}

// getDashboard calcula el resumen completo dentro de una única transacción de
// solo lectura con aislamiento REPEATABLE READ: los indicadores y los gráficos
// se calculan sobre la misma foto del inventario y no pueden contradecirse
// entre sí aunque otro usuario cree o dé de baja un equipo a la vez. No se
// abren transacciones por consulta ni se cachean resultados: el dashboard es
// siempre el estado actual de la base.
func (r *repository) getDashboard(ctx context.Context) (*DashboardResumen, error) {
	tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	resumen := &DashboardResumen{
		PorEstado:          make([]DashboardItem, 0, len(dashboardEstadoOrden)),
		PorCategoria:       make([]DashboardItem, 0),
		PorUbicacion:       make([]DashboardItem, 0),
		UltimosMovimientos: make([]DashboardMovimiento, 0, dashboardMovimientosLimit),
		AltasRecientes:     make([]DashboardEquipo, 0, dashboardAltasLimit),
	}

	// 1. Conteo por estado (RF-26, RF-27). Se agrupa en la base y se rellena
	// el orden canónico con ceros para los estados sin equipos.
	counts := map[string]int64{}
	rows, err := tx.Query(ctx, `SELECT estado, count(*)::bigint FROM core.equipos GROUP BY estado`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var estado string
		var cantidad int64
		if err := rows.Scan(&estado, &cantidad); err != nil {
			rows.Close()
			return nil, err
		}
		counts[estado] = cantidad
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()

	for _, estado := range dashboardEstadoOrden {
		cantidad := counts[estado]
		resumen.PorEstado = append(resumen.PorEstado, DashboardItem{
			Clave:    estado,
			Nombre:   estadoLabel(estado),
			Cantidad: cantidad,
		})
		resumen.Indicadores.Total += cantidad
	}
	resumen.Indicadores.Operativo = counts[EstadoOperativo]
	resumen.Indicadores.EnReparacion = counts[EstadoEnReparacion]
	resumen.Indicadores.EnAlmacen = counts[EstadoEnAlmacen]
	resumen.Indicadores.DadoDeBaja = counts[EstadoDadoDeBaja]

	// 2. Distribución por categoría (RF-28). Solo categorías con equipos; las
	// categorías inactivas que aún tienen equipos también aparecen.
	resumen.PorCategoria, err = queryDashboardItems(ctx, tx, `
		SELECT c.id::text, c.nombre, ''::text, count(*)::bigint
		FROM core.equipos e
		JOIN core.categorias c ON c.id = e.categoria_id
		GROUP BY c.id, c.nombre
		ORDER BY count(*) DESC, lower(c.nombre) ASC, c.id ASC
	`)
	if err != nil {
		return nil, err
	}

	// 3. Distribución por ubicación (RF-29). `detalle` lleva el edificio para
	// desambiguar ubicaciones con el mismo nombre.
	resumen.PorUbicacion, err = queryDashboardItems(ctx, tx, `
		SELECT u.id::text, u.nombre, u.edificio, count(*)::bigint
		FROM core.equipos e
		JOIN core.ubicaciones u ON u.id = e.ubicacion_id
		GROUP BY u.id, u.nombre, u.edificio
		ORDER BY count(*) DESC, lower(u.edificio) ASC, lower(u.nombre) ASC, u.id ASC
	`)
	if err != nil {
		return nil, err
	}

	// 4. Últimos movimientos globales (RF-30), con el equipo enlazable.
	movRows, err := tx.Query(ctx, `
		SELECT m.id::text,
		       m.equipo_id::text,
		       e.codigo_patrimonial,
		       e.nombre,
		       m.tipo,
		       COALESCE(m.valor_anterior, ''),
		       COALESCE(m.valor_nuevo, ''),
		       COALESCE(m.observaciones, ''),
		       m.usuario_sub,
		       m.creado_en
		FROM core.movimientos m
		JOIN core.equipos e ON e.id = m.equipo_id
		ORDER BY m.creado_en DESC, m.id DESC
		LIMIT $1
	`, dashboardMovimientosLimit)
	if err != nil {
		return nil, err
	}
	for movRows.Next() {
		var item DashboardMovimiento
		if err := movRows.Scan(
			&item.ID, &item.EquipoID, &item.EquipoCodigo, &item.EquipoNombre,
			&item.Tipo, &item.ValorAnterior, &item.ValorNuevo, &item.Observaciones,
			&item.UsuarioSub, &item.CreadoEn,
		); err != nil {
			movRows.Close()
			return nil, err
		}
		resumen.UltimosMovimientos = append(resumen.UltimosMovimientos, item)
	}
	if err := movRows.Err(); err != nil {
		movRows.Close()
		return nil, err
	}
	movRows.Close()

	// 5. Equipos dados de alta más recientemente (RF-30).
	altasRows, err := tx.Query(ctx, `
		SELECT e.id::text,
		       e.codigo_patrimonial,
		       e.nombre,
		       e.estado,
		       c.nombre,
		       u.nombre,
		       u.edificio,
		       e.creado_en
		FROM core.equipos e
		JOIN core.categorias c ON c.id = e.categoria_id
		JOIN core.ubicaciones u ON u.id = e.ubicacion_id
		ORDER BY e.creado_en DESC, e.id DESC
		LIMIT $1
	`, dashboardAltasLimit)
	if err != nil {
		return nil, err
	}
	for altasRows.Next() {
		var item DashboardEquipo
		if err := altasRows.Scan(
			&item.ID, &item.CodigoPatrimonial, &item.Nombre, &item.Estado,
			&item.CategoriaNombre, &item.UbicacionNombre, &item.UbicacionEdificio,
			&item.CreadoEn,
		); err != nil {
			altasRows.Close()
			return nil, err
		}
		resumen.AltasRecientes = append(resumen.AltasRecientes, item)
	}
	if err := altasRows.Err(); err != nil {
		altasRows.Close()
		return nil, err
	}
	altasRows.Close()

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return resumen, nil
}

// queryDashboardItems ejecuta una consulta de distribución que devuelve
// (clave, nombre, detalle, cantidad) y arma la lista de items.
func queryDashboardItems(ctx context.Context, tx pgx.Tx, query string) ([]DashboardItem, error) {
	rows, err := tx.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]DashboardItem, 0)
	for rows.Next() {
		var item DashboardItem
		if err := rows.Scan(&item.Clave, &item.Nombre, &item.Detalle, &item.Cantidad); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}
