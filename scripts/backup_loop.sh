#!/bin/sh
# SUST CSE Portal - daily database backup (Usama - Day 8)
# Runs inside the "backup" container: one compressed pg_dump every 24 hours,
# and only the newest $BACKUP_KEEP files are kept.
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
  # delete everything except the newest $KEEP backups
  ls -1t /backups/sust_cse_*.sql.gz 2>/dev/null | tail -n +"$((KEEP + 1))" | xargs -r rm -f
  sleep 86400
done
