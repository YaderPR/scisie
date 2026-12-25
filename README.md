# SCISIE — Monorepo

Sistema de Control de Inventario y Seguimiento de Equipos Informáticos.

Este repositorio contiene el esqueleto inicial del proyecto:

- `backend/`: módulo Go único con tres servicios independientes (Gin):
  - `cmd/authz-service` — puerto por defecto `8101` (`AUTHZ_ADDR`)
  - `cmd/core-api` — puerto por defecto `8102` (`CORE_ADDR`)
  - `cmd/communication-service` — puerto por defecto `8103` (`COMM_ADDR`)
- `frontend/`: SvelteKit 3 + Svelte 5 + TypeScript + Tailwind CSS en modo SPA (`adapter-static`), con npm.

## Requisitos

- Go 1.27 o superior
- Node.js 26 y npm 12 (versiones usadas en el entorno de desarrollo; pueden variar dentro de rangos compatibles)
- Docker y Docker Compose (se incorporarán en el bloque de infraestructura)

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

Cada servicio expone `GET /health`. Ejemplo:

```bash
curl http://localhost:8101/health
# {"service":"authz-service","status":"ok"}
```

Variables de entorno:

| Variable | Uso | Valor por defecto |
|----------|-----|-------------------|
| `AUTHZ_ADDR` | Dirección de escucha de `authz-service` | `:8101` |
| `CORE_ADDR` | Dirección de escucha de `core-api` | `:8102` |
| `COMM_ADDR` | Dirección de escucha de `communication-service` | `:8103` |
| `LOG_LEVEL` | Nivel de log (`debug`, `info`, `warn`, `error`) | `info` |

Las dependencias, la base de datos, MinIO, NATS y Rauthy se integrarán en bloques posteriores.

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

## Documentación

La documentación del proyecto está en `../docs/`:

- `docs/01-planificacion/` — alcance y requisitos
- `docs/02-analisis/` — modelo de dominio, casos de uso e historias
- `docs/03-diseno/` — arquitectura, stack, modelo de datos y decisiones de implementación

## Estado actual

Esqueleto mínimo funcional: los tres servicios compilan, se ejecutan por separado y responden a `/health`; el frontend compila como SPA. Aún no hay integración con PostgreSQL, MinIO, NATS ni Rauthy.
