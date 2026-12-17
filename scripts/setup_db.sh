#!/usr/bin/env bash
set -euo pipefail

DB_NAME="${DB_NAME:-sekura_db}"
PG_USER="${PG_USER:-postgres}"

echo "Menyiapkan database PostgreSQL: ${DB_NAME}"
psql -U "${PG_USER}" -tc "SELECT 1 FROM pg_database WHERE datname = '${DB_NAME}'" | grep -q 1 || \
  psql -U "${PG_USER}" -c "CREATE DATABASE ${DB_NAME};"

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
DB_DIR="$(dirname "${SCRIPT_DIR}")/db"

for f in 001_init_roles_schemas.sql 002_sekura_app_tables.sql 003_target_sim_tables.sql 004_seed_demo.sql 005_organization_settings.sql; do
  echo "Menjalankan ${f}..."
  psql -U "${PG_USER}" -d "${DB_NAME}" -v ON_ERROR_STOP=1 -f "${DB_DIR}/${f}"
done

echo "Setup database Sekura selesai."
