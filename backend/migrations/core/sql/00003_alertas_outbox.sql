-- +goose Up
-- Reglas de alerta, alertas generadas y outbox de eventos de dominio (RF-43,
-- RNF-21, RNF-22). La configuración de umbrales vive en core porque las
-- condiciones se evalúan sobre core.equipos; communication-service solo recibe
-- eventos por NATS y nunca lee este esquema.

CREATE TABLE core.reglas_alerta (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    clave TEXT NOT NULL UNIQUE
        CHECK (clave IN ('garantia_por_vencer', 'sin_movimiento', 'mantenimiento_programado')),
    activa BOOLEAN NOT NULL DEFAULT true,
    dias_umbral INTEGER NOT NULL CHECK (dias_umbral > 0),
    actualizado_por_sub TEXT NULL,
    actualizado_en TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Valores iniciales ajustables por el administrador (RF-43, CU-19).
INSERT INTO core.reglas_alerta (clave, activa, dias_umbral) VALUES
    ('garantia_por_vencer', true, 30),
    ('sin_movimiento', true, 180),
    ('mantenimiento_programado', true, 7);

-- Registro de alertas emitidas: evita repetir la misma alerta para el mismo
-- equipo, regla y día. El event_id enlaza con el evento publicado en NATS y
-- permite la deduplicación idempotente en communication-service.
CREATE TABLE core.alertas_generadas (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    regla_clave TEXT NOT NULL REFERENCES core.reglas_alerta(clave) ON DELETE RESTRICT,
    equipo_id UUID NOT NULL REFERENCES core.equipos(id) ON DELETE RESTRICT,
    fecha_evaluacion DATE NOT NULL,
    event_id UUID NOT NULL UNIQUE,
    creado_en TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT alertas_generadas_regla_equipo_fecha_uidx
        UNIQUE (regla_clave, equipo_id, fecha_evaluacion)
);

CREATE INDEX alertas_generadas_equipo_fecha_idx
    ON core.alertas_generadas (equipo_id, fecha_evaluacion DESC);

-- Outbox transaccional: el evento se inserta en la misma transacción que la
-- alerta y el relay lo publica después en NATS JetStream. Un fallo del broker
-- deja el evento pendiente con reintento.
CREATE TABLE core.outbox_eventos (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    event_id UUID NOT NULL UNIQUE DEFAULT gen_random_uuid(),
    tipo TEXT NOT NULL CHECK (btrim(tipo) <> ''),
    payload JSONB NOT NULL,
    ocurrido_en TIMESTAMPTZ NOT NULL DEFAULT now(),
    publicado_en TIMESTAMPTZ NULL,
    intentos INTEGER NOT NULL DEFAULT 0 CHECK (intentos >= 0),
    siguiente_intento_en TIMESTAMPTZ NULL,
    ultimo_error TEXT NULL
);

CREATE INDEX outbox_eventos_pendientes_idx
    ON core.outbox_eventos (siguiente_intento_en, id)
    WHERE publicado_en IS NULL;

-- El usuario de aplicación configura reglas (solo UPDATE/SELECT; las claves
-- base las crea la migración), registra alertas y gestiona el outbox, pero no
-- puede borrar alertas ni eventos ya generados.
GRANT SELECT, UPDATE ON core.reglas_alerta TO core_app;
GRANT SELECT, INSERT ON core.alertas_generadas TO core_app;
GRANT SELECT, INSERT, UPDATE ON core.outbox_eventos TO core_app;

-- +goose Down
DROP TABLE IF EXISTS core.outbox_eventos;
DROP TABLE IF EXISTS core.alertas_generadas;
DROP TABLE IF EXISTS core.reglas_alerta;
