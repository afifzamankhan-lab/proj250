#!/bin/sh
# SUST CSE Portal - protidin database backup (Usama, Day 8)
# "backup" container e chole: 24 ghonta por por ekta compress kora pg_dump,
# ar shudhu notun $BACKUP_KEEP ta file rakhe.
set -eu
KEEP="${BACKUP_KEEP:-7}"
while true; do
  FILE="/backups/sust_cse_$(date +%Y%m%d_%H%M%S).sql.gz"
  if pg_dump --no-owner --no-privileges | gzip > "$FILE.tmp"; then
    mv "$FILE.tmp" "$FILE"
    echo "backup saved: $FILE"
  else
    rm -f "$FILE.tmp"
    echo "backup FAILED at $(date)"
  fi
  # notun $KEEP ta backup chara baki sob muche
  ls -1t /backups/sust_cse_*.sql.gz 2>/dev/null | tail -n +"$((KEEP + 1))" | xargs -r rm -f
  sleep 86400
done
