#!/usr/bin/env bash
# Load the schema and seed data into a PostgreSQL database (manual setup).
#
#   scripts/seed.sh                  # uses DB_* env vars or defaults below
#   DB_NAME=other scripts/seed.sh
#
# Docker users don't need this: docker-compose loads both files on first start.
set -euo pipefail

cd "$(dirname "$0")/.."

export PGHOST="${DB_HOST:-localhost}"
export PGPORT="${DB_PORT:-5432}"
export PGUSER="${DB_USER:-postgres}"
export PGPASSWORD="${DB_PASSWORD:-postgres}"
DB_NAME="${DB_NAME:-ndhu_student_hub}"

if psql -lqt | cut -d'|' -f1 | grep -qw "$DB_NAME"; then
  echo "Database '$DB_NAME' already exists — drop it first to reseed:" >&2
  echo "  dropdb $DB_NAME" >&2
  exit 1
fi

createdb "$DB_NAME"
psql -v ON_ERROR_STOP=1 -q -d "$DB_NAME" -f docs/schema.sql
psql -v ON_ERROR_STOP=1 -q -d "$DB_NAME" -f data/seed.sql
psql -v ON_ERROR_STOP=1 -q -d "$DB_NAME" -f data/prerequisites.sql
echo "Seeded '$DB_NAME': $(psql -tAq -d "$DB_NAME" -c 'SELECT COUNT(*) FROM course') courses."
