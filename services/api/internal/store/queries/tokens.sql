-- name: CreateEmailToken :exec
INSERT INTO email_tokens (user_id, kind, token_hash, expires_at)
VALUES (sqlc.arg(user_id), sqlc.arg(kind), sqlc.arg(token_hash), sqlc.arg(expires_at));

-- name: ConsumeEmailToken :one
UPDATE email_tokens SET used_at = now()
WHERE kind = sqlc.arg(kind)
  AND token_hash = sqlc.arg(token_hash)
  AND used_at IS NULL
  AND expires_at > now()
RETURNING user_id;

-- name: CreateTelegramLinkCode :exec
INSERT INTO telegram_link_codes (code, user_id, expires_at)
VALUES (sqlc.arg(code), sqlc.arg(user_id), sqlc.arg(expires_at));

-- name: ConsumeTelegramLinkCode :one
DELETE FROM telegram_link_codes
WHERE code = sqlc.arg(code) AND expires_at > now()
RETURNING user_id;

-- name: DetachTelegramChat :exec
UPDATE users SET telegram_chat_id = NULL, telegram_username = NULL
WHERE telegram_chat_id = sqlc.arg(chat_id) AND id <> sqlc.arg(keep_user_id);

-- name: SetTelegram :one
UPDATE users
SET telegram_chat_id = sqlc.arg(chat_id), telegram_username = sqlc.narg(username)
WHERE id = sqlc.arg(id)
RETURNING *;

-- name: UnlinkTelegram :exec
UPDATE users SET telegram_chat_id = NULL, telegram_username = NULL WHERE id = sqlc.arg(id);
