#!/bin/sh
# Crea los buckets privados de SCISIE y los usuarios de MinIO con permisos
# limitados a su bucket. Se ejecuta como contenedor de inicialización.
set -eu

: "${MINIO_ROOT_USER:?falta MINIO_ROOT_USER}"
: "${MINIO_ROOT_PASSWORD:?falta MINIO_ROOT_PASSWORD}"
: "${AUTHZ_S3_ACCESS_KEY:?falta AUTHZ_S3_ACCESS_KEY}"
: "${AUTHZ_S3_SECRET_KEY:?falta AUTHZ_S3_SECRET_KEY}"
: "${CORE_S3_ACCESS_KEY:?falta CORE_S3_ACCESS_KEY}"
: "${CORE_S3_SECRET_KEY:?falta CORE_S3_SECRET_KEY}"

MC_DIR=${MC_CONFIG_DIR:-/tmp/.mc}
export MC_CONFIG_DIR="$MC_DIR"
mkdir -p "$MC_CONFIG_DIR"

# Espera breve por si MinIO aún está terminando de arrancar.
attempt=0
until mc alias set local http://minio:9000 "$MINIO_ROOT_USER" "$MINIO_ROOT_PASSWORD" >/dev/null 2>&1; do
  attempt=$((attempt + 1))
  if [ "$attempt" -ge 30 ]; then
    echo "No se pudo conectar con MinIO." >&2
    exit 1
  fi
  sleep 2
done
mc alias set local http://minio:9000 "$MINIO_ROOT_USER" "$MINIO_ROOT_PASSWORD" >/dev/null

for bucket in avatars core-media; do
  mc mb --ignore-existing "local/${bucket}" >/dev/null
  mc anonymous set private "local/${bucket}" >/dev/null
done

create_service_user() {
  user=$1
  secret=$2
  policy=$3
  policy_file=$4

  if ! mc admin user info local "$user" >/dev/null 2>&1; then
    mc admin user add local "$user" "$secret" >/dev/null
  fi

  if ! mc admin policy info local "$policy" >/dev/null 2>&1; then
    mc admin policy create local "$policy" "$policy_file" >/dev/null
  fi

  if ! mc admin policy entities local --policy "$policy" --user "$user" 2>/dev/null | grep -q "$user"; then
    mc admin policy attach local "$policy" --user "$user" >/dev/null
  fi
}

create_service_user \
  "$AUTHZ_S3_ACCESS_KEY" \
  "$AUTHZ_S3_SECRET_KEY" \
  "scisie-authz" \
  "/etc/minio/policies/authz-service.json"

create_service_user \
  "$CORE_S3_ACCESS_KEY" \
  "$CORE_S3_SECRET_KEY" \
  "scisie-core" \
  "/etc/minio/policies/core-api.json"

echo "MinIO inicializado: buckets avatars y core-media, usuarios authz-service y core-api."
