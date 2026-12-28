-- +goose Up
-- Inventario de equipos y su historial de movimientos (RF-06 a RF-11,
-- RF-16 a RF-19). La baja de un equipo es lógica (estado dado_de_baja); la API
-- no expone DELETE y core_app no tiene privilegio DELETE sobre las tablas.
-- El sub de Rauthy es un identificador opaco (no UUID), por eso las columnas
-- de autor son TEXT.

CREATE TABLE core.equipos (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    codigo_patrimonial TEXT NOT NULL CHECK (btrim(codigo_patrimonial) <> ''),
    nombre TEXT NOT NULL CHECK (btrim(nombre) <> ''),
    categoria_id UUID NOT NULL REFERENCES core.categorias(id) ON DELETE RESTRICT,
    marca TEXT NULL,
    modelo TEXT NULL,
    estado TEXT NOT NULL CHECK (estado IN ('operativo', 'en_reparacion', 'en_almacen', 'dado_de_baja')),
    ubicacion_id UUID NOT NULL REFERENCES core.ubicaciones(id) ON DELETE RESTRICT,
    departamento_id UUID NOT NULL REFERENCES core.departamentos(id) ON DELETE RESTRICT,
    responsable_id UUID NULL REFERENCES core.responsables(id) ON DELETE RESTRICT,
    fecha_adquisicion DATE NULL,
    fecha_fin_garantia DATE NULL,
    fecha_proximo_mantenimiento DATE NULL,
    observaciones TEXT NULL,
    ultimo_movimiento_en TIMESTAMPTZ NULL,
    creado_por_sub TEXT NULL,
    actualizado_por_sub TEXT NULL,
    creado_en TIMESTAMPTZ NOT NULL DEFAULT now(),
    actualizado_en TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT equipos_garantia_posterior_adquisicion_chk
        CHECK (fecha_fin_garantia IS NULL OR fecha_adquisicion IS NULL OR fecha_fin_garantia >= fecha_adquisicion)
);

CREATE UNIQUE INDEX equipos_codigo_patrimonial_lower_uidx
    ON core.equipos (lower(codigo_patrimonial));
CREATE INDEX equipos_categoria_id_idx ON core.equipos (categoria_id);
CREATE INDEX equipos_ubicacion_id_idx ON core.equipos (ubicacion_id);
CREATE INDEX equipos_departamento_id_idx ON core.equipos (departamento_id);
CREATE INDEX equipos_responsable_id_idx ON core.equipos (responsable_id);
CREATE INDEX equipos_estado_idx ON core.equipos (estado);
CREATE INDEX equipos_nombre_lower_idx ON core.equipos (lower(nombre));

CREATE TABLE core.movimientos (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    equipo_id UUID NOT NULL REFERENCES core.equipos(id) ON DELETE RESTRICT,
    tipo TEXT NOT NULL CHECK (tipo IN ('estado', 'ubicacion', 'responsable', 'departamento', 'observacion')),
    valor_anterior TEXT NULL,
    valor_nuevo TEXT NULL,
    observaciones TEXT NULL,
    usuario_sub TEXT NOT NULL CHECK (btrim(usuario_sub) <> ''),
    creado_en TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT movimientos_observacion_obligatoria_chk
        CHECK (tipo <> 'observacion' OR (observaciones IS NOT NULL AND btrim(observaciones) <> ''))
);

CREATE INDEX movimientos_equipo_creado_idx
    ON core.movimientos (equipo_id, creado_en DESC, id DESC);
CREATE INDEX movimientos_equipo_tipo_creado_idx
    ON core.movimientos (equipo_id, tipo, creado_en DESC);

-- El usuario de aplicación puede crear y editar equipos (nunca borrarlos) y
-- solo consultar/insertar movimientos: el historial es append-only.
GRANT SELECT, INSERT, UPDATE ON core.equipos TO core_app;
GRANT SELECT, INSERT ON core.movimientos TO core_app;

-- +goose Down
DROP TABLE IF EXISTS core.movimientos;
DROP TABLE IF EXISTS core.equipos;
