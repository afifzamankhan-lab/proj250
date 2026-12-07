#!/usr/bin/env bash
# SUST CSE Portal - ekhoni backup nao (Usama, Day 8)
# chalao: ./scripts/db_backup.sh      -> backups/sust_cse_<date>.sql.gz
set -euo pipefail
cd "$(dirname "$0")/.."
mkdir -p backups
FILE="backups/sust_cse_$(date +%Y%m%d_%H%M%S).sql.gz"
docker compose exec -T postgres pg_dump -U postgres --no-owner --no-privileges sust_cse_portal | gzip > "$FILE"
echo "✅ Backup saved: $FILE ($(du -h "$FILE" | cut -f1))"
