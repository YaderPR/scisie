-- +goose Up
-- Metadatos de los avatares de usuario. El binario vive en MinIO (bucket
-- `avatars`); PostgreSQL solo guarda la clave del objeto y sus datos de
-- validación (RF-38, RNF-24). Se admite un avatar por usuario.

CREATE TABLE authz.avatares (
    usuario_sub TEXT PRIMARY KEY
        REFERENCES authz.usuarios(sub) ON DELETE CASCADE,
    objeto_clave TEXT NOT NULL UNIQUE CHECK (btrim(objeto_clave) <> ''),
    mime TEXT NOT NULL
        CHECK (mime IN ('image/png', 'image/jpeg', 'image/webp')),
    tamano_bytes INTEGER NOT NULL
        CHECK (tamano_bytes > 0 AND tamano_bytes <= 524288),
    sha256 TEXT NOT NULL CHECK (length(sha256) = 64),
    actualizado_en TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- El usuario de aplicación solo puede leer y escribir datos, no crear objetos.
GRANT SELECT, INSERT, UPDATE, DELETE ON authz.avatares TO authz_app;

-- +goose Down
DROP TABLE IF EXISTS authz.avatares;
