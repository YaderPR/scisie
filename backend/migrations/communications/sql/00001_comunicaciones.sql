-- +goose Up
-- Esquema communications de communication-service (RF-41 a RF-48, RNF-21,
-- RNF-22). Los usuarios se referencian por su `sub` de Rauthy (TEXT, no UUID)
-- y los equipos por UUID, sin claves foráneas entre esquemas.

-- Plantillas de correo configurables por el administrador (RF-42).
CREATE TABLE communications.plantillas_correo (
    clave TEXT PRIMARY KEY
        CHECK (clave IN ('alerta_garantia', 'alerta_sin_movimiento', 'alerta_mantenimiento', 'comunicado', 'mensaje_nuevo')),
    nombre TEXT NOT NULL CHECK (btrim(nombre) <> ''),
    asunto TEXT NOT NULL CHECK (btrim(asunto) <> ''),
    cuerpo_html TEXT NOT NULL CHECK (btrim(cuerpo_html) <> ''),
    cuerpo_texto TEXT NOT NULL CHECK (btrim(cuerpo_texto) <> ''),
    descripcion TEXT NULL,
    actualizado_por_sub TEXT NULL,
    actualizado_en TIMESTAMPTZ NOT NULL DEFAULT now()
);

INSERT INTO communications.plantillas_correo
    (clave, nombre, asunto, cuerpo_html, cuerpo_texto, descripcion)
VALUES
    (
        'alerta_garantia',
        'Alerta de garantía por vencer',
        'Garantía por vencer: {{.EquipoCodigo}}',
        '<h2>Garantía próxima a vencer</h2><p>El equipo <strong>{{.EquipoCodigo}}</strong> — {{.EquipoNombre}} vence su garantía el <strong>{{.FechaFinGarantia}}</strong> ({{.DiasRestantes}} días restantes).</p><p><a href="{{.Enlace}}">Ver equipo en SCISIE</a></p>',
        'Garantía próxima a vencer

El equipo {{.EquipoCodigo}} — {{.EquipoNombre}} vence su garantía el {{.FechaFinGarantia}} ({{.DiasRestantes}} días restantes).

Ver equipo: {{.Enlace}}',
        'Variables disponibles: EquipoCodigo, EquipoNombre, FechaFinGarantia, DiasRestantes, Enlace.'
    ),
    (
        'alerta_sin_movimiento',
        'Alerta de equipo sin movimientos',
        'Equipo sin movimientos: {{.EquipoCodigo}}',
        '<h2>Equipo sin movimientos</h2><p>El equipo <strong>{{.EquipoCodigo}}</strong> — {{.EquipoNombre}} lleva <strong>{{.DiasSinMovimiento}}</strong> días sin movimientos.</p><p>Último movimiento: {{.UltimoMovimiento}}.</p><p><a href="{{.Enlace}}">Ver equipo en SCISIE</a></p>',
        'Equipo sin movimientos

El equipo {{.EquipoCodigo}} — {{.EquipoNombre}} lleva {{.DiasSinMovimiento}} días sin movimientos.

Último movimiento: {{.UltimoMovimiento}}.

Ver equipo: {{.Enlace}}',
        'Variables disponibles: EquipoCodigo, EquipoNombre, UltimoMovimiento, DiasSinMovimiento, Enlace.'
    ),
    (
        'alerta_mantenimiento',
        'Alerta de mantenimiento programado',
        'Mantenimiento programado: {{.EquipoCodigo}}',
        '<h2>Mantenimiento programado próximo</h2><p>El equipo <strong>{{.EquipoCodigo}}</strong> — {{.EquipoNombre}} tiene mantenimiento programado para el <strong>{{.FechaProximoMantenimiento}}</strong> ({{.DiasRestantes}} días restantes).</p><p><a href="{{.Enlace}}">Ver equipo en SCISIE</a></p>',
        'Mantenimiento programado próximo

El equipo {{.EquipoCodigo}} — {{.EquipoNombre}} tiene mantenimiento programado para el {{.FechaProximoMantenimiento}} ({{.DiasRestantes}} días restantes).

Ver equipo: {{.Enlace}}',
        'Variables disponibles: EquipoCodigo, EquipoNombre, FechaProximoMantenimiento, DiasRestantes, Enlace.'
    ),
    (
        'comunicado',
        'Comunicado interno',
        'Comunicado interno: {{.Titulo}}',
        '<h2>{{.Titulo}}</h2><p style="white-space: pre-line">{{.Cuerpo}}</p><p><a href="{{.Enlace}}">Abrir SCISIE</a></p>',
        'Comunicado interno: {{.Titulo}}

{{.Cuerpo}}

Abrir SCISIE: {{.Enlace}}',
        'Variables disponibles: Titulo, Cuerpo, Enlace.'
    ),
    (
        'mensaje_nuevo',
        'Aviso de mensaje interno nuevo',
        'Nuevo mensaje de {{.Remitente}}: {{.Asunto}}',
        '<p><strong>{{.Remitente}}</strong> te envió un mensaje:</p><p><strong>{{.Asunto}}</strong></p><p style="white-space: pre-line">{{.Mensaje}}</p><p><a href="{{.Enlace}}">Responder en SCISIE</a></p>',
        '{{.Remitente}} te envió un mensaje:

Asunto: {{.Asunto}}

{{.Mensaje}}

Responder en SCISIE: {{.Enlace}}',
        'Variables disponibles: Remitente, Asunto, Mensaje, Enlace.'
    );

-- Comunicados internos unidireccionales (RF-44).
CREATE TABLE communications.comunicados (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    titulo TEXT NOT NULL CHECK (btrim(titulo) <> ''),
    cuerpo TEXT NOT NULL CHECK (btrim(cuerpo) <> ''),
    destinatario_tipo TEXT NOT NULL CHECK (destinatario_tipo IN ('todos', 'rol')),
    rol_id UUID NULL,
    enviar_correo BOOLEAN NOT NULL DEFAULT false,
    creado_por_sub TEXT NOT NULL CHECK (btrim(creado_por_sub) <> ''),
    creado_en TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT comunicados_destinatario_chk CHECK (
        (destinatario_tipo = 'todos' AND rol_id IS NULL)
        OR (destinatario_tipo = 'rol' AND rol_id IS NOT NULL)
    )
);

-- Centro de notificaciones in-app (RF-41).
CREATE TABLE communications.notificaciones (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    destinatario_sub TEXT NOT NULL CHECK (btrim(destinatario_sub) <> ''),
    tipo TEXT NOT NULL CHECK (tipo IN (
        'alerta_garantia', 'alerta_sin_movimiento', 'alerta_mantenimiento',
        'comunicado', 'mensaje_nuevo', 'sistema'
    )),
    titulo TEXT NOT NULL CHECK (btrim(titulo) <> ''),
    cuerpo TEXT NOT NULL CHECK (btrim(cuerpo) <> ''),
    referencia_tipo TEXT NULL CHECK (referencia_tipo IN ('equipo', 'hilo', 'comunicado')),
    referencia_id UUID NULL,
    comunicado_id UUID NULL REFERENCES communications.comunicados(id) ON DELETE SET NULL,
    leida_en TIMESTAMPTZ NULL,
    creado_en TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT notificaciones_referencia_chk CHECK (
        (referencia_tipo IS NULL AND referencia_id IS NULL)
        OR (referencia_tipo IS NOT NULL AND referencia_id IS NOT NULL)
    )
);

CREATE INDEX notificaciones_destinatario_leida_idx
    ON communications.notificaciones (destinatario_sub, leida_en);
CREATE INDEX notificaciones_destinatario_creado_idx
    ON communications.notificaciones (destinatario_sub, creado_en DESC, id DESC);

-- Preferencias de correo por usuario; la ausencia de fila equivale a todo true.
CREATE TABLE communications.preferencias_notificacion (
    usuario_sub TEXT PRIMARY KEY CHECK (btrim(usuario_sub) <> ''),
    correo_mensajes BOOLEAN NOT NULL DEFAULT true,
    correo_alertas BOOLEAN NOT NULL DEFAULT true,
    correo_comunicados BOOLEAN NOT NULL DEFAULT true,
    actualizado_en TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Cola persistente de correo con idempotencia y reintentos (RF-42).
CREATE TABLE communications.entregas_correo (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    clave_idempotencia TEXT NOT NULL UNIQUE CHECK (btrim(clave_idempotencia) <> ''),
    plantilla_clave TEXT NULL REFERENCES communications.plantillas_correo(clave) ON DELETE SET NULL,
    destinatario_sub TEXT NOT NULL CHECK (btrim(destinatario_sub) <> ''),
    destinatario_email TEXT NOT NULL CHECK (btrim(destinatario_email) <> ''),
    asunto TEXT NOT NULL CHECK (btrim(asunto) <> ''),
    cuerpo_html TEXT NOT NULL,
    cuerpo_texto TEXT NOT NULL,
    estado TEXT NOT NULL DEFAULT 'pendiente' CHECK (estado IN ('pendiente', 'enviado', 'fallido')),
    intentos INTEGER NOT NULL DEFAULT 0 CHECK (intentos >= 0),
    max_intentos INTEGER NOT NULL DEFAULT 5 CHECK (max_intentos > 0),
    siguiente_intento_en TIMESTAMPTZ NULL,
    ultimo_error TEXT NULL,
    enviado_en TIMESTAMPTZ NULL,
    creado_en TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX entregas_correo_pendientes_idx
    ON communications.entregas_correo (siguiente_intento_en)
    WHERE estado = 'pendiente';

-- Deduplicación de eventos consumidos desde NATS (RNF-21).
CREATE TABLE communications.eventos_procesados (
    event_id UUID PRIMARY KEY,
    tipo TEXT NOT NULL CHECK (btrim(tipo) <> ''),
    procesado_en TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Mensajería interna 1:1 con hilos (RF-45 a RF-48).
CREATE TABLE communications.hilos (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    asunto TEXT NOT NULL CHECK (btrim(asunto) <> ''),
    contexto_tipo TEXT NULL CHECK (contexto_tipo IS NULL OR contexto_tipo = 'equipo'),
    contexto_id UUID NULL,
    contexto_etiqueta TEXT NULL,
    creado_por_sub TEXT NOT NULL CHECK (btrim(creado_por_sub) <> ''),
    creado_en TIMESTAMPTZ NOT NULL DEFAULT now(),
    ultimo_mensaje_en TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT hilos_contexto_chk CHECK (
        (contexto_tipo IS NULL AND contexto_id IS NULL)
        OR (contexto_tipo IS NOT NULL AND contexto_id IS NOT NULL)
    )
);

CREATE INDEX hilos_ultimo_mensaje_idx
    ON communications.hilos (ultimo_mensaje_en DESC, id DESC);

CREATE TABLE communications.hilo_participantes (
    hilo_id UUID NOT NULL REFERENCES communications.hilos(id) ON DELETE CASCADE,
    usuario_sub TEXT NOT NULL CHECK (btrim(usuario_sub) <> ''),
    rol_hilo TEXT NOT NULL CHECK (rol_hilo IN ('creador', 'destinatario')),
    ultimo_leido_en TIMESTAMPTZ NULL,
    PRIMARY KEY (hilo_id, usuario_sub),
    CONSTRAINT hilo_participantes_rol_uidx UNIQUE (hilo_id, rol_hilo)
);

CREATE INDEX hilo_participantes_usuario_idx
    ON communications.hilo_participantes (usuario_sub);

CREATE TABLE communications.mensajes (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    hilo_id UUID NOT NULL REFERENCES communications.hilos(id) ON DELETE CASCADE,
    autor_sub TEXT NOT NULL CHECK (btrim(autor_sub) <> ''),
    cuerpo TEXT NOT NULL CHECK (length(btrim(cuerpo)) > 0),
    creado_en TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX mensajes_hilo_creado_idx
    ON communications.mensajes (hilo_id, creado_en, id);

-- Permisos mínimos del usuario de aplicación. Notificaciones solo se insertan
-- y actualizan (marcar leída); comunicados, mensajes y eventos procesados son
-- inmutables; las entregas de correo las gestiona el worker.
GRANT SELECT, INSERT, UPDATE ON communications.notificaciones TO comm_app;
GRANT SELECT, INSERT ON communications.comunicados TO comm_app;
GRANT SELECT, INSERT, UPDATE ON communications.plantillas_correo TO comm_app;
GRANT SELECT, INSERT, UPDATE ON communications.preferencias_notificacion TO comm_app;
GRANT SELECT, INSERT, UPDATE ON communications.entregas_correo TO comm_app;
GRANT SELECT, INSERT ON communications.eventos_procesados TO comm_app;
GRANT SELECT, INSERT, UPDATE ON communications.hilos TO comm_app;
GRANT SELECT, INSERT, UPDATE ON communications.hilo_participantes TO comm_app;
GRANT SELECT, INSERT ON communications.mensajes TO comm_app;

-- +goose Down
DROP TABLE IF EXISTS communications.mensajes;
DROP TABLE IF EXISTS communications.hilo_participantes;
DROP TABLE IF EXISTS communications.hilos;
DROP TABLE IF EXISTS communications.eventos_procesados;
DROP TABLE IF EXISTS communications.entregas_correo;
DROP TABLE IF EXISTS communications.preferencias_notificacion;
DROP TABLE IF EXISTS communications.notificaciones;
DROP TABLE IF EXISTS communications.comunicados;
DROP TABLE IF EXISTS communications.plantillas_correo;
