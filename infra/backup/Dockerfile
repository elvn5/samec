# Scheduled PostgreSQL backups: pg_dump (custom format) + retention + optional rclone off-site copy.
# Client major version must be >= the server's: keep in sync with the postgres image in docker-compose.yml.
FROM postgres:17-alpine
RUN apk add --no-cache bash curl rclone tzdata
COPY --chmod=0755 entrypoint.sh backup.sh restore.sh /usr/local/bin/
ENV BACKUP_DIR=/backups \
    BACKUP_SCHEDULE="0 3 * * *" \
    BACKUP_RETENTION_DAYS=14
VOLUME ["/backups"]
HEALTHCHECK --interval=60s --start-period=10s --timeout=10s CMD ["/bin/sh", "-c", "pgrep crond >/dev/null"]
ENTRYPOINT ["/usr/local/bin/entrypoint.sh"]
