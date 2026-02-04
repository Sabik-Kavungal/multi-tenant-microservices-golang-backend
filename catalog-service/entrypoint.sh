#!/bin/sh
set -e

# Wait for Postgres to be ready
until psql "$DATABASE_URL" -c '\q' 2>/dev/null; do
  echo "Waiting for Postgres..."
  sleep 1
done

# Run catalog migration when:
# - categories does not exist (fresh DB), or
# - offerings exists (legacy schema -> new schema, one-time)
RUN_MIGRATION=0
if ! psql "$DATABASE_URL" -tAc "SELECT 1 FROM information_schema.tables WHERE table_schema='public' AND table_name='categories'" 2>/dev/null | grep -q 1; then
  RUN_MIGRATION=1
elif psql "$DATABASE_URL" -tAc "SELECT 1 FROM information_schema.tables WHERE table_schema='public' AND table_name='offerings'" 2>/dev/null | grep -q 1; then
  RUN_MIGRATION=1
fi

if [ "$RUN_MIGRATION" = "1" ]; then
  echo "Running catalog schema migration..."
  psql "$DATABASE_URL" -f /root/migrations/001_init_catalog_schema.sql
  echo "Catalog schema migration done."
fi

exec ./main
