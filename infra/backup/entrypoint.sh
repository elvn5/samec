#!/usr/bin/env bash
set -euo pipefail

# busybox crond starts jobs with an empty environment: persist ours for backup.sh.
export -p | grep -E '^declare -x (PG|BACKUP_|RCLONE_|TZ)' > /etc/backup.env
chmod 600 /etc/backup.env

mkdir -p "${BACKUP_DIR}"
echo "${BACKUP_SCHEDULE} /usr/local/bin/backup.sh >> /proc/1/fd/1 2>> /proc/1/fd/2" > /etc/crontabs/root

echo "backup: schedule '${BACKUP_SCHEDULE}' (UTC unless TZ is set), retention ${BACKUP_RETENTION_DAYS} days, dir ${BACKUP_DIR}"
[[ -n "${RCLONE_REMOTE:-}" ]] && echo "backup: off-site copy to ${RCLONE_REMOTE}"

if [[ "${BACKUP_ON_START:-0}" == "1" ]]; then
  /usr/local/bin/backup.sh || echo "backup: initial backup failed" >&2
fi

exec crond -f -l 8
