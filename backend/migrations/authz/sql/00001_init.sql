-- +goose Up
-- Tablas del esquema authz propiedad de authz-service.
-- Los usuarios son un espejo local de las identidades de Rauthy; las
-- contraseñas y sesiones siguen viviendo exclusivamente en el IdP.

CREATE TABLE authz.usuarios (
    -- Rauthy identifica a los usuarios con cadenas alfanuméricas de 24
    -- caracteres (sensibles a mayúsculas/minúsculas), no con UUID.
    sub TEXT PRIMARY KEY CHECK (sub <> ''),
    email TEXT NOT NULL,
    nombre TEXT NOT NULL,
    estado TEXT NOT NULL DEFAULT 'activo'
        CHECK (estado IN ('activo', 'inactivo')),
    desactivado_en TIMESTAMPTZ NULL,
    creado_por_sub TEXT NULL,
    actualizado_por_sub TEXT NULL,
    creado_en TIMESTAMPTZ NOT NULL DEFAULT now(),
    actualizado_en TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX usuarios_email_lower_uidx
    ON authz.usuarios (lower(email));

CREATE TABLE authz.roles (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    nombre TEXT NOT NULL CHECK (btrim(nombre) <> ''),
    descripcion TEXT NULL,
    es_sistema BOOLEAN NOT NULL DEFAULT false,
    activo BOOLEAN NOT NULL DEFAULT true,
    creado_en TIMESTAMPTZ NOT NULL DEFAULT now(),
    actualizado_en TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX roles_nombre_lower_uidx
    ON authz.roles (lower(nombre));

CREATE TABLE authz.permisos (
    clave TEXT PRIMARY KEY,
    modulo TEXT NOT NULL,
    descripcion TEXT NOT NULL
);

CREATE TABLE authz.rol_permisos (
    rol_id UUID NOT NULL REFERENCES authz.roles(id) ON DELETE CASCADE,
    permiso_clave TEXT NOT NULL REFERENCES authz.permisos(clave) ON DELETE CASCADE,
    PRIMARY KEY (rol_id, permiso_clave)
);

CREATE TABLE authz.usuario_roles (
    usuario_sub TEXT NOT NULL REFERENCES authz.usuarios(sub) ON DELETE CASCADE,
    rol_id UUID NOT NULL REFERENCES authz.roles(id) ON DELETE RESTRICT,
    asignado_por_sub TEXT NULL,
    asignado_en TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (usuario_sub, rol_id)
);

CREATE INDEX usuario_roles_rol_id_idx
    ON authz.usuario_roles (rol_id);

-- Catálogo inicial de permisos granulares por módulo.
INSERT INTO authz.permisos (clave, modulo, descripcion) VALUES
    ('dashboard.ver', 'dashboard', 'Consultar el dashboard'),
    ('equipos.ver', 'equipos', 'Consultar equipos del inventario'),
    ('equipos.crear', 'equipos', 'Registrar equipos'),
    ('equipos.editar', 'equipos', 'Editar equipos'),
    ('equipos.dar_baja', 'equipos', 'Dar de baja equipos'),
    ('equipos.fotos_retirar', 'equipos', 'Retirar fotografías de equipos'),
    ('catalogos.gestionar', 'catalogos', 'Gestionar catálogos'),
    ('reportes.ver', 'reportes', 'Consultar reportes'),
    ('reportes.exportar', 'reportes', 'Exportar reportes'),
    ('respaldos.gestionar', 'respaldos', 'Gestionar respaldos'),
    ('respaldos.restaurar', 'respaldos', 'Restaurar respaldos'),
    ('auditoria.ver', 'auditoria', 'Consultar logs de auditoría'),
    ('usuarios.gestionar', 'usuarios', 'Gestionar usuarios'),
    ('roles.gestionar', 'roles', 'Gestionar roles y permisos'),
    ('notificaciones.configurar', 'comunicaciones', 'Configurar reglas y umbrales de notificación'),
    ('comunicados.publicar', 'comunicaciones', 'Publicar comunicados internos');

-- Roles predefinidos no eliminables ni desactivables.
INSERT INTO authz.roles (nombre, descripcion, es_sistema) VALUES
    ('administrador', 'Acceso total a todos los módulos, incluida la gestión de usuarios, roles, respaldos y auditoría.', true),
    ('operador', 'Gestión de inventario, catálogos, seguimiento y reportes.', true),
    ('consulta', 'Acceso de solo lectura al dashboard, inventario y reportes.', true);

-- El administrador recibe todos los permisos del catálogo.
INSERT INTO authz.rol_permisos (rol_id, permiso_clave)
SELECT r.id, p.clave
FROM authz.roles r
CROSS JOIN authz.permisos p
WHERE lower(r.nombre) = 'administrador';

INSERT INTO authz.rol_permisos (rol_id, permiso_clave)
SELECT r.id, p.clave
FROM authz.roles r
JOIN authz.permisos p ON p.clave = ANY (ARRAY[
    'dashboard.ver',
    'equipos.ver',
    'equipos.crear',
    'equipos.editar',
    'equipos.dar_baja',
    'catalogos.gestionar',
    'reportes.ver',
    'reportes.exportar'
])
WHERE lower(r.nombre) = 'operador';

INSERT INTO authz.rol_permisos (rol_id, permiso_clave)
SELECT r.id, p.clave
FROM authz.roles r
JOIN authz.permisos p ON p.clave = ANY (ARRAY[
    'dashboard.ver',
    'equipos.ver',
    'reportes.ver',
    'reportes.exportar'
])
WHERE lower(r.nombre) = 'consulta';

-- El usuario de aplicación solo puede leer y escribir datos, no crear objetos.
GRANT SELECT, INSERT, UPDATE, DELETE
    ON authz.usuarios, authz.roles, authz.permisos, authz.rol_permisos, authz.usuario_roles
    TO authz_app;

-- +goose Down
DROP TABLE IF EXISTS authz.usuario_roles;
DROP TABLE IF EXISTS authz.rol_permisos;
DROP TABLE IF EXISTS authz.permisos;
DROP TABLE IF EXISTS authz.roles;
DROP TABLE IF EXISTS authz.usuarios;
