package core

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type repository struct {
	pool *pgxpool.Pool
}

func newRepository(pool *pgxpool.Pool) *repository {
	return &repository{pool: pool}
}

func uniqueViolation(err error, constraint string) bool {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		return false
	}
	return pgErr.Code == "23505" && (constraint == "" || pgErr.ConstraintName == constraint)
}

func isForeignKeyViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23503"
}

// --- Categorías ---

func (r *repository) listCategorias(ctx context.Context) ([]Categoria, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id::text, nombre, COALESCE(descripcion, ''), activo, creado_en, actualizado_en
		FROM core.categorias
		ORDER BY activo DESC, lower(nombre)
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]Categoria, 0)
	for rows.Next() {
		var item Categoria
		if err := rows.Scan(&item.ID, &item.Nombre, &item.Descripcion, &item.Activo, &item.CreadoEn, &item.ActualizadoEn); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *repository) createCategoria(ctx context.Context, nombre, descripcion string) (*Categoria, error) {
	var item Categoria
	err := r.pool.QueryRow(ctx, `
		INSERT INTO core.categorias (nombre, descripcion)
		VALUES ($1, NULLIF($2, ''))
		RETURNING id::text, nombre, COALESCE(descripcion, ''), activo, creado_en, actualizado_en
	`, nombre, descripcion).Scan(&item.ID, &item.Nombre, &item.Descripcion, &item.Activo, &item.CreadoEn, &item.ActualizadoEn)
	if err != nil {
		if uniqueViolation(err, "categorias_nombre_lower_uidx") {
			return nil, ErrCategoriaExists
		}
		return nil, err
	}
	return &item, nil
}

func (r *repository) updateCategoria(ctx context.Context, id, nombre, descripcion string, activo bool) (*Categoria, error) {
	var item Categoria
	err := r.pool.QueryRow(ctx, `
		UPDATE core.categorias
		SET nombre = $2, descripcion = NULLIF($3, ''), activo = $4, actualizado_en = now()
		WHERE id = $1
		RETURNING id::text, nombre, COALESCE(descripcion, ''), activo, creado_en, actualizado_en
	`, id, nombre, descripcion, activo).Scan(&item.ID, &item.Nombre, &item.Descripcion, &item.Activo, &item.CreadoEn, &item.ActualizadoEn)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		if uniqueViolation(err, "categorias_nombre_lower_uidx") {
			return nil, ErrCategoriaExists
		}
		return nil, err
	}
	return &item, nil
}

// --- Ubicaciones ---

func (r *repository) listUbicaciones(ctx context.Context) ([]Ubicacion, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id::text, nombre, edificio, COALESCE(piso, ''), COALESCE(descripcion, ''), activo, creado_en, actualizado_en
		FROM core.ubicaciones
		ORDER BY activo DESC, lower(edificio), lower(nombre)
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]Ubicacion, 0)
	for rows.Next() {
		var item Ubicacion
		if err := rows.Scan(&item.ID, &item.Nombre, &item.Edificio, &item.Piso, &item.Descripcion, &item.Activo, &item.CreadoEn, &item.ActualizadoEn); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *repository) createUbicacion(ctx context.Context, input UbicacionInput) (*Ubicacion, error) {
	var item Ubicacion
	err := r.pool.QueryRow(ctx, `
		INSERT INTO core.ubicaciones (nombre, edificio, piso, descripcion)
		VALUES ($1, $2, NULLIF($3, ''), NULLIF($4, ''))
		RETURNING id::text, nombre, edificio, COALESCE(piso, ''), COALESCE(descripcion, ''), activo, creado_en, actualizado_en
	`, input.Nombre, input.Edificio, input.Piso, input.Descripcion).Scan(
		&item.ID, &item.Nombre, &item.Edificio, &item.Piso, &item.Descripcion, &item.Activo, &item.CreadoEn, &item.ActualizadoEn,
	)
	if err != nil {
		if uniqueViolation(err, "ubicaciones_edificio_nombre_lower_uidx") {
			return nil, ErrUbicacionExists
		}
		return nil, err
	}
	return &item, nil
}

func (r *repository) updateUbicacion(ctx context.Context, id string, input UbicacionInput, activo bool) (*Ubicacion, error) {
	var item Ubicacion
	err := r.pool.QueryRow(ctx, `
		UPDATE core.ubicaciones
		SET nombre = $2, edificio = $3, piso = NULLIF($4, ''), descripcion = NULLIF($5, ''), activo = $6, actualizado_en = now()
		WHERE id = $1
		RETURNING id::text, nombre, edificio, COALESCE(piso, ''), COALESCE(descripcion, ''), activo, creado_en, actualizado_en
	`, id, input.Nombre, input.Edificio, input.Piso, input.Descripcion, activo).Scan(
		&item.ID, &item.Nombre, &item.Edificio, &item.Piso, &item.Descripcion, &item.Activo, &item.CreadoEn, &item.ActualizadoEn,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		if uniqueViolation(err, "ubicaciones_edificio_nombre_lower_uidx") {
			return nil, ErrUbicacionExists
		}
		return nil, err
	}
	return &item, nil
}

// --- Departamentos ---

func (r *repository) listDepartamentos(ctx context.Context) ([]Departamento, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id::text, nombre, COALESCE(descripcion, ''), activo, creado_en, actualizado_en
		FROM core.departamentos
		ORDER BY activo DESC, lower(nombre)
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]Departamento, 0)
	for rows.Next() {
		var item Departamento
		if err := rows.Scan(&item.ID, &item.Nombre, &item.Descripcion, &item.Activo, &item.CreadoEn, &item.ActualizadoEn); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *repository) createDepartamento(ctx context.Context, nombre, descripcion string) (*Departamento, error) {
	var item Departamento
	err := r.pool.QueryRow(ctx, `
		INSERT INTO core.departamentos (nombre, descripcion)
		VALUES ($1, NULLIF($2, ''))
		RETURNING id::text, nombre, COALESCE(descripcion, ''), activo, creado_en, actualizado_en
	`, nombre, descripcion).Scan(&item.ID, &item.Nombre, &item.Descripcion, &item.Activo, &item.CreadoEn, &item.ActualizadoEn)
	if err != nil {
		if uniqueViolation(err, "departamentos_nombre_lower_uidx") {
			return nil, ErrDepartamentoExists
		}
		return nil, err
	}
	return &item, nil
}

func (r *repository) updateDepartamento(ctx context.Context, id, nombre, descripcion string, activo bool) (*Departamento, error) {
	var item Departamento
	err := r.pool.QueryRow(ctx, `
		UPDATE core.departamentos
		SET nombre = $2, descripcion = NULLIF($3, ''), activo = $4, actualizado_en = now()
		WHERE id = $1
		RETURNING id::text, nombre, COALESCE(descripcion, ''), activo, creado_en, actualizado_en
	`, id, nombre, descripcion, activo).Scan(&item.ID, &item.Nombre, &item.Descripcion, &item.Activo, &item.CreadoEn, &item.ActualizadoEn)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		if uniqueViolation(err, "departamentos_nombre_lower_uidx") {
			return nil, ErrDepartamentoExists
		}
		return nil, err
	}
	return &item, nil
}

// --- Responsables ---

func (r *repository) listResponsables(ctx context.Context) ([]Responsable, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT r.id::text, r.nombre_completo, r.cargo, r.departamento_id::text, d.nombre,
		       r.activo, r.creado_en, r.actualizado_en
		FROM core.responsables r
		JOIN core.departamentos d ON d.id = r.departamento_id
		ORDER BY r.activo DESC, lower(r.nombre_completo), lower(d.nombre)
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]Responsable, 0)
	for rows.Next() {
		var item Responsable
		if err := rows.Scan(
			&item.ID, &item.NombreCompleto, &item.Cargo, &item.DepartamentoID, &item.DepartamentoNombre,
			&item.Activo, &item.CreadoEn, &item.ActualizadoEn,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

// lockActiveDepartamento comprueba dentro de la transacción que el
// departamento exista y esté activo. El FOR SHARE impide desactivarlo mientras
// se crea o reasigna un responsable.
func lockActiveDepartamento(ctx context.Context, tx pgx.Tx, id string) (string, error) {
	var nombre string
	var activo bool
	err := tx.QueryRow(ctx, `SELECT nombre, activo FROM core.departamentos WHERE id = $1 FOR SHARE`, id).Scan(&nombre, &activo)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", ErrDepartamentoNotFound
		}
		return "", err
	}
	if !activo {
		return "", ErrDepartamentoInactivo
	}
	return nombre, nil
}

func (r *repository) createResponsable(ctx context.Context, input ResponsableInput) (*Responsable, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	departamentoNombre, err := lockActiveDepartamento(ctx, tx, input.DepartamentoID)
	if err != nil {
		return nil, err
	}

	var item Responsable
	err = tx.QueryRow(ctx, `
		INSERT INTO core.responsables (nombre_completo, cargo, departamento_id)
		VALUES ($1, $2, $3)
		RETURNING id::text, nombre_completo, cargo, departamento_id::text, activo, creado_en, actualizado_en
	`, input.NombreCompleto, input.Cargo, input.DepartamentoID).Scan(
		&item.ID, &item.NombreCompleto, &item.Cargo, &item.DepartamentoID, &item.Activo, &item.CreadoEn, &item.ActualizadoEn,
	)
	if err != nil {
		if uniqueViolation(err, "responsables_nombre_departamento_lower_uidx") {
			return nil, ErrResponsableExists
		}
		if isForeignKeyViolation(err) {
			return nil, ErrDepartamentoNotFound
		}
		return nil, err
	}
	item.DepartamentoNombre = departamentoNombre

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *repository) updateResponsable(ctx context.Context, id string, input ResponsableInput, activo bool) (*Responsable, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var currentDepartamentoID string
	err = tx.QueryRow(ctx, `SELECT departamento_id::text FROM core.responsables WHERE id = $1 FOR UPDATE`, id).Scan(&currentDepartamentoID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	// Solo se exige que el departamento esté activo cuando se asigna uno
	// nuevo. Si el departamento actual fue desactivado después, el responsable
	// todavía puede editarse (por ejemplo, para corregir su cargo) o desactivarse.
	var departamentoNombre string
	if input.DepartamentoID == currentDepartamentoID {
		err = tx.QueryRow(ctx, `SELECT nombre FROM core.departamentos WHERE id = $1 FOR SHARE`, currentDepartamentoID).Scan(&departamentoNombre)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, ErrDepartamentoNotFound
			}
			return nil, err
		}
	} else {
		departamentoNombre, err = lockActiveDepartamento(ctx, tx, input.DepartamentoID)
		if err != nil {
			return nil, err
		}
	}

	var item Responsable
	err = tx.QueryRow(ctx, `
		UPDATE core.responsables
		SET nombre_completo = $2, cargo = $3, departamento_id = $4, activo = $5, actualizado_en = now()
		WHERE id = $1
		RETURNING id::text, nombre_completo, cargo, departamento_id::text, activo, creado_en, actualizado_en
	`, id, input.NombreCompleto, input.Cargo, input.DepartamentoID, activo).Scan(
		&item.ID, &item.NombreCompleto, &item.Cargo, &item.DepartamentoID, &item.Activo, &item.CreadoEn, &item.ActualizadoEn,
	)
	if err != nil {
		if uniqueViolation(err, "responsables_nombre_departamento_lower_uidx") {
			return nil, ErrResponsableExists
		}
		if isForeignKeyViolation(err) {
			return nil, ErrDepartamentoNotFound
		}
		return nil, err
	}
	item.DepartamentoNombre = departamentoNombre

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &item, nil
}
