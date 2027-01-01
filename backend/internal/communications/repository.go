package communications

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// repository concentra las consultas SQL del esquema communications. El
// servicio nunca arma SQL: recibe modelos ya validados y decide transacciones.
type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

// --- Notificaciones ---

func (r *Repository) listNotificaciones(ctx context.Context, sub string, filter NotificacionFilter) ([]Notificacion, int, int, error) {
	var total, unread int
	if err := r.pool.QueryRow(ctx, `
		SELECT count(*)
		FROM communications.notificaciones
		WHERE destinatario_sub = $1
		  AND ($2 = '' OR tipo = $2)
		  AND ($3 = '' OR creado_en >= $3::date)
		  AND ($4 = '' OR creado_en < ($4::date + INTERVAL '1 day'))
	`, sub, filter.Tipo, filter.Desde, filter.Hasta).Scan(&total); err != nil {
		return nil, 0, 0, err
	}
	if err := r.pool.QueryRow(ctx, `
		SELECT count(*)
		FROM communications.notificaciones
		WHERE destinatario_sub = $1 AND leida_en IS NULL
	`, sub).Scan(&unread); err != nil {
		return nil, 0, 0, err
	}

	offset := (filter.Page - 1) * filter.PageSize
	rows, err := r.pool.Query(ctx, `
		SELECT id::text, tipo, titulo, cuerpo,
		       COALESCE(referencia_tipo, ''), COALESCE(referencia_id::text, ''),
		       leida_en, creado_en
		FROM communications.notificaciones
		WHERE destinatario_sub = $1
		  AND ($2 = '' OR tipo = $2)
		  AND ($3 = '' OR creado_en >= $3::date)
		  AND ($4 = '' OR creado_en < ($4::date + INTERVAL '1 day'))
		ORDER BY creado_en DESC, id DESC
		LIMIT $5 OFFSET $6
	`, sub, filter.Tipo, filter.Desde, filter.Hasta, filter.PageSize, offset)
	if err != nil {
		return nil, 0, 0, err
	}
	defer rows.Close()

	items := make([]Notificacion, 0)
	for rows.Next() {
		var item Notificacion
		if err := rows.Scan(
			&item.ID, &item.Tipo, &item.Titulo, &item.Cuerpo,
			&item.ReferenciaTipo, &item.ReferenciaID,
			&item.LeidaEn, &item.CreadoEn,
		); err != nil {
			return nil, 0, 0, err
		}
		item.Leida = item.LeidaEn != nil
		item.Enlace = NotificationLink(item.ReferenciaTipo, item.ReferenciaID)
		items = append(items, item)
	}
	return items, total, unread, rows.Err()
}

func (r *Repository) countUnreadNotifications(ctx context.Context, sub string) (int, error) {
	var unread int
	err := r.pool.QueryRow(ctx, `
		SELECT count(*) FROM communications.notificaciones
		WHERE destinatario_sub = $1 AND leida_en IS NULL
	`, sub).Scan(&unread)
	return unread, err
}

func (r *Repository) setNotificationRead(ctx context.Context, sub, id string, read bool) (*Notificacion, error) {
	var item Notificacion
	err := r.pool.QueryRow(ctx, `
		UPDATE communications.notificaciones
		SET leida_en = CASE WHEN $3 THEN COALESCE(leida_en, now()) ELSE NULL END
		WHERE id = $1 AND destinatario_sub = $2
		RETURNING id::text, tipo, titulo, cuerpo,
		          COALESCE(referencia_tipo, ''), COALESCE(referencia_id::text, ''),
		          leida_en, creado_en
	`, id, sub, read).Scan(
		&item.ID, &item.Tipo, &item.Titulo, &item.Cuerpo,
		&item.ReferenciaTipo, &item.ReferenciaID,
		&item.LeidaEn, &item.CreadoEn,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	item.Leida = item.LeidaEn != nil
	item.Enlace = NotificationLink(item.ReferenciaTipo, item.ReferenciaID)
	return &item, nil
}

// --- Preferencias ---

func (r *Repository) getPreferencias(ctx context.Context, sub string) (Preferencias, error) {
	prefs := DefaultPreferencias()
	var updated time.Time
	err := r.pool.QueryRow(ctx, `
		SELECT correo_mensajes, correo_alertas, correo_comunicados, actualizado_en
		FROM communications.preferencias_notificacion
		WHERE usuario_sub = $1
	`, sub).Scan(&prefs.CorreoMensajes, &prefs.CorreoAlertas, &prefs.CorreoComunicados, &updated)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return prefs, nil
		}
		return Preferencias{}, err
	}
	prefs.ActualizadoEn = &updated
	return prefs, nil
}

func (r *Repository) upsertPreferencias(ctx context.Context, sub string, prefs Preferencias) (Preferencias, error) {
	var updated time.Time
	err := r.pool.QueryRow(ctx, `
		INSERT INTO communications.preferencias_notificacion
			(usuario_sub, correo_mensajes, correo_alertas, correo_comunicados, actualizado_en)
		VALUES ($1, $2, $3, $4, now())
		ON CONFLICT (usuario_sub) DO UPDATE SET
			correo_mensajes = EXCLUDED.correo_mensajes,
			correo_alertas = EXCLUDED.correo_alertas,
			correo_comunicados = EXCLUDED.correo_comunicados,
			actualizado_en = now()
		RETURNING correo_mensajes, correo_alertas, correo_comunicados, actualizado_en
	`, sub, prefs.CorreoMensajes, prefs.CorreoAlertas, prefs.CorreoComunicados).Scan(
		&prefs.CorreoMensajes, &prefs.CorreoAlertas, &prefs.CorreoComunicados, &updated,
	)
	if err != nil {
		return Preferencias{}, err
	}
	prefs.ActualizadoEn = &updated
	return prefs, nil
}

// emailEnabled consulta una preferencia concreta (columna dura, nunca viene
// del cliente). La ausencia de fila equivale a permitir el correo.
func (r *Repository) emailEnabled(ctx context.Context, sub, column string) (bool, error) {
	if column != "correo_mensajes" && column != "correo_alertas" && column != "correo_comunicados" {
		return false, fmt.Errorf("preferencia desconocida: %s", column)
	}
	var enabled bool
	err := r.pool.QueryRow(ctx, `
		SELECT `+column+`
		FROM communications.preferencias_notificacion
		WHERE usuario_sub = $1
	`, sub).Scan(&enabled)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return true, nil
		}
		return false, err
	}
	return enabled, nil
}

// --- Plantillas ---

func (r *Repository) listPlantillas(ctx context.Context) ([]PlantillaCorreo, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT clave, nombre, asunto, cuerpo_html, cuerpo_texto,
		       COALESCE(descripcion, ''), COALESCE(actualizado_por_sub, ''), actualizado_en
		FROM communications.plantillas_correo
		ORDER BY CASE clave
			WHEN 'alerta_garantia' THEN 1
			WHEN 'alerta_sin_movimiento' THEN 2
			WHEN 'alerta_mantenimiento' THEN 3
			WHEN 'comunicado' THEN 4
			WHEN 'mensaje_nuevo' THEN 5
			ELSE 99
		END
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]PlantillaCorreo, 0)
	for rows.Next() {
		var item PlantillaCorreo
		if err := rows.Scan(
			&item.Clave, &item.Nombre, &item.Asunto, &item.CuerpoHTML, &item.CuerpoTexto,
			&item.Descripcion, &item.ActualizadoPorSub, &item.ActualizadoEn,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *Repository) getPlantilla(ctx context.Context, clave string) (*PlantillaCorreo, error) {
	var item PlantillaCorreo
	err := r.pool.QueryRow(ctx, `
		SELECT clave, nombre, asunto, cuerpo_html, cuerpo_texto,
		       COALESCE(descripcion, ''), COALESCE(actualizado_por_sub, ''), actualizado_en
		FROM communications.plantillas_correo
		WHERE clave = $1
	`, clave).Scan(
		&item.Clave, &item.Nombre, &item.Asunto, &item.CuerpoHTML, &item.CuerpoTexto,
		&item.Descripcion, &item.ActualizadoPorSub, &item.ActualizadoEn,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &item, nil
}

func (r *Repository) updatePlantilla(ctx context.Context, clave string, input PlantillaCorreoInput, actorSub string) (*PlantillaCorreo, error) {
	var item PlantillaCorreo
	err := r.pool.QueryRow(ctx, `
		UPDATE communications.plantillas_correo
		SET asunto = $2, cuerpo_html = $3, cuerpo_texto = $4,
		    actualizado_por_sub = $5, actualizado_en = now()
		WHERE clave = $1
		RETURNING clave, nombre, asunto, cuerpo_html, cuerpo_texto,
		          COALESCE(descripcion, ''), COALESCE(actualizado_por_sub, ''), actualizado_en
	`, clave, input.Asunto, input.CuerpoHTML, input.CuerpoTexto, actorSub).Scan(
		&item.Clave, &item.Nombre, &item.Asunto, &item.CuerpoHTML, &item.CuerpoTexto,
		&item.Descripcion, &item.ActualizadoPorSub, &item.ActualizadoEn,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &item, nil
}

// --- Lote de correo ---

type pendingEmail struct {
	ClaveIdempotencia string
	PlantillaClave    string
	DestinatarioSub   string
	DestinatarioEmail string
	Asunto            string
	CuerpoHTML        string
	CuerpoTexto       string
}

func insertPendingEmail(ctx context.Context, tx pgx.Tx, item pendingEmail) (bool, error) {
	tag, err := tx.Exec(ctx, `
		INSERT INTO communications.entregas_correo
			(clave_idempotencia, plantilla_clave, destinatario_sub, destinatario_email,
			 asunto, cuerpo_html, cuerpo_texto)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (clave_idempotencia) DO NOTHING
	`, item.ClaveIdempotencia, item.PlantillaClave, item.DestinatarioSub, item.DestinatarioEmail,
		item.Asunto, item.CuerpoHTML, item.CuerpoTexto)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() == 1, nil
}

// --- Comunicados ---

type comunicadoInsert struct {
	ComunicadoID string
	Input        ComunicadoInput
	ActorSub     string
	Recipients   []DirectorioUsuario
	Emails       []pendingEmail
}

func (r *Repository) publishComunicado(ctx context.Context, params comunicadoInsert) (*ComunicadoResult, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var creadoEn time.Time
	var storedID string
	if err := tx.QueryRow(ctx, `
		INSERT INTO communications.comunicados
			(id, titulo, cuerpo, destinatario_tipo, rol_id, enviar_correo, creado_por_sub)
		VALUES ($1, $2, $3, $4, NULLIF($5, '')::uuid, $6, $7)
		RETURNING id::text, creado_en
	`, params.ComunicadoID, params.Input.Titulo, params.Input.Cuerpo, params.Input.DestinatarioTipo,
		params.Input.RolID, params.Input.EnviarCorreo, params.ActorSub).Scan(&storedID, &creadoEn); err != nil {
		return nil, err
	}

	for _, recipient := range params.Recipients {
		if _, err := tx.Exec(ctx, `
			INSERT INTO communications.notificaciones
				(destinatario_sub, tipo, titulo, cuerpo, referencia_tipo, referencia_id, comunicado_id)
			VALUES ($1, 'comunicado', $2, $3, 'comunicado', $4, $4)
		`, recipient.Sub, params.Input.Titulo, params.Input.Cuerpo, storedID); err != nil {
			return nil, err
		}
	}

	encolados := 0
	for _, mail := range params.Emails {
		inserted, err := insertPendingEmail(ctx, tx, mail)
		if err != nil {
			return nil, err
		}
		if inserted {
			encolados++
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &ComunicadoResult{
		ID:               storedID,
		Titulo:           params.Input.Titulo,
		DestinatarioTipo: params.Input.DestinatarioTipo,
		RolID:            params.Input.RolID,
		EnviarCorreo:     params.Input.EnviarCorreo,
		Destinatarios:    len(params.Recipients),
		CorreosEncolados: encolados,
		CreadoEn:         creadoEn,
	}, nil
}

// ComunicadoResumen es una fila del histórico de comunicados publicado.
type ComunicadoResumen struct {
	ID               string    `json:"id"`
	Titulo           string    `json:"titulo"`
	Cuerpo           string    `json:"cuerpo"`
	DestinatarioTipo string    `json:"destinatario_tipo"`
	RolID            string    `json:"rol_id,omitempty"`
	EnviarCorreo     bool      `json:"enviar_correo"`
	Destinatarios    int       `json:"destinatarios"`
	CorreosEncolados int       `json:"correos_encolados"`
	CreadoPorSub     string    `json:"creado_por_sub,omitempty"`
	CreadoEn         time.Time `json:"creado_en"`
}

type ComunicadoPage struct {
	Comunicados  []ComunicadoResumen `json:"comunicados"`
	Total        int                 `json:"total"`
	Pagina       int                 `json:"pagina"`
	PorPagina    int                 `json:"por_pagina"`
	TotalPaginas int                 `json:"total_paginas"`
}

func (r *Repository) listComunicados(ctx context.Context, page, pageSize int) (ComunicadoPage, error) {
	var total int
	if err := r.pool.QueryRow(ctx, `SELECT count(*) FROM communications.comunicados`).Scan(&total); err != nil {
		return ComunicadoPage{}, err
	}
	rows, err := r.pool.Query(ctx, `
		SELECT c.id::text, c.titulo, c.cuerpo, c.destinatario_tipo,
		       COALESCE(c.rol_id::text, ''), c.enviar_correo,
		       (SELECT count(*) FROM communications.notificaciones n WHERE n.comunicado_id = c.id),
		       (SELECT count(*) FROM communications.entregas_correo e
		         WHERE e.clave_idempotencia LIKE 'comunicado:' || c.id::text || ':%'),
		       c.creado_por_sub, c.creado_en
		FROM communications.comunicados c
		ORDER BY c.creado_en DESC, c.id DESC
		LIMIT $1 OFFSET $2
	`, pageSize, (page-1)*pageSize)
	if err != nil {
		return ComunicadoPage{}, err
	}
	defer rows.Close()

	items := make([]ComunicadoResumen, 0)
	for rows.Next() {
		var item ComunicadoResumen
		if err := rows.Scan(
			&item.ID, &item.Titulo, &item.Cuerpo, &item.DestinatarioTipo, &item.RolID,
			&item.EnviarCorreo, &item.Destinatarios, &item.CorreosEncolados,
			&item.CreadoPorSub, &item.CreadoEn,
		); err != nil {
			return ComunicadoPage{}, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return ComunicadoPage{}, err
	}
	return ComunicadoPage{
		Comunicados:  items,
		Total:        total,
		Pagina:       page,
		PorPagina:    pageSize,
		TotalPaginas: totalPages(total, pageSize),
	}, nil
}

// --- Alertas ---

// AlertEvent es el evento de dominio que core-api publica en NATS cuando una
// regla de alerta encuentra un equipo afectado.
type AlertEvent struct {
	EventID                   string
	Subject                   string
	EquipoID                  string
	CodigoPatrimonial         string
	Nombre                    string
	FechaEvaluacion           string
	FechaFinGarantia          string
	FechaProximoMantenimiento string
	UltimoMovimientoEn        string
	DiasRestantes             int
	DiasSinMovimiento         int
}

type alertInsert struct {
	Event       AlertEvent
	TemplateKey string
	Titulo      string
	Cuerpo      string
	Recipients  []DirectorioUsuario
	Emails      []pendingEmail
}

// processAlertEvent registra el evento y crea notificaciones y correos en una
// única transacción. Si el event_id ya estaba procesado no hace nada y
// devuelve duplicate=true (idempotencia, RNF-21).
func (r *Repository) processAlertEvent(ctx context.Context, params alertInsert) (notificaciones int, correos int, duplicate bool, err error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return 0, 0, false, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	tag, err := tx.Exec(ctx, `
		INSERT INTO communications.eventos_procesados (event_id, tipo)
		VALUES ($1, $2)
		ON CONFLICT (event_id) DO NOTHING
	`, params.Event.EventID, params.Event.Subject)
	if err != nil {
		return 0, 0, false, err
	}
	if tag.RowsAffected() == 0 {
		if err := tx.Commit(ctx); err != nil {
			return 0, 0, false, err
		}
		return 0, 0, true, nil
	}

	for _, recipient := range params.Recipients {
		if _, err := tx.Exec(ctx, `
			INSERT INTO communications.notificaciones
				(destinatario_sub, tipo, titulo, cuerpo, referencia_tipo, referencia_id)
			VALUES ($1, $2, $3, $4, 'equipo', $5)
		`, recipient.Sub, params.TemplateKey, params.Titulo, params.Cuerpo, params.Event.EquipoID); err != nil {
			return 0, 0, false, err
		}
		notificaciones++
	}
	for _, mail := range params.Emails {
		inserted, err := insertPendingEmail(ctx, tx, mail)
		if err != nil {
			return 0, 0, false, err
		}
		if inserted {
			correos++
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, 0, false, err
	}
	return notificaciones, correos, false, nil
}

// --- Mensajería ---

type createHiloParams struct {
	HiloID      string
	MensajeID   string
	CreadorSub  string
	DestinoSub  string
	Asunto      string
	Cuerpo      string
	EquipoID    string
	Etiqueta    string
	TituloNotif string
	CuerpoNotif string
	Email       *pendingEmail
}

func (r *Repository) createHilo(ctx context.Context, params createHiloParams) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var contextoID any
	var contextoTipo any
	var etiqueta any
	if params.EquipoID != "" {
		contextoTipo = "equipo"
		contextoID = params.EquipoID
		etiqueta = params.Etiqueta
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO communications.hilos
			(id, asunto, contexto_tipo, contexto_id, contexto_etiqueta, creado_por_sub)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, params.HiloID, params.Asunto, contextoTipo, contextoID, etiqueta, params.CreadorSub); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO communications.hilo_participantes (hilo_id, usuario_sub, rol_hilo, ultimo_leido_en)
		VALUES ($1, $2, 'creador', now()), ($1, $3, 'destinatario', NULL)
	`, params.HiloID, params.CreadorSub, params.DestinoSub); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO communications.mensajes (id, hilo_id, autor_sub, cuerpo)
		VALUES ($1, $2, $3, $4)
	`, params.MensajeID, params.HiloID, params.CreadorSub, params.Cuerpo); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO communications.notificaciones
			(destinatario_sub, tipo, titulo, cuerpo, referencia_tipo, referencia_id)
		VALUES ($1, 'mensaje_nuevo', $2, $3, 'hilo', $4)
	`, params.DestinoSub, params.TituloNotif, params.CuerpoNotif, params.HiloID); err != nil {
		return err
	}
	if params.Email != nil {
		if _, err := insertPendingEmail(ctx, tx, *params.Email); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

type addMessageParams struct {
	MensajeID   string
	HiloID      string
	AutorSub    string
	DestinoSub  string
	Cuerpo      string
	TituloNotif string
	CuerpoNotif string
	Email       *pendingEmail
}

func (r *Repository) addMessage(ctx context.Context, params addMessageParams) (time.Time, error) {
	createdAt := time.Now().UTC()
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return createdAt, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if err := tx.QueryRow(ctx, `
		INSERT INTO communications.mensajes (id, hilo_id, autor_sub, cuerpo)
		VALUES ($1, $2, $3, $4)
		RETURNING creado_en
	`, params.MensajeID, params.HiloID, params.AutorSub, params.Cuerpo).Scan(&createdAt); err != nil {
		return createdAt, err
	}
	if _, err := tx.Exec(ctx, `
		UPDATE communications.hilos
		SET ultimo_mensaje_en = now()
		WHERE id = $1
	`, params.HiloID); err != nil {
		return createdAt, err
	}
	// El autor acaba de leer su propio mensaje y todo lo anterior del hilo.
	if _, err := tx.Exec(ctx, `
		UPDATE communications.hilo_participantes
		SET ultimo_leido_en = now()
		WHERE hilo_id = $1 AND usuario_sub = $2
	`, params.HiloID, params.AutorSub); err != nil {
		return createdAt, err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO communications.notificaciones
			(destinatario_sub, tipo, titulo, cuerpo, referencia_tipo, referencia_id)
		VALUES ($1, 'mensaje_nuevo', $2, $3, 'hilo', $4)
	`, params.DestinoSub, params.TituloNotif, params.CuerpoNotif, params.HiloID); err != nil {
		return createdAt, err
	}
	if params.Email != nil {
		if _, err := insertPendingEmail(ctx, tx, *params.Email); err != nil {
			return createdAt, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return createdAt, err
	}
	return createdAt, nil
}

// hiloAccess devuelve el otro participante y el asunto si el usuario
// pertenece al hilo. Si no es participante devuelve ErrNotFound (no se revela
// la existencia de hilos ajenos).
func (r *Repository) hiloAccess(ctx context.Context, hiloID, sub string) (otroSub, asunto string, err error) {
	err = r.pool.QueryRow(ctx, `
		SELECT other.usuario_sub, h.asunto
		FROM communications.hilos h
		JOIN communications.hilo_participantes mine
		  ON mine.hilo_id = h.id AND mine.usuario_sub = $2
		JOIN communications.hilo_participantes other
		  ON other.hilo_id = h.id AND other.usuario_sub <> $2
		WHERE h.id = $1
	`, hiloID, sub).Scan(&otroSub, &asunto)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", "", ErrNotFound
		}
		return "", "", err
	}
	return otroSub, asunto, nil
}

type hiloListParams struct {
	Sub      string
	Folder   string
	Page     int
	PageSize int
}

func (r *Repository) listHilos(ctx context.Context, params hiloListParams) (BandejaPage, int, error) {
	var total int
	if err := r.pool.QueryRow(ctx, `
		SELECT count(*)
		FROM communications.hilos h
		JOIN communications.hilo_participantes p
		  ON p.hilo_id = h.id AND p.usuario_sub = $1
		WHERE ($2 = ''
		       OR ($2 = 'recibidos' AND p.rol_hilo = 'destinatario')
		       OR ($2 = 'enviados' AND p.rol_hilo = 'creador'))
	`, params.Sub, params.Folder).Scan(&total); err != nil {
		return BandejaPage{}, 0, err
	}

	rows, err := r.pool.Query(ctx, `
		SELECT h.id::text, h.asunto,
		       COALESCE(h.contexto_tipo, ''), COALESCE(h.contexto_id::text, ''), COALESCE(h.contexto_etiqueta, ''),
		       p.rol_hilo, h.ultimo_mensaje_en,
		       other.usuario_sub, COALESCE(lm.cuerpo, ''), COALESCE(lm.autor_sub, ''),
		       (SELECT count(*) FROM communications.mensajes m
		         WHERE m.hilo_id = h.id AND m.autor_sub <> $1
		           AND (p.ultimo_leido_en IS NULL OR m.creado_en > p.ultimo_leido_en))
		FROM communications.hilos h
		JOIN communications.hilo_participantes p
		  ON p.hilo_id = h.id AND p.usuario_sub = $1
		JOIN communications.hilo_participantes other
		  ON other.hilo_id = h.id AND other.usuario_sub <> $1
		LEFT JOIN LATERAL (
			SELECT cuerpo, autor_sub FROM communications.mensajes
			WHERE hilo_id = h.id
			ORDER BY creado_en DESC, id DESC
			LIMIT 1
		) lm ON true
		WHERE ($2 = ''
		       OR ($2 = 'recibidos' AND p.rol_hilo = 'destinatario')
		       OR ($2 = 'enviados' AND p.rol_hilo = 'creador'))
		ORDER BY h.ultimo_mensaje_en DESC, h.id DESC
		LIMIT $3 OFFSET $4
	`, params.Sub, params.Folder, params.PageSize, (params.Page-1)*params.PageSize)
	if err != nil {
		return BandejaPage{}, 0, err
	}
	defer rows.Close()

	items := make([]HiloResumen, 0)
	for rows.Next() {
		var item HiloResumen
		var otroSub string
		if err := rows.Scan(
			&item.ID, &item.Asunto,
			&item.ContextoTipo, &item.ContextoID, &item.ContextoEtiqueta,
			&item.MiRol, &item.UltimoMensajeEn,
			&otroSub, &item.UltimoMensaje, &item.UltimoAutorSub,
			&item.NoLeidos,
		); err != nil {
			return BandejaPage{}, 0, err
		}
		item.OtroUsuario = Participante{Sub: otroSub, Activo: true}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return BandejaPage{}, 0, err
	}

	unreadTotal, err := r.countUnreadMessages(ctx, params.Sub)
	if err != nil {
		return BandejaPage{}, 0, err
	}
	return BandejaPage{
		Carpeta:       params.Folder,
		Hilos:         items,
		Total:         total,
		Pagina:        params.Page,
		PorPagina:     params.PageSize,
		TotalPaginas:  totalPages(total, params.PageSize),
		NoLeidosTotal: unreadTotal,
	}, unreadTotal, nil
}

func (r *Repository) countUnreadMessages(ctx context.Context, sub string) (int, error) {
	var unread int
	err := r.pool.QueryRow(ctx, `
		SELECT count(*)
		FROM communications.mensajes m
		JOIN communications.hilo_participantes p
		  ON p.hilo_id = m.hilo_id AND p.usuario_sub = $1
		WHERE m.autor_sub <> $1
		  AND (p.ultimo_leido_en IS NULL OR m.creado_en > p.ultimo_leido_en)
	`, sub).Scan(&unread)
	return unread, err
}

func (r *Repository) getHilo(ctx context.Context, hiloID, sub string, markRead bool) (*HiloDetalle, error) {
	var detail HiloDetalle
	var otroSub string
	err := r.pool.QueryRow(ctx, `
		SELECT h.id::text, h.asunto,
		       COALESCE(h.contexto_tipo, ''), COALESCE(h.contexto_id::text, ''), COALESCE(h.contexto_etiqueta, ''),
		       p.rol_hilo, h.ultimo_mensaje_en,
		       other.usuario_sub,
		       COALESCE(lm.cuerpo, ''), COALESCE(lm.autor_sub, '')
		FROM communications.hilos h
		JOIN communications.hilo_participantes p
		  ON p.hilo_id = h.id AND p.usuario_sub = $2
		JOIN communications.hilo_participantes other
		  ON other.hilo_id = h.id AND other.usuario_sub <> $2
		LEFT JOIN LATERAL (
			SELECT cuerpo, autor_sub FROM communications.mensajes
			WHERE hilo_id = h.id
			ORDER BY creado_en DESC, id DESC
			LIMIT 1
		) lm ON true
		WHERE h.id = $1
	`, hiloID, sub).Scan(
		&detail.ID, &detail.Asunto,
		&detail.ContextoTipo, &detail.ContextoID, &detail.ContextoEtiqueta,
		&detail.MiRol, &detail.UltimoMensajeEn,
		&otroSub, &detail.UltimoMensaje, &detail.UltimoAutorSub,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	detail.OtroUsuario = Participante{Sub: otroSub, Activo: true}

	partRows, err := r.pool.Query(ctx, `
		SELECT usuario_sub, rol_hilo
		FROM communications.hilo_participantes
		WHERE hilo_id = $1
		ORDER BY CASE rol_hilo WHEN 'creador' THEN 1 ELSE 2 END
	`, hiloID)
	if err != nil {
		return nil, err
	}
	for partRows.Next() {
		var part Participante
		if err := partRows.Scan(&part.Sub, &part.Rol); err != nil {
			partRows.Close()
			return nil, err
		}
		part.Activo = true
		detail.Participantes = append(detail.Participantes, part)
	}
	if err := partRows.Err(); err != nil {
		partRows.Close()
		return nil, err
	}
	partRows.Close()

	msgRows, err := r.pool.Query(ctx, `
		SELECT id::text, hilo_id::text, autor_sub, cuerpo, creado_en
		FROM communications.mensajes
		WHERE hilo_id = $1
		ORDER BY creado_en, id
	`, hiloID)
	if err != nil {
		return nil, err
	}
	defer msgRows.Close()
	for msgRows.Next() {
		var msg Mensaje
		if err := msgRows.Scan(&msg.ID, &msg.HiloID, &msg.AutorSub, &msg.Cuerpo, &msg.CreadoEn); err != nil {
			return nil, err
		}
		detail.Mensajes = append(detail.Mensajes, msg)
	}
	if err := msgRows.Err(); err != nil {
		return nil, err
	}

	if markRead {
		if _, err := r.pool.Exec(ctx, `
			UPDATE communications.hilo_participantes
			SET ultimo_leido_en = now()
			WHERE hilo_id = $1 AND usuario_sub = $2
		`, hiloID, sub); err != nil {
			return nil, err
		}
	}

	// No leer en la respuesta: el detalle refleja el estado previo del
	// participante, el contador de no leídos se refresca aparte.
	detail.NoLeidos = 0
	return &detail, nil
}

// --- Cola de correo (worker) ---

type EntregaCorreo struct {
	ID                string     `json:"id"`
	PlantillaClave    string     `json:"plantilla_clave,omitempty"`
	DestinatarioEmail string     `json:"destinatario_email"`
	Asunto            string     `json:"asunto"`
	CuerpoHTML        string     `json:"-"`
	CuerpoTexto       string     `json:"-"`
	Estado            string     `json:"estado"`
	Intentos          int        `json:"intentos"`
	MaxIntentos       int        `json:"max_intentos"`
	UltimoError       string     `json:"ultimo_error,omitempty"`
	EnviadoEn         *time.Time `json:"enviado_en,omitempty"`
	CreadoEn          time.Time  `json:"creado_en"`
}

func (r *Repository) pendingEmails(ctx context.Context, limit int) ([]EntregaCorreo, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id::text, COALESCE(plantilla_clave, ''), destinatario_email, asunto,
		       cuerpo_html, cuerpo_texto, intentos, max_intentos
		FROM communications.entregas_correo
		WHERE estado = 'pendiente'
		  AND (siguiente_intento_en IS NULL OR siguiente_intento_en <= now())
		ORDER BY creado_en, id
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]EntregaCorreo, 0)
	for rows.Next() {
		var item EntregaCorreo
		if err := rows.Scan(
			&item.ID, &item.PlantillaClave, &item.DestinatarioEmail, &item.Asunto,
			&item.CuerpoHTML, &item.CuerpoTexto, &item.Intentos, &item.MaxIntentos,
		); err != nil {
			return nil, err
		}
		item.Estado = "pendiente"
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *Repository) markEmailSent(ctx context.Context, id string) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE communications.entregas_correo
		SET estado = 'enviado', intentos = intentos + 1,
		    enviado_en = now(), siguiente_intento_en = NULL, ultimo_error = NULL
		WHERE id = $1
	`, id)
	return err
}

func (r *Repository) markEmailFailed(ctx context.Context, id, message string, next time.Time, final bool) error {
	if len(message) > 500 {
		message = message[:500]
	}
	estado := "pendiente"
	var nextValue any = next
	if final {
		estado = "fallido"
		nextValue = nil
	}
	_, err := r.pool.Exec(ctx, `
		UPDATE communications.entregas_correo
		SET estado = $2, intentos = intentos + 1, ultimo_error = $3,
		    siguiente_intento_en = $4
		WHERE id = $1
	`, id, estado, message, nextValue)
	return err
}

func (r *Repository) listEntregas(ctx context.Context, page, pageSize int) (EntregaPage, error) {
	var total int
	if err := r.pool.QueryRow(ctx, `SELECT count(*) FROM communications.entregas_correo`).Scan(&total); err != nil {
		return EntregaPage{}, err
	}
	rows, err := r.pool.Query(ctx, `
		SELECT id::text, COALESCE(plantilla_clave, ''), destinatario_email, asunto,
		       estado, intentos, max_intentos, COALESCE(ultimo_error, ''),
		       enviado_en, creado_en
		FROM communications.entregas_correo
		ORDER BY creado_en DESC, id DESC
		LIMIT $1 OFFSET $2
	`, pageSize, (page-1)*pageSize)
	if err != nil {
		return EntregaPage{}, err
	}
	defer rows.Close()

	items := make([]EntregaCorreo, 0)
	for rows.Next() {
		var item EntregaCorreo
		if err := rows.Scan(
			&item.ID, &item.PlantillaClave, &item.DestinatarioEmail, &item.Asunto,
			&item.Estado, &item.Intentos, &item.MaxIntentos, &item.UltimoError,
			&item.EnviadoEn, &item.CreadoEn,
		); err != nil {
			return EntregaPage{}, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return EntregaPage{}, err
	}
	return EntregaPage{
		Entregas:     items,
		Total:        total,
		Pagina:       page,
		PorPagina:    pageSize,
		TotalPaginas: totalPages(total, pageSize),
	}, nil
}

type EntregaPage struct {
	Entregas     []EntregaCorreo `json:"entregas"`
	Total        int             `json:"total"`
	Pagina       int             `json:"pagina"`
	PorPagina    int             `json:"por_pagina"`
	TotalPaginas int             `json:"total_paginas"`
}

// NormalizeFolder limpia el parámetro de carpeta de la bandeja.
func NormalizeFolder(raw string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "", "recibidos":
		return "recibidos", nil
	case "enviados":
		return "enviados", nil
	default:
		return "", invalid("La carpeta debe ser «recibidos» o «enviados»")
	}
}
