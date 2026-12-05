-- name: CreateUser :one
INSERT INTO users (email, name, password_hash, role)
VALUES (sqlc.arg(email), sqlc.arg(name), sqlc.arg(password_hash), sqlc.arg(role))
RETURNING *;

-- name: GetUserByEmail :one
SELECT * FROM users WHERE lower(email) = lower(sqlc.arg(email));

-- name: GetUserByID :one
SELECT * FROM users WHERE id = sqlc.arg(id);

-- name: GetUserByTelegramChatID :one
SELECT * FROM users WHERE telegram_chat_id = sqlc.arg(chat_id);

-- name: UpdateUserName :one
UPDATE users SET name = sqlc.arg(name) WHERE id = sqlc.arg(id) RETURNING *;

-- name: SetPassword :execrows
UPDATE users SET password_hash = sqlc.arg(password_hash) WHERE id = sqlc.arg(id);

-- name: MarkEmailVerified :exec
UPDATE users SET email_verified_at = coalesce(email_verified_at, now()) WHERE id = sqlc.arg(id);

-- name: EnsureAdmin :execrows
INSERT INTO users (email, name, password_hash, role, email_verified_at)
VALUES (sqlc.arg(email), 'Administrator', sqlc.arg(password_hash), 'admin', now())
ON CONFLICT DO NOTHING;

-- name: Stats :one
SELECT
    (SELECT count(*) FROM users)::bigint                                                AS users,
    (SELECT count(*) FROM users WHERE email_verified_at IS NOT NULL)::bigint            AS verified_users,
    (SELECT count(*) FROM users WHERE telegram_chat_id IS NOT NULL)::bigint             AS telegram_linked,
    (SELECT count(*) FROM notes)::bigint                                                AS notes,
    (SELECT count(*) FROM users WHERE created_at > now() - interval '7 days')::bigint   AS users_last_7_days,
    (SELECT count(*) FROM sessions WHERE revoked_at IS NULL AND expires_at > now())::bigint AS active_sessions,
    (pg_database_size(current_database()) / 1048576)::bigint                            AS database_size_mib;
