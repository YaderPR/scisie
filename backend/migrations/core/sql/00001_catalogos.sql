-- +goose Up
-- Catálogos base del inventario (RF-12 a RF-15): categorías, ubicaciones,
-- departamentos y responsables. La baja es siempre lógica (columna activo);
-- nunca se eliminan físicamente registros referenciados por equipos.

CREATE TABLE core.categorias (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    nombre TEXT NOT NULL CHECK (btrim(nombre) <> ''),
    descripcion TEXT NULL,
    activo BOOLEAN NOT NULL DEFAULT true,
    creado_en TIMESTAMPTZ NOT NULL DEFAULT now(),
    actualizado_en TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX categorias_nombre_lower_uidx
    ON core.categorias (lower(nombre));

CREATE TABLE core.ubicaciones (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    nombre TEXT NOT NULL CHECK (btrim(nombre) <> ''),
    edificio TEXT NOT NULL CHECK (btrim(edificio) <> ''),
    piso TEXT NULL,
    descripcion TEXT NULL,
    activo BOOLEAN NOT NULL DEFAULT true,
    creado_en TIMESTAMPTZ NOT NULL DEFAULT now(),
    actualizado_en TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Una ubicación se identifica por edificio + nombre (sin distinguir mayúsculas).
CREATE UNIQUE INDEX ubicaciones_edificio_nombre_lower_uidx
    ON core.ubicaciones (lower(edificio), lower(nombre));

CREATE TABLE core.departamentos (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    nombre TEXT NOT NULL CHECK (btrim(nombre) <> ''),
    descripcion TEXT NULL,
    activo BOOLEAN NOT NULL DEFAULT true,
    creado_en TIMESTAMPTZ NOT NULL DEFAULT now(),
    actualizado_en TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX departamentos_nombre_lower_uidx
    ON core.departamentos (lower(nombre));

CREATE TABLE core.responsables (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    nombre_completo TEXT NOT NULL CHECK (btrim(nombre_completo) <> ''),
    cargo TEXT NOT NULL CHECK (btrim(cargo) <> ''),
    departamento_id UUID NOT NULL REFERENCES core.departamentos(id) ON DELETE RESTRICT,
    activo BOOLEAN NOT NULL DEFAULT true,
    creado_en TIMESTAMPTZ NOT NULL DEFAULT now(),
    actualizado_en TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX responsables_departamento_id_idx
    ON core.responsables (departamento_id);

CREATE UNIQUE INDEX responsables_nombre_departamento_lower_uidx
    ON core.responsables (lower(nombre_completo), departamento_id);

-- El usuario de aplicación solo puede leer y escribir datos, no crear objetos.
GRANT SELECT, INSERT, UPDATE, DELETE
    ON core.categorias, core.ubicaciones, core.departamentos, core.responsables
    TO core_app;

-- +goose Down
DROP TABLE IF EXISTS core.responsables;
DROP TABLE IF EXISTS core.departamentos;
DROP TABLE IF EXISTS core.ubicaciones;
DROP TABLE IF EXISTS core.categorias;
