#!/bin/sh
# Inicializa las bases y roles de PostgreSQL en el primer arranque del volumen.
# Se ejecuta automáticamente desde /docker-entrypoint-initdb.d del contenedor.
set -eu

psql -v ON_ERROR_STOP=1 \
  --username "$POSTGRES_USER" \
  --dbname postgres \
  -v rauthy_password="$RAUTHY_DB_PASSWORD" \
  -v authz_owner_password="$AUTHZ_DB_OWNER_PASSWORD" \
  -v core_owner_password="$CORE_DB_OWNER_PASSWORD" \
  -v comm_owner_password="$COMM_DB_OWNER_PASSWORD" \
  -v authz_app_password="$AUTHZ_DB_APP_PASSWORD" \
  -v core_app_password="$CORE_DB_APP_PASSWORD" \
  -v comm_app_password="$COMM_DB_APP_PASSWORD" <<'EOSQL'
CREATE ROLE rauthy LOGIN PASSWORD :'rauthy_password';

CREATE ROLE authz_owner LOGIN PASSWORD :'authz_owner_password';
CREATE ROLE core_owner LOGIN PASSWORD :'core_owner_password';
CREATE ROLE comm_owner LOGIN PASSWORD :'comm_owner_password';

CREATE ROLE authz_app LOGIN PASSWORD :'authz_app_password';
CREATE ROLE core_app LOGIN PASSWORD :'core_app_password';
CREATE ROLE comm_app LOGIN PASSWORD :'comm_app_password';

CREATE DATABASE rauthy OWNER rauthy;
REVOKE ALL ON DATABASE rauthy FROM PUBLIC;

CREATE DATABASE scisie;
REVOKE ALL ON DATABASE scisie FROM PUBLIC;

GRANT CONNECT ON DATABASE scisie TO
  authz_owner, core_owner, comm_owner,
  authz_app, core_app, comm_app;

\connect scisie

REVOKE ALL ON SCHEMA public FROM PUBLIC;

CREATE SCHEMA authz AUTHORIZATION authz_owner;
CREATE SCHEMA core AUTHORIZATION core_owner;
CREATE SCHEMA communications AUTHORIZATION comm_owner;

GRANT USAGE ON SCHEMA authz TO authz_app;
GRANT USAGE ON SCHEMA core TO core_app;
GRANT USAGE ON SCHEMA communications TO comm_app;
EOSQL
