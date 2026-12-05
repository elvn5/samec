#!/usr/bin/env bash
# Creates a verified pg_dump, prunes old ones, optionally copies off-site and pings a healthcheck.
set -euo pipefail
# shellcheck source=/dev/null
[[ -f /etc/backup.env ]] && source /etc/backup.env

: "${PGDATABASE:?PGDATABASE is required}"
BACKUP_DIR="${BACKUP_DIR:-/backups}"
RETENTION="${BACKUP_RETENTION_DAYS:-14}"

ping_hc() { # $1 = "" | "/fail" | "/start"
  if [[ -n "${BACKUP_HEALTHCHECK_URL:-}" ]]; then
    curl -fsS -m 10 --retry 3 "${BACKUP_HEALTHCHECK_URL}$1" >/dev/null || true
  fi
}
fail() { echo "backup: FAILED: $*" >&2; ping_hc /fail; exit 1; }
trap 'fail "line $LINENO"' ERR

ping_hc /start
ts="$(date -u +%Y%m%dT%H%M%SZ)"
file="${BACKUP_DIR}/${PGDATABASE}_${ts}.dump"
tmp="${file}.partial"

echo "backup: dumping ${PGDATABASE}@${PGHOST:-localhost} -> ${file}"
pg_dump --format=custom --compress=9 --no-owner --no-privileges --file="${tmp}"

# Verify the archive is readable before declaring success.
pg_restore --list "${tmp}" >/dev/null || fail "archive verification failed"
mv "${tmp}" "${file}"
size="$(du -h "${file}" | cut -f1)"
echo "backup: ok (${size})"

# Local retention
find "${BACKUP_DIR}" -maxdepth 1 -name "${PGDATABASE}_*.dump" -type f -mtime "+${RETENTION}" -print -delete
find "${BACKUP_DIR}" -maxdepth 1 -name '*.partial' -type f -mmin +120 -delete

# Off-site copy (configure the remote with RCLONE_CONFIG_<NAME>_* env vars)
if [[ -n "${RCLONE_REMOTE:-}" ]]; then
  echo "backup: uploading to ${RCLONE_REMOTE}"
  rclone copy --no-traverse "${file}" "${RCLONE_REMOTE}" || fail "rclone upload failed"
  rclone delete --min-age "${RETENTION}d" --include "${PGDATABASE}_*.dump" "${RCLONE_REMOTE}" || echo "backup: remote prune failed" >&2
fi

ping_hc ""
