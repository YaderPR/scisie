package core

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"scisie/backend/internal/platform/uuid"
)

func (r *repository) listReglas(ctx context.Context) ([]ReglaAlerta, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT clave, activa, dias_umbral, COALESCE(actualizado_por_sub, ''), actualizado_en
		FROM core.reglas_alerta
		ORDER BY CASE clave
			WHEN 'garantia_por_vencer' THEN 1
			WHEN 'sin_movimiento' THEN 2
			WHEN 'mantenimiento_programado' THEN 3
			ELSE 99
		END
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	rules := make([]ReglaAlerta, 0, 3)
	for rows.Next() {
		var rule ReglaAlerta
		if err := rows.Scan(&rule.Clave, &rule.Activa, &rule.DiasUmbral, &rule.ActualizadoPor, &rule.ActualizadoEn); err != nil {
			return nil, err
		}
		if meta, ok := alertRuleMeta[rule.Clave]; ok {
			rule.Nombre = meta.Nombre
			rule.Descripcion = meta.Descripcion
		}
		rules = append(rules, rule)
	}
	return rules, rows.Err()
}

func (r *repository) updateRegla(ctx context.Context, clave string, activa bool, dias int, actorSub string) (*ReglaAlerta, error) {
	var rule ReglaAlerta
	err := r.pool.QueryRow(ctx, `
		UPDATE core.reglas_alerta
		SET activa = $2, dias_umbral = $3, actualizado_por_sub = $4, actualizado_en = now()
		WHERE clave = $1
		RETURNING clave, activa, dias_umbral, COALESCE(actualizado_por_sub, ''), actualizado_en
	`, clave, activa, dias, actorSub).Scan(&rule.Clave, &rule.Activa, &rule.DiasUmbral, &rule.ActualizadoPor, &rule.ActualizadoEn)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrReglaNotFound
		}
		return nil, err
	}
	if meta, ok := alertRuleMeta[rule.Clave]; ok {
		rule.Nombre = meta.Nombre
		rule.Descripcion = meta.Descripcion
	}
	return &rule, nil
}

type alertCandidate struct {
	EquipoID         string
	Codigo           string
	Nombre           string
	FechaISO         string
	UltimoMovimiento string
	Dias             int
}

func (r *repository) evaluateActiveRules(ctx context.Context, now time.Time) (int, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	rows, err := tx.Query(ctx, `
		SELECT clave, dias_umbral
		FROM core.reglas_alerta
		WHERE activa = true
		ORDER BY clave
	`)
	if err != nil {
		return 0, err
	}
	type activeRule struct {
		clave string
		dias  int
	}
	var rules []activeRule
	for rows.Next() {
		var rule activeRule
		if err := rows.Scan(&rule.clave, &rule.dias); err != nil {
			rows.Close()
			return 0, err
		}
		rules = append(rules, rule)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return 0, err
	}
	rows.Close()

	fecha := now.UTC().Format("2006-01-02")
	total := 0
	for _, rule := range rules {
		candidates, err := queryAlertCandidates(ctx, tx, rule.clave, rule.dias, fecha)
		if err != nil {
			return 0, err
		}
		for _, candidate := range candidates {
			inserted, err := insertAlertAndOutbox(ctx, tx, rule.clave, fecha, candidate)
			if err != nil {
				return 0, err
			}
			if inserted {
				total++
			}
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return total, nil
}

func queryAlertCandidates(ctx context.Context, q pgx.Tx, clave string, dias int, fecha string) ([]alertCandidate, error) {
	var (
		rows pgx.Rows
		err  error
	)
	switch clave {
	case "garantia_por_vencer":
		rows, err = q.Query(ctx, `
			SELECT e.id::text, e.codigo_patrimonial, e.nombre,
			       to_char(e.fecha_fin_garantia, 'YYYY-MM-DD'),
			       (e.fecha_fin_garantia - $2::date)::int
			FROM core.equipos e
			WHERE e.estado <> 'dado_de_baja'
			  AND e.fecha_fin_garantia IS NOT NULL
			  AND e.fecha_fin_garantia >= $2::date
			  AND e.fecha_fin_garantia <= $2::date + $1::int
			ORDER BY e.fecha_fin_garantia, e.codigo_patrimonial
		`, dias, fecha)
	case "mantenimiento_programado":
		rows, err = q.Query(ctx, `
			SELECT e.id::text, e.codigo_patrimonial, e.nombre,
			       to_char(e.fecha_proximo_mantenimiento, 'YYYY-MM-DD'),
			       (e.fecha_proximo_mantenimiento - $2::date)::int
			FROM core.equipos e
			WHERE e.estado <> 'dado_de_baja'
			  AND e.fecha_proximo_mantenimiento IS NOT NULL
			  AND e.fecha_proximo_mantenimiento >= $2::date
			  AND e.fecha_proximo_mantenimiento <= $2::date + $1::int
			ORDER BY e.fecha_proximo_mantenimiento, e.codigo_patrimonial
		`, dias, fecha)
	case "sin_movimiento":
		rows, err = q.Query(ctx, `
			SELECT s.id, s.codigo_patrimonial, s.nombre, s.ultimo, s.dias
			FROM (
				SELECT e.id::text AS id, e.codigo_patrimonial, e.nombre,
				       COALESCE(to_char(e.ultimo_movimiento_en AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"'), '') AS ultimo,
				       ($2::date - COALESCE(e.ultimo_movimiento_en::date, e.creado_en::date))::int AS dias
				FROM core.equipos e
				WHERE e.estado <> 'dado_de_baja'
			) s
			WHERE s.dias >= $1::int
			ORDER BY s.dias DESC, s.codigo_patrimonial
		`, dias, fecha)
	default:
		return nil, fmt.Errorf("regla de alerta desconocida: %s", clave)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []alertCandidate
	for rows.Next() {
		var item alertCandidate
		if err := rows.Scan(&item.EquipoID, &item.Codigo, &item.Nombre, &item.FechaISO, &item.Dias); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func insertAlertAndOutbox(ctx context.Context, tx pgx.Tx, clave, fecha string, c alertCandidate) (bool, error) {
	eventID := uuid.New()
	if eventID == "" {
		return false, errors.New("no se pudo generar el identificador del evento")
	}

	var alertID string
	err := tx.QueryRow(ctx, `
		INSERT INTO core.alertas_generadas (regla_clave, equipo_id, fecha_evaluacion, event_id)
		VALUES ($1, $2, $3::date, $4)
		ON CONFLICT (regla_clave, equipo_id, fecha_evaluacion) DO NOTHING
		RETURNING id::text
	`, clave, c.EquipoID, fecha, eventID).Scan(&alertID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		return false, err
	}

	payload := map[string]any{
		"event_id":           eventID,
		"equipo_id":          c.EquipoID,
		"codigo_patrimonial": c.Codigo,
		"nombre":             c.Nombre,
		"fecha_evaluacion":   fecha,
	}
	var subject string
	switch clave {
	case "garantia_por_vencer":
		subject = "core.alerta.garantia_por_vencer"
		payload["fecha_fin_garantia"] = c.FechaISO
		payload["dias_restantes"] = c.Dias
	case "sin_movimiento":
		subject = "core.alerta.sin_movimiento"
		if c.FechaISO != "" {
			payload["ultimo_movimiento_en"] = c.FechaISO
		} else {
			payload["ultimo_movimiento_en"] = nil
		}
		payload["dias_sin_movimiento"] = c.Dias
	case "mantenimiento_programado":
		subject = "core.alerta.mantenimiento_programado"
		payload["fecha_proximo_mantenimiento"] = c.FechaISO
		payload["dias_restantes"] = c.Dias
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return false, err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO core.outbox_eventos (event_id, tipo, payload)
		VALUES ($1, $2, $3)
		ON CONFLICT (event_id) DO NOTHING
	`, eventID, subject, body); err != nil {
		return false, err
	}
	return true, nil
}

// --- Outbox ---

type outboxRepository interface {
	pendingOutbox(ctx context.Context, limit int) ([]EventoOutbox, error)
	markOutboxPublished(ctx context.Context, id int64) error
	markOutboxFailed(ctx context.Context, id int64, message string, next time.Time) error
}

type outboxStore struct {
	pool *pgxpool.Pool
}

func newOutboxStore(pool *pgxpool.Pool) *outboxStore {
	return &outboxStore{pool: pool}
}

func (r *outboxStore) pendingOutbox(ctx context.Context, limit int) ([]EventoOutbox, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, event_id::text, tipo, payload, intentos
		FROM core.outbox_eventos
		WHERE publicado_en IS NULL
		  AND (siguiente_intento_en IS NULL OR siguiente_intento_en <= now())
		ORDER BY id
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []EventoOutbox
	for rows.Next() {
		var event EventoOutbox
		if err := rows.Scan(&event.ID, &event.EventID, &event.Tipo, &event.Payload, &event.Intentos); err != nil {
			return nil, err
		}
		events = append(events, event)
	}
	return events, rows.Err()
}

func (r *outboxStore) markOutboxPublished(ctx context.Context, id int64) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE core.outbox_eventos
		SET publicado_en = now(), siguiente_intento_en = NULL, ultimo_error = NULL
		WHERE id = $1
	`, id)
	return err
}

func (r *outboxStore) markOutboxFailed(ctx context.Context, id int64, message string, next time.Time) error {
	if len(message) > 500 {
		message = message[:500]
	}
	_, err := r.pool.Exec(ctx, `
		UPDATE core.outbox_eventos
		SET intentos = intentos + 1,
		    siguiente_intento_en = $2,
		    ultimo_error = $3
		WHERE id = $1
	`, id, next, message)
	return err
}
