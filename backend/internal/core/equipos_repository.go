package core

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// equipoRepository es el contrato de persistencia que usa el servicio de
// equipos. Se separa de catalogRepository para poder probar cada módulo con
// dobles acotados.
type equipoRepository interface {
	listEquipos(ctx context.Context, filter EquipoListFilter) ([]Equipo, int64, error)
	getEquipo(ctx context.Context, id string) (*Equipo, error)
	createEquipo(ctx context.Context, input EquipoInput, actorSub string) (*Equipo, error)
	updateEquipo(ctx context.Context, id string, input EquipoInput, actorSub string) (*Equipo, error)
	darDeBajaEquipo(ctx context.Context, id, actorSub string) (*Equipo, error)
	agregarObservacion(ctx context.Context, id, observacion, actorSub string) (*Movimiento, error)
	listMovimientos(ctx context.Context, equipoID string, filter MovimientoListFilter) ([]Movimiento, int64, error)
}

type rowScanner interface {
	Scan(dest ...any) error
}

const equipoSelectColumns = `
SELECT e.id::text,
       e.codigo_patrimonial,
       e.nombre,
       e.categoria_id::text,
       c.nombre,
       c.activo,
       COALESCE(e.marca, ''),
       COALESCE(e.modelo, ''),
       e.estado,
       e.ubicacion_id::text,
       u.nombre,
       u.edificio,
       u.activo,
       e.departamento_id::text,
       d.nombre,
       d.activo,
       COALESCE(e.responsable_id::text, ''),
       COALESCE(r.nombre_completo, ''),
       COALESCE(r.activo, false),
       COALESCE(r.departamento_id::text, ''),
       COALESCE(to_char(e.fecha_adquisicion, 'YYYY-MM-DD'), ''),
       COALESCE(to_char(e.fecha_fin_garantia, 'YYYY-MM-DD'), ''),
       COALESCE(to_char(e.fecha_proximo_mantenimiento, 'YYYY-MM-DD'), ''),
       COALESCE(e.observaciones, ''),
       e.ultimo_movimiento_en,
       COALESCE(e.creado_por_sub, ''),
       COALESCE(e.actualizado_por_sub, ''),
       e.creado_en,
       e.actualizado_en
FROM core.equipos e
JOIN core.categorias c ON c.id = e.categoria_id
JOIN core.ubicaciones u ON u.id = e.ubicacion_id
JOIN core.departamentos d ON d.id = e.departamento_id
LEFT JOIN core.responsables r ON r.id = e.responsable_id`

var likeEscaper = strings.NewReplacer(
	`\`, `\\`,
	`%`, `\%`,
	`_`, `\_`,
)

func escapeLike(value string) string {
	return likeEscaper.Replace(value)
}

func scanEquipo(row rowScanner) (*Equipo, error) {
	var item Equipo
	var ultimo sql.NullTime
	err := row.Scan(
		&item.ID,
		&item.CodigoPatrimonial,
		&item.Nombre,
		&item.CategoriaID,
		&item.CategoriaNombre,
		&item.CategoriaActiva,
		&item.Marca,
		&item.Modelo,
		&item.Estado,
		&item.UbicacionID,
		&item.UbicacionNombre,
		&item.UbicacionEdificio,
		&item.UbicacionActiva,
		&item.DepartamentoID,
		&item.DepartamentoNombre,
		&item.DepartamentoActivo,
		&item.ResponsableID,
		&item.ResponsableNombre,
		&item.ResponsableActivo,
		&item.ResponsableDepartamentoID,
		&item.FechaAdquisicion,
		&item.FechaFinGarantia,
		&item.FechaProximoMantenimiento,
		&item.Observaciones,
		&ultimo,
		&item.CreadoPorSub,
		&item.ActualizadoPorSub,
		&item.CreadoEn,
		&item.ActualizadoEn,
	)
	if err != nil {
		return nil, err
	}
	if ultimo.Valid {
		value := ultimo.Time
		item.UltimoMovimientoEn = &value
	}
	return &item, nil
}

// lockActiveCategoria, lockActiveUbicacion y lockActiveResponsable comprueban
// dentro de la transacción que el catálogo exista y esté activo. FOR SHARE
// impide desactivarlo mientras se crea o reasigna un equipo.
func lockActiveCategoria(ctx context.Context, tx pgx.Tx, id string) (string, error) {
	var nombre string
	var activo bool
	err := tx.QueryRow(ctx, `SELECT nombre, activo FROM core.categorias WHERE id = $1 FOR SHARE`, id).Scan(&nombre, &activo)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", ErrCategoriaNotFound
		}
		return "", err
	}
	if !activo {
		return "", ErrCategoriaInactiva
	}
	return nombre, nil
}

func lockActiveUbicacion(ctx context.Context, tx pgx.Tx, id string) (string, string, error) {
	var nombre, edificio string
	var activo bool
	err := tx.QueryRow(ctx, `SELECT nombre, edificio, activo FROM core.ubicaciones WHERE id = $1 FOR SHARE`, id).Scan(&nombre, &edificio, &activo)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", "", ErrUbicacionNotFound
		}
		return "", "", err
	}
	if !activo {
		return "", "", ErrUbicacionInactiva
	}
	return nombre, edificio, nil
}

func lockActiveResponsable(ctx context.Context, tx pgx.Tx, id string) (string, string, error) {
	var nombre, departamentoID string
	var activo bool
	err := tx.QueryRow(ctx, `
		SELECT nombre_completo, departamento_id::text, activo
		FROM core.responsables
		WHERE id = $1
		FOR SHARE
	`, id).Scan(&nombre, &departamentoID, &activo)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", "", ErrResponsableNotFound
		}
		return "", "", err
	}
	if !activo {
		return "", "", ErrResponsableInactivo
	}
	return nombre, departamentoID, nil
}

func (r *repository) getEquipo(ctx context.Context, id string) (*Equipo, error) {
	row := r.pool.QueryRow(ctx, equipoSelectColumns+` WHERE e.id = $1`, id)
	item, err := scanEquipo(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrEquipoNotFound
		}
		return nil, err
	}
	return item, nil
}

func getEquipoTx(ctx context.Context, tx pgx.Tx, id string) (*Equipo, error) {
	row := tx.QueryRow(ctx, equipoSelectColumns+` WHERE e.id = $1`, id)
	item, err := scanEquipo(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrEquipoNotFound
		}
		return nil, err
	}
	return item, nil
}

func getEquipoForUpdate(ctx context.Context, tx pgx.Tx, id string) (*Equipo, error) {
	row := tx.QueryRow(ctx, equipoSelectColumns+` WHERE e.id = $1 FOR UPDATE OF e`, id)
	item, err := scanEquipo(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrEquipoNotFound
		}
		return nil, err
	}
	return item, nil
}

func (r *repository) listEquipos(ctx context.Context, filter EquipoListFilter) ([]Equipo, int64, error) {
	where := []string{"true"}
	args := make([]any, 0, 8)
	addArg := func(value any) string {
		args = append(args, value)
		return fmt.Sprintf("$%d", len(args))
	}

	if filter.Search != "" {
		pattern := "%" + escapeLike(filter.Search) + "%"
		idx := addArg(pattern)
		where = append(where, fmt.Sprintf(
			"(e.codigo_patrimonial ILIKE %s ESCAPE '\\' OR e.nombre ILIKE %s ESCAPE '\\' OR COALESCE(e.marca, '') ILIKE %s ESCAPE '\\' OR COALESCE(e.modelo, '') ILIKE %s ESCAPE '\\')",
			idx, idx, idx, idx,
		))
	}
	if filter.CategoriaID != "" {
		where = append(where, "e.categoria_id = "+addArg(filter.CategoriaID)+"::uuid")
	}
	if filter.Estado != "" {
		where = append(where, "e.estado = "+addArg(filter.Estado))
	}
	if filter.UbicacionID != "" {
		where = append(where, "e.ubicacion_id = "+addArg(filter.UbicacionID)+"::uuid")
	}
	if filter.DepartamentoID != "" {
		where = append(where, "e.departamento_id = "+addArg(filter.DepartamentoID)+"::uuid")
	}
	if filter.ResponsableID != "" {
		where = append(where, "e.responsable_id = "+addArg(filter.ResponsableID)+"::uuid")
	}
	whereSQL := " WHERE " + strings.Join(where, " AND ")

	var total int64
	if err := r.pool.QueryRow(ctx, `SELECT count(*) FROM core.equipos e`+whereSQL, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	expressions, ok := equipoSortExpressions[filter.Sort]
	if !ok {
		expressions = equipoSortExpressions["codigo_patrimonial"]
	}
	direction := "ASC"
	if strings.EqualFold(filter.Direction, "desc") {
		direction = "DESC"
	}
	orderParts := make([]string, 0, len(expressions)+1)
	for _, expr := range expressions {
		orderParts = append(orderParts, expr+" "+direction+" NULLS LAST")
	}
	orderParts = append(orderParts, "e.id ASC")

	limitIdx := addArg(filter.PageSize)
	offsetIdx := addArg((filter.Page - 1) * filter.PageSize)
	query := equipoSelectColumns + whereSQL +
		" ORDER BY " + strings.Join(orderParts, ", ") +
		" LIMIT " + limitIdx + " OFFSET " + offsetIdx

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]Equipo, 0)
	for rows.Next() {
		item, scanErr := scanEquipo(rows)
		if scanErr != nil {
			return nil, 0, scanErr
		}
		items = append(items, *item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (r *repository) createEquipo(ctx context.Context, input EquipoInput, actorSub string) (*Equipo, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := lockActiveCategoria(ctx, tx, input.CategoriaID); err != nil {
		return nil, err
	}
	if _, _, err := lockActiveUbicacion(ctx, tx, input.UbicacionID); err != nil {
		return nil, err
	}
	if _, err := lockActiveDepartamento(ctx, tx, input.DepartamentoID); err != nil {
		return nil, err
	}
	if input.ResponsableID != "" {
		_, responsableDept, err := lockActiveResponsable(ctx, tx, input.ResponsableID)
		if err != nil {
			return nil, err
		}
		if responsableDept != input.DepartamentoID {
			return nil, ErrResponsableDepartamento
		}
	}

	var id string
	err = tx.QueryRow(ctx, `
		INSERT INTO core.equipos (
			codigo_patrimonial, nombre, categoria_id, marca, modelo, estado,
			ubicacion_id, departamento_id, responsable_id,
			fecha_adquisicion, fecha_fin_garantia, fecha_proximo_mantenimiento,
			observaciones, creado_por_sub, actualizado_por_sub
		)
		VALUES (
			$1, $2, $3::uuid, NULLIF($4::text, ''), NULLIF($5::text, ''), $6,
			$7::uuid, $8::uuid, NULLIF($9::text, '')::uuid,
			NULLIF($10::text, '')::date, NULLIF($11::text, '')::date, NULLIF($12::text, '')::date,
			NULLIF($13::text, ''), $14, $14
		)
		RETURNING id::text
	`,
		input.CodigoPatrimonial, input.Nombre, input.CategoriaID, input.Marca, input.Modelo, input.Estado,
		input.UbicacionID, input.DepartamentoID, input.ResponsableID,
		input.FechaAdquisicion, input.FechaFinGarantia, input.FechaProximoMantenimiento,
		input.Observaciones, actorSub,
	).Scan(&id)
	if err != nil {
		if uniqueViolation(err, "equipos_codigo_patrimonial_lower_uidx") {
			return nil, ErrEquipoExists
		}
		return nil, err
	}

	item, err := getEquipoTx(ctx, tx, id)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return item, nil
}

type movimientoDraft struct {
	tipo     string
	anterior string
	nuevo    string
}

func (r *repository) updateEquipo(ctx context.Context, id string, input EquipoInput, actorSub string) (*Equipo, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	current, err := getEquipoForUpdate(ctx, tx, id)
	if err != nil {
		return nil, err
	}
	if current.Estado == EstadoDadoDeBaja {
		return nil, ErrEquipoDadoDeBaja
	}

	// Solo se exige que un catálogo esté activo cuando se elige uno nuevo. Si
	// ya estaba asignado y fue desactivado después, se conserva la referencia
	// histórica. La consistencia responsable-departamento se comprueba siempre.
	ubicacionNombre := current.UbicacionNombre
	ubicacionEdificio := current.UbicacionEdificio
	if input.UbicacionID != current.UbicacionID {
		ubicacionNombre, ubicacionEdificio, err = lockActiveUbicacion(ctx, tx, input.UbicacionID)
		if err != nil {
			return nil, err
		}
	}
	if input.CategoriaID != current.CategoriaID {
		if _, err = lockActiveCategoria(ctx, tx, input.CategoriaID); err != nil {
			return nil, err
		}
	}
	departamentoNombre := current.DepartamentoNombre
	if input.DepartamentoID != current.DepartamentoID {
		departamentoNombre, err = lockActiveDepartamento(ctx, tx, input.DepartamentoID)
		if err != nil {
			return nil, err
		}
	}
	responsableNombre := current.ResponsableNombre
	if input.ResponsableID != current.ResponsableID {
		if input.ResponsableID == "" {
			responsableNombre = ""
		} else {
			var responsableDept string
			responsableNombre, responsableDept, err = lockActiveResponsable(ctx, tx, input.ResponsableID)
			if err != nil {
				return nil, err
			}
			if responsableDept != input.DepartamentoID {
				return nil, ErrResponsableDepartamento
			}
		}
	} else if input.ResponsableID != "" && current.ResponsableDepartamentoID != input.DepartamentoID {
		return nil, ErrResponsableDepartamento
	}

	drafts := make([]movimientoDraft, 0, 4)
	if input.Estado != current.Estado {
		drafts = append(drafts, movimientoDraft{
			tipo:     "estado",
			anterior: estadoLabel(current.Estado),
			nuevo:    estadoLabel(input.Estado),
		})
	}
	if input.UbicacionID != current.UbicacionID {
		drafts = append(drafts, movimientoDraft{
			tipo:     "ubicacion",
			anterior: formatUbicacion(current.UbicacionNombre, current.UbicacionEdificio),
			nuevo:    formatUbicacion(ubicacionNombre, ubicacionEdificio),
		})
	}
	if input.DepartamentoID != current.DepartamentoID {
		drafts = append(drafts, movimientoDraft{
			tipo:     "departamento",
			anterior: current.DepartamentoNombre,
			nuevo:    departamentoNombre,
		})
	}
	if input.ResponsableID != current.ResponsableID {
		drafts = append(drafts, movimientoDraft{
			tipo:     "responsable",
			anterior: valorResponsable(current.ResponsableNombre),
			nuevo:    valorResponsable(responsableNombre),
		})
	}

	var lastMov *time.Time
	for _, draft := range drafts {
		var createdAt time.Time
		err = tx.QueryRow(ctx, `
			INSERT INTO core.movimientos (equipo_id, tipo, valor_anterior, valor_nuevo, usuario_sub, creado_en)
			VALUES ($1, $2, $3, $4, $5, clock_timestamp())
			RETURNING creado_en
		`, id, draft.tipo, draft.anterior, draft.nuevo, actorSub).Scan(&createdAt)
		if err != nil {
			return nil, err
		}
		value := createdAt
		lastMov = &value
	}

	var lastMovValue any
	if lastMov != nil {
		lastMovValue = *lastMov
	}

	_, err = tx.Exec(ctx, `
		UPDATE core.equipos
		SET codigo_patrimonial = $2,
		    nombre = $3,
		    categoria_id = $4::uuid,
		    marca = NULLIF($5::text, ''),
		    modelo = NULLIF($6::text, ''),
		    estado = $7,
		    ubicacion_id = $8::uuid,
		    departamento_id = $9::uuid,
		    responsable_id = NULLIF($10::text, '')::uuid,
		    fecha_adquisicion = NULLIF($11::text, '')::date,
		    fecha_fin_garantia = NULLIF($12::text, '')::date,
		    fecha_proximo_mantenimiento = NULLIF($13::text, '')::date,
		    observaciones = NULLIF($14::text, ''),
		    ultimo_movimiento_en = COALESCE($15::timestamptz, ultimo_movimiento_en),
		    actualizado_por_sub = $16,
		    actualizado_en = now()
		WHERE id = $1
	`,
		id, input.CodigoPatrimonial, input.Nombre, input.CategoriaID, input.Marca, input.Modelo, input.Estado,
		input.UbicacionID, input.DepartamentoID, input.ResponsableID,
		input.FechaAdquisicion, input.FechaFinGarantia, input.FechaProximoMantenimiento,
		input.Observaciones, lastMovValue, actorSub,
	)
	if err != nil {
		if uniqueViolation(err, "equipos_codigo_patrimonial_lower_uidx") {
			return nil, ErrEquipoExists
		}
		return nil, err
	}

	item, err := getEquipoTx(ctx, tx, id)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return item, nil
}

func (r *repository) darDeBajaEquipo(ctx context.Context, id, actorSub string) (*Equipo, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	current, err := getEquipoForUpdate(ctx, tx, id)
	if err != nil {
		return nil, err
	}
	if current.Estado == EstadoDadoDeBaja {
		return nil, ErrEquipoYaDadoDeBaja
	}

	var createdAt time.Time
	err = tx.QueryRow(ctx, `
		INSERT INTO core.movimientos (equipo_id, tipo, valor_anterior, valor_nuevo, usuario_sub, creado_en)
		VALUES ($1, 'estado', $2, $3, $4, clock_timestamp())
		RETURNING creado_en
	`, id, estadoLabel(current.Estado), estadoLabel(EstadoDadoDeBaja), actorSub).Scan(&createdAt)
	if err != nil {
		return nil, err
	}

	_, err = tx.Exec(ctx, `
		UPDATE core.equipos
		SET estado = $2,
		    ultimo_movimiento_en = $3,
		    actualizado_por_sub = $4,
		    actualizado_en = now()
		WHERE id = $1
	`, id, EstadoDadoDeBaja, createdAt, actorSub)
	if err != nil {
		return nil, err
	}

	item, err := getEquipoTx(ctx, tx, id)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return item, nil
}

func (r *repository) agregarObservacion(ctx context.Context, id, observacion, actorSub string) (*Movimiento, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var estado string
	err = tx.QueryRow(ctx, `SELECT estado FROM core.equipos WHERE id = $1 FOR UPDATE`, id).Scan(&estado)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrEquipoNotFound
		}
		return nil, err
	}
	if estado == EstadoDadoDeBaja {
		return nil, ErrEquipoDadoDeBaja
	}

	var item Movimiento
	err = tx.QueryRow(ctx, `
		INSERT INTO core.movimientos (equipo_id, tipo, observaciones, usuario_sub, creado_en)
		VALUES ($1, 'observacion', $2, $3, clock_timestamp())
		RETURNING id::text, equipo_id::text, tipo, COALESCE(valor_anterior, ''), COALESCE(valor_nuevo, ''), COALESCE(observaciones, ''), usuario_sub, creado_en
	`, id, observacion, actorSub).Scan(
		&item.ID, &item.EquipoID, &item.Tipo, &item.ValorAnterior, &item.ValorNuevo, &item.Observaciones, &item.UsuarioSub, &item.CreadoEn,
	)
	if err != nil {
		return nil, err
	}

	// La observación no modifica los datos del equipo: solo actualiza la marca
	// de último movimiento del historial (CU-08).
	_, err = tx.Exec(ctx, `UPDATE core.equipos SET ultimo_movimiento_en = $2 WHERE id = $1`, id, item.CreadoEn)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *repository) listMovimientos(ctx context.Context, equipoID string, filter MovimientoListFilter) ([]Movimiento, int64, error) {
	var exists bool
	if err := r.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM core.equipos WHERE id = $1)`, equipoID).Scan(&exists); err != nil {
		return nil, 0, err
	}
	if !exists {
		return nil, 0, ErrEquipoNotFound
	}

	where := []string{"m.equipo_id = $1"}
	args := []any{equipoID}
	addArg := func(value any) string {
		args = append(args, value)
		return fmt.Sprintf("$%d", len(args))
	}
	if filter.Tipo != "" {
		where = append(where, "m.tipo = "+addArg(filter.Tipo))
	}
	if filter.Desde != "" {
		where = append(where, "m.creado_en >= "+addArg(filter.Desde)+"::date")
	}
	if filter.Hasta != "" {
		where = append(where, "m.creado_en < ("+addArg(filter.Hasta)+"::date + INTERVAL '1 day')")
	}
	whereSQL := " WHERE " + strings.Join(where, " AND ")

	var total int64
	if err := r.pool.QueryRow(ctx, `SELECT count(*) FROM core.movimientos m`+whereSQL, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	limitIdx := addArg(filter.PageSize)
	offsetIdx := addArg((filter.Page - 1) * filter.PageSize)
	query := `
		SELECT m.id::text, m.equipo_id::text, m.tipo,
		       COALESCE(m.valor_anterior, ''), COALESCE(m.valor_nuevo, ''),
		       COALESCE(m.observaciones, ''), m.usuario_sub, m.creado_en
		FROM core.movimientos m` + whereSQL + `
		ORDER BY m.creado_en DESC, m.id DESC
		LIMIT ` + limitIdx + ` OFFSET ` + offsetIdx

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]Movimiento, 0)
	for rows.Next() {
		var item Movimiento
		if err := rows.Scan(
			&item.ID, &item.EquipoID, &item.Tipo,
			&item.ValorAnterior, &item.ValorNuevo,
			&item.Observaciones, &item.UsuarioSub, &item.CreadoEn,
		); err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return items, total, nil
}
