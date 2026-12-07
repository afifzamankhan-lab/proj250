#!/usr/bin/env bash
# SUST CSE Portal - backup restore (Usama, Day 8)
# chalao: ./scripts/db_restore.sh backups/sust_cse_20261206_120000.sql.gz
# shabdhan: database er sob kichu backup diye bodle jabe.
set -euo pipefail
cd "$(dirname "$0")/.."
FILE="${1:-}"
if [ -z "$FILE" ] || [ ! -f "$FILE" ]; then
  echo "Usage: $0 backups/<file>.sql.gz"
  ls -1t backups/*.sql.gz 2>/dev/null | head -5
  exit 1
fi
read -r -p "This will REPLACE all data with $FILE. Type yes to continue: " OK
[ "$OK" = "yes" ] || { echo "Cancelled."; exit 1; }
docker compose exec -T postgres psql -U postgres -d sust_cse_portal -v ON_ERROR_STOP=1 \
  -c "DROP SCHEMA public CASCADE; CREATE SCHEMA public;"
gunzip -c "$FILE" | docker compose exec -T postgres psql -U postgres -d sust_cse_portal -v ON_ERROR_STOP=1 -q
echo "✅ Restored from $FILE. Restart the API: docker compose restart backend"
