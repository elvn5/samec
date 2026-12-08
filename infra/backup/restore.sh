#!/usr/bin/env bash
# Restores a dump into the configured database (DESTRUCTIVE: replaces existing objects).
#   docker compose exec backup restore.sh /backups/erkek_20260101T030000Z.dump
#   docker compose exec backup restore.sh --list            # show available dumps
#   docker compose exec backup restore.sh remote:<file>     # fetch from RCLONE_REMOTE first
set -euo pipefail
# shellcheck source=/dev/null
[[ -f /etc/backup.env ]] && source /etc/backup.env
BACKUP_DIR="${BACKUP_DIR:-/backups}"

if [[ "${1:-}" == "" || "${1:-}" == "--list" ]]; then
  echo "Local dumps:"; ls -lh "${BACKUP_DIR}"/*.dump 2>/dev/null || echo "  (none)"
  if [[ -n "${RCLONE_REMOTE:-}" ]]; then echo "Remote dumps (${RCLONE_REMOTE}):"; rclone lsl "${RCLONE_REMOTE}" || true; fi
  exit 0
fi

src="$1"
if [[ "${src}" == remote:* ]]; then
  name="${src#remote:}"
  rclone copy "${RCLONE_REMOTE}/${name}" "${BACKUP_DIR}/"
  src="${BACKUP_DIR}/${name}"
fi
[[ -f "${src}" ]] || { echo "No such file: ${src}" >&2; exit 1; }

if [[ "${RESTORE_CONFIRM:-}" != "yes" ]]; then
  read -r -p "Restore ${src} into ${PGDATABASE}@${PGHOST}? Existing data will be replaced. Type 'yes': " answer
  [[ "${answer}" == "yes" ]] || { echo "Aborted."; exit 1; }
fi

echo "Taking a safety backup first..."
/usr/local/bin/backup.sh

echo "Restoring ${src}..."
pg_restore --clean --if-exists --no-owner --no-privileges --single-transaction --dbname="${PGDATABASE}" "${src}"
echo "Restore complete. Restart the api service: docker compose restart api"
