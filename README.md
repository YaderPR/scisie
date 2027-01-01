# SCISIE — Monorepo

Sistema de Control de Inventario y Seguimiento de Equipos Informáticos.

Este repositorio contiene el esqueleto inicial del proyecto:

- `backend/`: módulo Go único con tres servicios independientes (Gin):
  - `cmd/authz-service` — puerto por defecto `8101` (`AUTHZ_ADDR`)
  - `cmd/core-api` — puerto por defecto `8102` (`CORE_ADDR`)
  - `cmd/communication-service` — puerto por defecto `8103` (`COMM_ADDR`)
- `frontend/`: SvelteKit 3 + Svelte 5 + TypeScript + Tailwind CSS en modo SPA (`adapter-static`), con npm. Incluye login OIDC Authorization Code + PKCE contra Rauthy, shell común con navegación por permiso y cierre de sesión; las páginas internas consultan `authz-service` y `core-api`.

## Requisitos

- Go 1.27 o superior
- Node.js 26 y npm 12 (versiones usadas en el entorno de desarrollo; pueden variar dentro de rangos compatibles)
- Docker y Docker Compose para la infraestructura local (`docker-compose.yml`)

## Backend

```bash
cd backend
go build ./cmd/...
go test ./...
```

Para ejecutar un servicio en desarrollo:

```bash
go run ./cmd/authz-service
go run ./cmd/core-api
go run ./cmd/communication-service
```

Los servicios leen la configuración del entorno del proceso; no cargan `repos/.env` por sí solos. Para usar los valores del `.env` local:

```bash
# desde repos/
set -a
. ./.env
set +a
cd backend
go run ./cmd/core-api
```

Cada servicio expone `GET /health`. Ejemplo:

```bash
curl http://localhost:8101/health
# {"service":"authz-service","status":"ok"}
```

`authz-service` valida los access tokens JWT de Rauthy contra su JWKS, mantiene un espejo local de usuarios (`authz.usuarios`) y gestiona usuarios, roles, permisos y avatares. Todas las rutas salvo `/health` exigen un JWT válido (`Authorization: Bearer <token>`) y un usuario espejo activo; los endpoints de administración exigen además el permiso correspondiente:

| Método y ruta | Permiso | Descripción |
|---------------|---------|-------------|
| `GET /health` | público | Estado del servicio |
| `GET /auth/me` | usuario activo | Identidad, estado, avatar (metadatos), roles y permisos efectivos del usuario autenticado |
| `GET /auth/me/avatar` | usuario activo | Descarga el binario del avatar propio con `Content-Type` validado y `nosniff` |
| `PUT /auth/me/avatar` | usuario activo | Sube o reemplaza el avatar propio (`multipart/form-data`, campo `avatar`; PNG/JPEG/WebP ≤ 512 KB) |
| `GET /usuarios` | `usuarios.gestionar` | Lista el espejo local de usuarios |
| `POST /usuarios` | `usuarios.gestionar` | Crea la identidad en Rauthy y el espejo local (envía correo de primer acceso) |
| `PUT /usuarios/:sub` | `usuarios.gestionar` | Edita datos, roles y estado (activo/inactivo) de un usuario |
| `GET /usuarios/:sub/avatar` | `usuarios.gestionar` | Descarga el avatar de cualquier usuario |
| `PUT /usuarios/:sub/avatar` | `usuarios.gestionar` | Sube o reemplaza el avatar de cualquier usuario |
| `GET /roles` | `usuarios.gestionar` o `roles.gestionar` | Lista roles con sus permisos |
| `POST /roles` | `roles.gestionar` | Crea un rol personalizado |
| `PUT /roles/:id` | `roles.gestionar` | Edita un rol (nombre, descripción, permisos, activo) |
| `GET /permisos` | `roles.gestionar` | Lista el catálogo de permisos |

```bash
curl -i http://localhost:8101/auth/me
# 401 {"error":"header Authorization requerido"}

# Con un token válido obtenido desde la SPA:
curl -H "Authorization: Bearer <access_token>" http://localhost:8101/auth/me
# 200 {"sub":"...","email":"admin@scisie.local","nombre":"admin","estado":"activo","roles":[...],"permisos":[...]}
```

Sin token, con un token manipulado, expirado o con `iss`, `aud`, `typ` o `sub` inválidos, la respuesta es `401` (fail-closed). La validación comprueba firma (`RS256`, `RS384`, `RS512` o `EdDSA`), `iss`, `aud`, `exp`, `nbf`/`iat` con 30 s de tolerancia, `typ=Bearer` y `sub`; las claves se cachean 5 minutos y se recargan si aparece un `kid` desconocido.

Además de la firma, cada petición comprueba que el usuario espejo esté activo (un usuario desactivado recibe `403` aunque su JWT siga vigente) y que posea el permiso del endpoint (`403` si no lo tiene). Si la base de datos o la Admin API de Rauthy no pueden consultarse, la petición se rechaza con `503` (RNF-20). La desactivación, degradación o desasignación del rol administrador del último administrador activo se rechaza con `409` y un mensaje de negocio (RF-40).

`core-api` aplica las migraciones del esquema `core` con `goose` al arrancar usando `CORE_DB_OWNER_USER` y atiende las consultas con `CORE_DB_USER` (permisos mínimos). Para autorizar cada petición valida localmente el JWT contra el JWKS de Rauthy (`401` si falta, está mal formado, expirado o tiene firma/claims inválidos) y consulta `GET /auth/me` en `authz-service` con el mismo token del usuario para conocer su estado y permisos efectivos, sin caché, de modo que las desactivaciones y los cambios de rol se aplican de inmediato. Si `authz-service` no responde, la petición se rechaza con `503` sin devolver datos (RNF-20). Rutas actuales:

| Método y ruta | Permiso | Descripción |
|---------------|---------|-------------|
| `GET /health` | público | Estado del servicio |
| `GET /catalogos/categorias` | `catalogos.gestionar` o `equipos.ver` | Lista categorías (activas e inactivas) |
| `POST /catalogos/categorias` | `catalogos.gestionar` | Crea una categoría |
| `PUT /catalogos/categorias/:id` | `catalogos.gestionar` | Edita una categoría o la desactiva/reactiva (`activo`) |
| `GET /catalogos/ubicaciones` | `catalogos.gestionar` o `equipos.ver` | Lista ubicaciones |
| `POST /catalogos/ubicaciones` | `catalogos.gestionar` | Crea una ubicación (`nombre` + `edificio`; `piso` y `descripcion` opcionales) |
| `PUT /catalogos/ubicaciones/:id` | `catalogos.gestionar` | Edita una ubicación o la desactiva/reactiva |
| `GET /catalogos/departamentos` | `catalogos.gestionar` o `equipos.ver` | Lista departamentos |
| `POST /catalogos/departamentos` | `catalogos.gestionar` | Crea un departamento |
| `PUT /catalogos/departamentos/:id` | `catalogos.gestionar` | Edita un departamento o lo desactiva/reactiva |
| `GET /catalogos/responsables` | `catalogos.gestionar` o `equipos.ver` | Lista responsables con el nombre de su departamento |
| `POST /catalogos/responsables` | `catalogos.gestionar` | Crea un responsable (`nombre_completo`, `cargo`, `departamento_id`) |
| `PUT /catalogos/responsables/:id` | `catalogos.gestionar` | Edita un responsable o lo desactiva/reactiva |
| `GET /equipos` | `equipos.ver` | Lista paginada con búsqueda (`q`), filtros (`categoria_id`, `estado`, `ubicacion_id`, `departamento_id`, `responsable_id`), `orden`/`direccion`, `pagina` y `por_pagina` |
| `POST /equipos` | `equipos.crear` | Registra un equipo (código patrimonial único) |
| `GET /equipos/:id` | `equipos.ver` | Detalle con nombres de catálogo y flags de actividad |
| `PUT /equipos/:id` | `equipos.editar` | Edita el equipo; los cambios de estado, ubicación, departamento o responsable generan movimientos automáticos |
| `POST /equipos/:id/baja` | `equipos.dar_baja` | Baja lógica con `{"confirmar": true}`; el equipo pasa a `dado_de_baja` y conserva su historial |
| `POST /equipos/:id/observaciones` | `equipos.editar` | Agrega una nota al historial (`{"observaciones": "..."}`) sin modificar los datos del equipo |
| `GET /equipos/:id/movimientos` | `equipos.ver` | Historial paginado, del más reciente al más antiguo, filtrable por `tipo`, `desde` y `hasta` |
| `GET /dashboard/resumen` | `dashboard.ver` | Resumen del dashboard (RF-26 a RF-30): indicadores, distribuciones por estado/categoría/ubicación, últimos 10 movimientos y 5 altas recientes; inventario vacío devuelve ceros y listas vacías |

No existe ruta `DELETE`: las bajas son lógicas (`PUT` con `activo: false` en catálogos y la acción dedicada `POST /equipos/:id/baja` en equipos), los registros desactivados se conservan y pueden reactivarse. Los duplicados sin distinguir mayúsculas responden `409`; los errores de validación, `400`; los identificadores inexistentes o mal formados, `404`. Un responsable solo puede crearse o reasignarse a un departamento activo; si su departamento actual fue desactivado después, puede seguir editándose o desactivándose sin cambiarlo.

En equipos rige la misma regla con los catálogos: se exige que existan y estén activos al crear el equipo o al reasignar un valor distinto, pero un equipo puede conservar una categoría, ubicación, departamento o responsable que se desactivara después. El historial (`core.movimientos`) es de solo inserción para `core_app` y guarda los valores como texto legible; un equipo `dado_de_baja` no admite edición ni observaciones (`409`) y su historial sigue consultable.

### Variables de entorno

La infraestructura local (`docker-compose.yml`) usa las variables del `.env`. Los servicios backend comparten `LOG_LEVEL` (`debug`, `info`, `warn`, `error`; por defecto `info`) y leen las siguientes variables; si no están definidas se usan los valores por defecto pensados para desarrollo local.

**`authz-service`**

| Variable | Uso | Valor por defecto |
|----------|-----|-------------------|
| `AUTHZ_ADDR` | Dirección de escucha | `:8101` |
| `RAUTHY_ISSUER` | Issuer OIDC de Rauthy | `http://localhost:8100/auth/v1/` |
| `RAUTHY_JWKS_URL` | Endpoint JWKS de Rauthy | `http://localhost:8100/auth/v1/oidc/certs` |
| `RAUTHY_CLIENT_ID` | Client ID público del frontend | `scisie-frontend` |
| `RAUTHY_ADMIN_URL` | URL base de la Admin API de Rauthy | coincide con `RAUTHY_ISSUER` |
| `RAUTHY_API_KEY` | API key de la Admin API (`<nombre>$<secreto>`); obligatoria para gestionar usuarios | sin valor por defecto |
| `AUTHZ_DB_HOST` | Host de PostgreSQL | `localhost` |
| `AUTHZ_DB_PORT` | Puerto de PostgreSQL | `5432` |
| `AUTHZ_DB_USER` | Usuario de aplicación (consultas diarias) | `authz_app` |
| `AUTHZ_DB_APP_PASSWORD` | Contraseña de `authz_app` (definida en `.env`) | sin valor por defecto |
| `AUTHZ_DB_OWNER_USER` | Usuario propietario (solo aplica migraciones goose) | `authz_owner` |
| `AUTHZ_DB_OWNER_PASSWORD` | Contraseña de `authz_owner` (definida en `.env`) | sin valor por defecto |
| `AUTHZ_DB_NAME` | Base de datos | `scisie` |
| `AUTHZ_DB_SSLMODE` | Modo SSL de PostgreSQL | `disable` |
| `AUTHZ_INITIAL_ADMIN_EMAIL` | Correo que recibe el rol `administrador` al sincronizarse por primera vez | usa `RAUTHY_ADMIN_EMAIL`; si no, `admin@scisie.local` |
| `AUTHZ_S3_ENDPOINT` | Endpoint de MinIO/S3 | `http://localhost:9000` |
| `AUTHZ_S3_REGION` | Región S3 | `us-east-1` |
| `AUTHZ_S3_ACCESS_KEY` | Access key de MinIO para `authz-service` (en `.env`), limitada al bucket `avatars` | sin valor por defecto |
| `AUTHZ_S3_SECRET_KEY` | Secret key de MinIO para `authz-service` (en `.env`) | sin valor por defecto |
| `AUTHZ_S3_BUCKET` | Bucket privado de avatares | `avatars` |
| `AUTHZ_S3_USE_PATH_STYLE` | Usar path-style (MinIO) | `true` |

> `authz-service` aplica las migraciones del esquema `authz` con `goose` al arrancar usando `AUTHZ_DB_OWNER_USER`; el resto de consultas usa `AUTHZ_DB_USER` (permisos mínimos). Si falta `RAUTHY_API_KEY`, las credenciales de base de datos o las de MinIO, el servicio no arranca (falla al inicio, no en caliente). Los avatares se validan por contenido real (firma y decodificación PNG/JPEG/WebP; se rechazan SVG y contenido activo), se guardan en MinIO y solo sus metadatos viven en `authz.avatares`; el navegador nunca recibe credenciales ni URLs directas a MinIO (RNF-23, RNF-24).

**`core-api`**

| Variable | Uso | Valor por defecto |
|----------|-----|-------------------|
| `CORE_ADDR` | Dirección de escucha | `:8102` |
| `CORE_DB_HOST` | Host de PostgreSQL | `localhost` |
| `CORE_DB_PORT` | Puerto de PostgreSQL | `5432` |
| `CORE_DB_USER` | Usuario de aplicación de PostgreSQL | `core_app` |
| `CORE_DB_APP_PASSWORD` | Contraseña de `core_app` (definida en `.env`) | sin valor por defecto |
| `CORE_DB_OWNER_USER` | Usuario propietario (solo aplica migraciones goose) | `core_owner` |
| `CORE_DB_OWNER_PASSWORD` | Contraseña de `core_owner` (definida en `.env`) | sin valor por defecto |
| `CORE_DB_NAME` | Base de datos | `scisie` |
| `CORE_DB_SSLMODE` | Modo SSL de PostgreSQL | `disable` |
| `RAUTHY_ISSUER` | Issuer OIDC de Rauthy | `http://localhost:8100/auth/v1/` |
| `RAUTHY_JWKS_URL` | Endpoint JWKS de Rauthy | `http://localhost:8100/auth/v1/oidc/certs` |
| `RAUTHY_CLIENT_ID` | Client ID público del frontend | `scisie-frontend` |
| `AUTHZ_URL` | URL base interna de `authz-service` | `http://localhost:8101` |
| `CORE_S3_ENDPOINT` | Endpoint de MinIO/S3 | `http://localhost:9000` |
| `CORE_S3_REGION` | Región S3 | `us-east-1` |
| `CORE_S3_ACCESS_KEY` | Access key de MinIO para `core-api` (en `.env`) | sin valor por defecto |
| `CORE_S3_SECRET_KEY` | Secret key de MinIO para `core-api` (en `.env`) | sin valor por defecto |
| `CORE_S3_BUCKET` | Bucket de medios | `core-media` |
| `CORE_S3_USE_PATH_STYLE` | Usar path-style (MinIO) | `true` |
| `NATS_URL` | URL de NATS | `nats://localhost:4222` |
| `NATS_USER` | Usuario de NATS (en `.env`) | sin valor por defecto |
| `NATS_PASSWORD` | Contraseña de NATS (en `.env`) | sin valor por defecto |

**`communication-service`**

| Variable | Uso | Valor por defecto |
|----------|-----|-------------------|
| `COMM_ADDR` | Dirección de escucha | `:8103` |
| `COMM_DB_HOST` | Host de PostgreSQL | `localhost` |
| `COMM_DB_PORT` | Puerto de PostgreSQL | `5432` |
| `COMM_DB_USER` | Usuario de aplicación de PostgreSQL | `comm_app` |
| `COMM_DB_APP_PASSWORD` | Contraseña de `comm_app` (definida en `.env`) | sin valor por defecto |
| `COMM_DB_NAME` | Base de datos | `scisie` |
| `COMM_DB_SSLMODE` | Modo SSL de PostgreSQL | `disable` |
| `NATS_URL`, `NATS_USER`, `NATS_PASSWORD` | Conexión a NATS (compartidas con `core-api`) | ver tabla de `core-api` |
| `COMM_SMTP_HOST` | Host SMTP | `localhost` |
| `COMM_SMTP_PORT` | Puerto SMTP | `1025` |
| `COMM_SMTP_USER` | Usuario SMTP (vacío en Mailpit) | vacío |
| `COMM_SMTP_PASSWORD` | Contraseña SMTP (vacía en Mailpit) | vacío |
| `COMM_SMTP_FROM` | Remitente de correo | `SCISIE <no-reply@scisie.local>` |
| `COMM_SMTP_TLS_MODE` | Modo TLS SMTP; en producción usar `starttls` o `tls` | `danger-insecure` |

Las dependencias (PostgreSQL, MinIO, NATS y SMTP) están disponibles en Docker Compose. `authz-service` usa PostgreSQL y MinIO; `core-api` usa PostgreSQL (migraciones del esquema `core`, catálogos y equipos), valida JWT contra el JWKS de Rauthy y consulta a `authz-service`; `communication-service` usa PostgreSQL (esquema `communications`), consulta a `authz-service` (directorio) y a `core-api` (equipos para enlaces de hilos), publica/consuma eventos en NATS JetStream y envía correos por SMTP (Mailpit en local).

## Frontend

```bash
cd frontend
npm install
npm run dev       # desarrollo
npm run check     # verificación de tipos y Svelte
npm run build     # salida estática SPA en build/
npm run preview   # previsualizar build
```

El frontend se sirve como archivos estáticos (`build/index.html` como respaldo para rutas SPA).

### Estructura de la interfaz

Todas las páginas internas comparten un mismo *shell* definido en el grupo de rutas
`src/routes/(app)`: barra lateral de navegación, barra superior con el título de la
sección y la zona de usuario, y área de contenido. La sesión se carga una sola vez en
ese layout (y se refresca al navegar); el login y el callback OIDC quedan fuera.

La apariencia sale de un sistema de componentes documentado en
`../docs/03-diseno/sistema-componentes.md`: tokens de diseño en
`src/lib/design/tokens.css`, primitivas en `src/lib/components/ui/`, estructura en
`layout/` y patrones de negocio en `domain/`. Todas las páginas internas (panel,
equipos, catálogos, administración y perfil) están migradas a esas primitivas; no
usan clases de paleta ni importan iconos directamente. En desarrollo, `/ui` muestra
el catálogo visual de las primitivas (en producción redirige a `/`).

Dependencias de interfaz: `bits-ui` (diálogo y menú desplegable) y `@lucide/svelte`
(iconos, siempre a través de `Icon.svelte`).

Variables públicas del frontend (Vite las incrusta en el bundle; no poner secretos en ellas):

| Variable | Uso | Valor por defecto |
|----------|-----|-------------------|
| `VITE_OIDC_ISSUER` | Issuer OIDC de Rauthy | `http://localhost:8100/auth/v1/` |
| `VITE_OIDC_CLIENT_ID` | Client ID público del frontend | `scisie-frontend` |
| `VITE_AUTHZ_API_BASE` | Base de la API de `authz-service` en el navegador | `/api/authz` |
| `VITE_CORE_API_BASE` | Base de la API de `core-api` en el navegador | `/api/core` |

En desarrollo (`npm run dev`), Vite reenvía `/api/authz/*` a `http://localhost:8101/*`, `/api/core/*` a `http://localhost:8102/*` y `/auth/v1/*` a `http://localhost:8100/*`; las mismas rutas se conservan en `npm run preview`. En producción, el reverse proxy debe publicar frontend, `/api/authz/*`, `/api/core/*` y `/auth/v1/*` bajo el mismo origen. Ver `frontend/.env.example`.

### Autenticación OIDC (Rauthy)

La SPA usa **Authorization Code + PKCE (`S256`)** con `oidc-client-ts` y un cliente público (sin `client_secret`). El access token y el ID token viven solo en memoria; `sessionStorage` guarda el estado transitorio de PKCE, una marca booleana `scisie.auth.session` y la ruta interna pendiente `scisie.auth.returnTo` (sin tokens). Al recargar se intenta restaurar la sesión con `prompt=none` por redirección de nivel superior (Rauthy bloquea iframes), y al cerrar sesión se limpia el estado local y se llama al *end-session* de Rauthy. La ruta pretendida se valida contra URLs externas y rutas de autenticación, y el callback devuelve al usuario a ella tras iniciar sesión o restaurar la sesión.

Para habilitar el login en un entorno local nuevo:

1. Levantar la infraestructura (`docker compose up -d` en `repos/`) y acceder a la UI de administración de Rauthy (`http://localhost:8100/auth/v1/admin`) con `RAUTHY_ADMIN_EMAIL` y `RAUTHY_ADMIN_PASSWORD` del `.env` local.
2. Crear en **Clients → Add New** un cliente con:
   - **Client ID:** `scisie-frontend`; **Client Name:** `SCISIE`
   - **Confidential:** desmarcado
   - **Redirect URIs:** `http://localhost:5173/auth/callback`
   - **Post Logout Redirect URIs:** `http://localhost:5173/login`
   - **PKCE:** `S256` activado (`plain` desactivado)
   - **Authentication Flows:** `authorization_code`
   - **Allowed / Default Scopes:** `openid`, `profile`, `email`
   - **Token Algorithms:** `EdDSA` por defecto (el backend también acepta `RS256`, `RS384` y `RS512`)
3. En `repos/infra/rauthy/config.toml`, `[mfa] admin_force_mfa = false` permite al admin local iniciar sesión con contraseña sin registrar una passkey. Es una configuración **solo para desarrollo/pruebas locales**; en producción debe mantenerse MFA/passkey obligatorio.

Flujo resumido:

- **Dashboard (RF-26 a RF-30, CU-14, HU-24/HU-25):** `GET /dashboard/resumen` agrega en una transacción `REPEATABLE READ` de solo lectura los indicadores, las distribuciones por estado, categoría y ubicación y la actividad reciente (últimos 10 movimientos y 5 altas). La SPA muestra en `/` 5 tarjetas de indicadores, una dona SVG propia, barras horizontas CSS, actividad y altas enlazadas a la ficha del equipo, con estados de carga, error, permiso y vacío, y sin librerías de gráficos externas.
- **Equipos e historial (RF-06 a RF-11 y RF-16 a RF-19, CU-06 a CU-10 y CU-12):** migración `00002_equipos_movimientos.sql` con `core.equipos` y `core.movimientos` (append-only); alta, edición con movimientos automáticos en la misma transacción, observaciones manuales, baja lógica dedicada con confirmación, listado con búsqueda/filtros/orden/paginación e historial filtrable. La SPA añade `/equipos` y `/equipos/[id]` con las acciones visibles según `equipos.crear`, `equipos.editar` y `equipos.dar_baja`.
- El login OIDC de la SPA está operativo de extremo a extremo: Authorization Code + PKCE, callback, shell protegido con `/auth/me`, restauración al recargar con `prompt=none` y logout con *end-session*. La SPA incluye `/perfil`, `/catalogos`, `/equipos`, `/equipos/[id]` y las pantallas de administración `/admin/usuarios` y `/admin/roles` (enlaces visibles solo con permiso).
- **Login propio (rebanada actual):** `/login` pide correo y contraseña en la SPA y llama a la API JSON de Rauthy por el proxy same-origin `/auth/v1`, con el token CSRF en memoria y el Proof-of-Work resuelto en un Web Worker; MFA, passkeys, consentimiento, ToS y recuperación derivan a la página hospedada de Rauthy.
- Pendiente para siguientes rebanadas: refresh token con rotación, iconos de categoría (RF-49), fotos de equipo (RF-50), auditoría (RF-35 a RF-37), reportes (RF-20 a RF-25).
- `core-api` usa PostgreSQL y NATS (outbox y planificador de alertas); `communication-service` usa PostgreSQL, `authz-service`, `core-api` (equipos), NATS JetStream y SMTP (Mailpit en local).
- **Shell y sistema de componentes (pulido, rebanada actual):** interfaz unificada bajo un único marco (sidebar, top bar, zona de usuario) con tokens de diseño, primitivas propias (`Tabs`, `FileInput`, `Checkbox` enriquecido incluidas), iconos centralizados y sesión cargada una sola vez; panel, equipos, `/catalogos`, `/admin/usuarios`, `/admin/roles` y `/perfil` migrados a las primitivas; recarga profunda y enlace directo conservan la ruta tras el flujo OIDC; catálogo visual `/ui` solo en desarrollo.
- El frontend compila como SPA; faltan los módulos de seguimiento/alertas, fotos y reportes, y el buscador global en el top bar.

La documentación pedagógica completa está en `../docs/07-exposicion/componentes/autenticacion-oidc.md` y `../docs/07-exposicion/componentes/authz-service.md`.

### API key de la Admin API de Rauthy (para `authz-service`)

Para que `authz-service` pueda crear, actualizar y desactivar identidades en Rauthy necesita una API key de la Admin API. Se crea una sola vez con la cuenta de administrador:

1. Entra en la UI de Rauthy (`http://localhost:8100/auth/v1/admin`) con `RAUTHY_ADMIN_EMAIL` y `RAUTHY_ADMIN_PASSWORD`.
2. Ve a **API Keys → Add New** (o `POST /auth/v1/api_keys` desde la sesión de administrador).
3. Nombre sugerido: `scisie-authz`. En **Access** concede únicamente el grupo `Users` con los derechos `read`, `create`, `update` y `delete` (permisos mínimos, RNF-19).
4. Rauthy muestra el secreto **una única vez** con formato `<nombre>$<secreto>`; guárdalo en `RAUTHY_API_KEY` del `.env` local. No se vuelve a mostrar después; si se pierde, créala de nuevo.

Notas:
- La API key solo la usa `authz-service` en el servidor; nunca se envía al frontend ni se registra en logs.
- Con una API key no se pueden gestionar otras API keys (eso exige la sesión de administrador en la UI).
- El primer administrador de SCISIE se asigna por correo: el usuario cuyo correo coincida con `AUTHZ_INITIAL_ADMIN_EMAIL` (o `RAUTHY_ADMIN_EMAIL`) recibe el rol `administrador` la primera vez que `authz-service` sincroniza su espejo local.

## Documentación

La documentación del proyecto está en `../docs/`:

- `docs/01-planificacion/` — alcance y requisitos
- `docs/02-analisis/` — modelo de dominio, casos de uso e historias
- `docs/03-diseno/` — arquitectura, stack, modelo de datos y decisiones de implementación

## Estado actual

- Los tres servicios compilan, se ejecutan por separado y responden a `/health`.
- La infraestructura local (PostgreSQL, MinIO, NATS, Mailpit y Rauthy) está definida en `docker-compose.yml`.
- `authz-service` valida los JWT de Rauthy contra el JWKS real (firma, `iss`, `aud`, `exp`, `nbf`, `iat`, `typ` y `sub`) y es fail-closed ante cualquier fallo.
- **Gestión de usuarios, roles y permisos:** espejo local `authz.usuarios` sincronizado con la Admin API de Rauthy; endpoints de usuarios, roles y permisos con autorización por permiso; desactivación lógica (bloquea aunque el JWT siga vigente); protección del último administrador (RF-40).
- **Avatar y «Mi perfil» (RF-38/CU-05/HU-07):** cada usuario consulta y actualiza su avatar desde `/perfil` (PNG/JPEG/WebP ≤ 512 KB, validado por contenido real); el administrador puede ver y reemplazar el avatar de cualquier usuario desde `/admin/usuarios`. Los binarios viven en MinIO (bucket privado `avatars`) y los metadatos en `authz.avatares`; se sirven solo por endpoint autenticado, el reemplazo compensa fallos y el navegador nunca accede directo a MinIO (RNF-23, RNF-24).
- **Base de `core-api` y catálogos (RF-12 a RF-15, CU-11):** migración inicial `core` con `categorias`, `ubicaciones`, `departamentos` y `responsables`; CRUD con baja lógica y validaciones de dominio; autorización en dos pasos (JWT local con JWKS + `GET /auth/me` en `authz-service`, sin caché y fail-closed). La SPA añade `/catalogos` con cuatro pestañas para crear, editar, desactivar y reactivar registros, visible solo con el permiso `catalogos.gestionar`.
- **Dashboard (RF-26 a RF-30, CU-14, HU-24/HU-25):** `GET /dashboard/resumen` agrega en una transacción `REPEATABLE READ` de solo lectura los indicadores, las distribuciones por estado, categoría y ubicación y la actividad reciente (últimos 10 movimientos y 5 altas). La SPA muestra en `/` 5 tarjetas de indicadores, una dona SVG propia, barras horizontas CSS, actividad y altas enlazadas a la ficha del equipo, con estados de carga, error, permiso y vacío, y sin librerías de gráficos externas.
- **Equipos e historial (RF-06 a RF-11 y RF-16 a RF-19, CU-06 a CU-10 y CU-12):** migración `00002_equipos_movimientos.sql` con `core.equipos` y `core.movimientos` (append-only); alta, edición con movimientos automáticos en la misma transacción, observaciones manuales, baja lógica dedicada con confirmación, listado con búsqueda/filtros/orden/paginación e historial filtrable. La SPA añade `/equipos` y `/equipos/[id]` con las acciones visibles según `equipos.crear`, `equipos.editar` y `equipos.dar_baja`.
- El login OIDC de la SPA está operativo de extremo a extremo: Authorization Code + PKCE, callback, shell protegido con `/auth/me`, restauración al recargar con `prompt=none` y logout con *end-session*. La SPA incluye `/perfil`, `/catalogos`, `/equipos`, `/equipos/[id]` y las pantallas de administración `/admin/usuarios` y `/admin/roles` (enlaces visibles solo con permiso).
- **Login propio (rebanada actual):** `/login` pide correo y contraseña en la SPA y llama a la API JSON de Rauthy por el proxy same-origin `/auth/v1`, con el token CSRF en memoria y el Proof-of-Work resuelto en un Web Worker; MFA, passkeys, consentimiento, ToS y recuperación derivan a la página hospedada de Rauthy.
- Pendiente para siguientes rebanadas: refresh token con rotación, iconos de categoría (RF-49), fotos de equipo (RF-50), auditoría (RF-35 a RF-37), reportes (RF-20 a RF-25).
- `core-api` usa PostgreSQL y NATS (outbox y planificador de alertas); `communication-service` usa PostgreSQL, `authz-service`, `core-api` (equipos), NATS JetStream y SMTP (Mailpit en local).
- **Shell y sistema de componentes (pulido, rebanada actual):** interfaz unificada bajo un único marco (sidebar, top bar, zona de usuario) con tokens de diseño, primitivas propias (`Tabs`, `FileInput`, `Checkbox` enriquecido incluidas), iconos centralizados y sesión cargada una sola vez; panel, equipos, `/catalogos`, `/admin/usuarios`, `/admin/roles` y `/perfil` migrados a las primitivas; recarga profunda y enlace directo conservan la ruta tras el flujo OIDC; catálogo visual `/ui` solo en desarrollo.
- El frontend compila como SPA; faltan los módulos de seguimiento/alertas, fotos y reportes, y el buscador global en el top bar.
