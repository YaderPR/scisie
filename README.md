# SCISIE — Monorepo

Sistema de Control de Inventario y Seguimiento de Equipos Informáticos.

Este repositorio contiene el esqueleto inicial del proyecto:

- `backend/`: módulo Go único con tres servicios independientes (Gin):
  - `cmd/authz-service` — puerto por defecto `8101` (`AUTHZ_ADDR`)
  - `cmd/core-api` — puerto por defecto `8102` (`CORE_ADDR`)
  - `cmd/communication-service` — puerto por defecto `8103` (`COMM_ADDR`)
- `frontend/`: SvelteKit 3 + Svelte 5 + TypeScript + Tailwind CSS en modo SPA (`adapter-static`), con npm. Incluye login OIDC Authorization Code + PKCE contra Rauthy, ruta protegida `/` que consulta `authz-service` y cierre de sesión.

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

`authz-service` valida los access tokens JWT de Rauthy contra su JWKS y protege `GET /auth/me` con `Authorization: Bearer <token>`:

```bash
curl -i http://localhost:8101/auth/me
# 401 {"error":"header Authorization requerido"}

# Con un token válido obtenido desde la SPA:
curl -H "Authorization: Bearer <access_token>" http://localhost:8101/auth/me
# 200 {"sub":"...","email":"admin@scisie.local","message":"usuario autenticado"}
```

Sin token, con un token manipulado, expirado o con `iss`, `aud`, `typ` o `sub` inválidos, la respuesta es `401` (fail-closed). La validación comprueba firma (`RS256`, `RS384`, `RS512` o `EdDSA`), `iss`, `aud`, `exp`, `nbf`/`iat` con 30 s de tolerancia, `typ=Bearer` y `sub`; las claves se cachean 5 minutos y se recargan si aparece un `kid` desconocido.

### Variables de entorno

La infraestructura local (`docker-compose.yml`) usa las variables del `.env`. Los servicios backend comparten `LOG_LEVEL` (`debug`, `info`, `warn`, `error`; por defecto `info`) y leen las siguientes variables; si no están definidas se usan los valores por defecto pensados para desarrollo local.

**`authz-service`**

| Variable | Uso | Valor por defecto |
|----------|-----|-------------------|
| `AUTHZ_ADDR` | Dirección de escucha | `:8101` |
| `RAUTHY_ISSUER` | Issuer OIDC de Rauthy | `http://localhost:8100/auth/v1/` |
| `RAUTHY_JWKS_URL` | Endpoint JWKS de Rauthy | `http://localhost:8100/auth/v1/oidc/certs` |
| `RAUTHY_CLIENT_ID` | Client ID público del frontend | `scisie-frontend` |

**`core-api`**

| Variable | Uso | Valor por defecto |
|----------|-----|-------------------|
| `CORE_ADDR` | Dirección de escucha | `:8102` |
| `CORE_DB_HOST` | Host de PostgreSQL | `localhost` |
| `CORE_DB_PORT` | Puerto de PostgreSQL | `5432` |
| `CORE_DB_USER` | Usuario de aplicación de PostgreSQL | `core_app` |
| `CORE_DB_APP_PASSWORD` | Contraseña de `core_app` (definida en `.env`) | sin valor por defecto |
| `CORE_DB_NAME` | Base de datos | `scisie` |
| `CORE_DB_SSLMODE` | Modo SSL de PostgreSQL | `disable` |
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

Las dependencias (PostgreSQL, MinIO, NATS y SMTP) ya están disponibles en Docker Compose; los servicios cargan su configuración al iniciar, pero todavía no abren conexiones ni usan esos clientes.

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

Variables públicas del frontend (Vite las incrusta en el bundle; no poner secretos en ellas):

| Variable | Uso | Valor por defecto |
|----------|-----|-------------------|
| `VITE_OIDC_ISSUER` | Issuer OIDC de Rauthy | `http://localhost:8100/auth/v1/` |
| `VITE_OIDC_CLIENT_ID` | Client ID público del frontend | `scisie-frontend` |
| `VITE_AUTHZ_API_BASE` | Base de la API de `authz-service` en el navegador | `/api/authz` |

En desarrollo (`npm run dev`), Vite reenvía `/api/authz/*` a `http://localhost:8101/*`; la misma ruta se conserva en `npm run preview`. En producción, el reverse proxy debe publicar frontend y `/api/authz/*` bajo el mismo origen. Ver `frontend/.env.example`.

### Autenticación OIDC (Rauthy)

La SPA usa **Authorization Code + PKCE (`S256`)** con `oidc-client-ts` y un cliente público (sin `client_secret`). El access token y el ID token viven solo en memoria; `sessionStorage` guarda el estado transitorio de PKCE y una marca booleana `scisie.auth.session` (sin tokens). Al recargar se intenta restaurar la sesión con `prompt=none` por redirección de nivel superior (Rauthy bloquea iframes), y al cerrar sesión se limpia el estado local y se llama al *end-session* de Rauthy.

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

1. `/` sin sesión redirige a `/login`; el botón de login navega al `authorize` de Rauthy con PKCE.
2. Rauthy autentica y devuelve el código a `/auth/callback`; la SPA lo canjea por tokens (solo memoria) y vuelve a `/`.
3. `/` llama a `GET /api/authz/auth/me` con `Authorization: Bearer`; `authz-service` valida firma y claims contra el JWKS y responde `sub`/`email`.
4. Al recargar, la SPA intenta `prompt=none`; si la sesión del IdP sigue activa obtiene tokens nuevos y repite `/auth/me`; si no, redirige a `/login`.
5. **Cerrar sesión** limpia el estado local, invoca el *end-session* de Rauthy y vuelve a `/login`.

La documentación pedagógica completa está en `../docs/07-exposicion/componentes/autenticacion-oidc.md` y `../docs/07-exposicion/componentes/authz-service.md`.

## Documentación

La documentación del proyecto está en `../docs/`:

- `docs/01-planificacion/` — alcance y requisitos
- `docs/02-analisis/` — modelo de dominio, casos de uso e historias
- `docs/03-diseno/` — arquitectura, stack, modelo de datos y decisiones de implementación

## Estado actual

- Los tres servicios compilan, se ejecutan por separado y responden a `/health`.
- La infraestructura local (PostgreSQL, MinIO, NATS, Mailpit y Rauthy) está definida en `docker-compose.yml`.
- `authz-service` valida los JWT de Rauthy contra el JWKS real (firma, `iss`, `aud`, `exp`, `nbf`, `iat`, `typ` y `sub`) y protege `GET /auth/me`, que devuelve `sub` y `email`. Es fail-closed ante cualquier fallo.
- El login OIDC de la SPA está operativo de extremo a extremo: Authorization Code + PKCE, callback, shell protegido con `/auth/me`, restauración al recargar con `prompt=none` y logout con *end-session*. Verificado con Chrome headless; `localStorage` vacío y `sessionStorage` sin tokens.
- Pendiente para siguientes rebanadas: espejo `authz.usuarios`, roles/permisos, gestión de usuarios, refresh token con rotación, avatares y módulos funcionales.
- `core-api` y `communication-service` cargan su configuración de PostgreSQL, MinIO, NATS y SMTP, aún sin abrir conexiones.
- El frontend compila como SPA; faltan los módulos funcionales de inventario.
