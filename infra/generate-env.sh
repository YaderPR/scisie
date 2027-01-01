#!/bin/sh
# Genera `repos/.env` con contraseñas aleatorias para el entorno local.
# No imprime secretos por pantalla. Si `.env` ya existe, no lo sobrescribe
# salvo que se pase `--force`.
set -eu

SCRIPT_DIR=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
ROOT_DIR=$(CDPATH= cd -- "$SCRIPT_DIR/.." && pwd)
ENV_FILE="$ROOT_DIR/.env"

if ! command -v openssl >/dev/null 2>&1; then
  echo "Error: se requiere openssl para generar los secretos." >&2
  exit 1
fi

if [ -f "$ENV_FILE" ] && [ "${1:-}" != "--force" ]; then
  echo "El archivo $ENV_FILE ya existe. Usa --force para regenerarlo." >&2
  exit 1
fi

rand_hex() {
  openssl rand -hex "$1"
}

key_id=$(rand_hex 4)
enc_key=$(openssl rand -base64 32)

umask 077
cat >"$ENV_FILE" <<EOF
# Archivo generado localmente por infra/generate-env.sh. No versionar.
POSTGRES_USER=postgres
POSTGRES_PASSWORD=$(rand_hex 24)
POSTGRES_PORT=5432

RAUTHY_DB_PASSWORD=$(rand_hex 24)
AUTHZ_DB_OWNER_PASSWORD=$(rand_hex 24)
CORE_DB_OWNER_PASSWORD=$(rand_hex 24)
COMM_DB_OWNER_PASSWORD=$(rand_hex 24)
AUTHZ_DB_APP_PASSWORD=$(rand_hex 24)
CORE_DB_APP_PASSWORD=$(rand_hex 24)
COMM_DB_APP_PASSWORD=$(rand_hex 24)

MINIO_API_PORT=9000
MINIO_CONSOLE_PORT=9001
MINIO_ROOT_USER=scisie-root
MINIO_ROOT_PASSWORD=$(rand_hex 24)
AUTHZ_S3_ACCESS_KEY=authz-service
AUTHZ_S3_SECRET_KEY=$(rand_hex 24)
CORE_S3_ACCESS_KEY=core-api
CORE_S3_SECRET_KEY=$(rand_hex 24)

NATS_PORT=4222
NATS_MONITOR_PORT=8222
NATS_USER=scisie
NATS_PASSWORD=$(rand_hex 24)

MAILPIT_SMTP_PORT=1025
MAILPIT_UI_PORT=8025

RAUTHY_HTTP_PORT=8100
RAUTHY_PUB_URL=localhost:8100
RAUTHY_ADMIN_EMAIL=admin@scisie.local
RAUTHY_ADMIN_PASSWORD=$(rand_hex 24)
RAUTHY_CLUSTER_SECRET_RAFT=$(rand_hex 24)
RAUTHY_CLUSTER_SECRET_API=$(rand_hex 24)
RAUTHY_ENC_KEYS="$key_id/$enc_key"
RAUTHY_ENC_KEY_ACTIVE=$key_id
RAUTHY_COOKIE_MODE=danger-insecure
RAUTHY_RP_ID=localhost
RAUTHY_RP_ORIGIN=http://localhost:8100

INTERNAL_API_TOKEN=$(rand_hex 32)
APP_PUBLIC_URL=http://localhost:5173
AUTHZ_ADDR=:8101
CORE_ADDR=:8102
COMM_ADDR=:8103
CORE_URL=http://localhost:8102
CORE_ALERTAS_INTERVALO=24h
CORE_OUTBOX_INTERVALO=5s
COMM_CORREO_INTERVALO=5s
EOF

echo "Archivo $ENV_FILE generado con secretos aleatorios (permisos 600)."
