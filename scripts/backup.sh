#!/usr/bin/env bash
# Dump the database to backups/ndhu_<timestamp>.sql.gz.
#
#   scripts/backup.sh            # from the running docker compose stack
#   scripts/backup.sh --local    # from a local PostgreSQL (DB_* env vars)
#
# Restore with:  gunzip -c backups/<file>.sql.gz | psql -d ndhu_student_hub
set -euo pipefail

cd "$(dirname "$0")/.."
mkdir -p backups
out="backups/ndhu_$(date +%Y%m%d_%H%M%S).sql.gz"

if [[ "${1:-}" == "--local" ]]; then
  PGPASSWORD="${DB_PASSWORD:-postgres}" pg_dump \
    -h "${DB_HOST:-localhost}" -p "${DB_PORT:-5432}" -U "${DB_USER:-postgres}" \
    "${DB_NAME:-ndhu_student_hub}" | gzip > "$out"
else
  docker compose exec -T db pg_dump -U postgres ndhu_student_hub | gzip > "$out"
fi

echo "Backup written to $out"
