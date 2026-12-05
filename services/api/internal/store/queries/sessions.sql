-- name: CreateSession :one
INSERT INTO sessions (user_id, refresh_token_hash, user_agent, ip, expires_at)
VALUES (sqlc.arg(user_id), sqlc.arg(refresh_token_hash), sqlc.arg(user_agent), sqlc.arg(ip), sqlc.arg(expires_at))
RETURNING *;

-- name: GetSessionByRefreshHash :one
SELECT * FROM sessions WHERE refresh_token_hash = sqlc.arg(token_hash);

-- name: GetSessionByPreviousHash :one
SELECT * FROM sessions WHERE previous_token_hash = sqlc.arg(token_hash);

-- Rotation succeeds only if the token is still the current one (guards against concurrent refreshes).
-- name: RotateSession :one
UPDATE sessions
SET previous_token_hash = refresh_token_hash,
    refresh_token_hash  = sqlc.arg(new_hash),
    last_used_at        = now(),
    expires_at          = sqlc.arg(expires_at),
    user_agent          = sqlc.arg(user_agent),
    ip                  = sqlc.arg(ip)
WHERE id = sqlc.arg(id)
  AND refresh_token_hash = sqlc.arg(old_hash)
  AND revoked_at IS NULL
  AND expires_at > now()
RETURNING *;

-- name: IsSessionActive :one
SELECT EXISTS (
    SELECT 1 FROM sessions
    WHERE id = sqlc.arg(id) AND user_id = sqlc.arg(user_id) AND revoked_at IS NULL AND expires_at > now()
);

-- name: ListActiveSessions :many
SELECT * FROM sessions
WHERE user_id = sqlc.arg(user_id) AND revoked_at IS NULL AND expires_at > now()
ORDER BY last_used_at DESC;

-- name: RevokeSession :execrows
UPDATE sessions SET revoked_at = now()
WHERE id = sqlc.arg(id) AND user_id = sqlc.arg(user_id) AND revoked_at IS NULL;

-- name: RevokeSessionByID :exec
UPDATE sessions SET revoked_at = now() WHERE id = sqlc.arg(id) AND revoked_at IS NULL;

-- name: RevokeUserSessions :execrows
-- Revokes all sessions of a user except `keep_id` (pass NULL to revoke all).
UPDATE sessions SET revoked_at = now()
WHERE user_id = sqlc.arg(user_id)
  AND revoked_at IS NULL
  AND (sqlc.narg(keep_id)::uuid IS NULL OR id <> sqlc.narg(keep_id)::uuid);

-- name: DeleteStaleSessions :execrows
DELETE FROM sessions WHERE expires_at < now() - interval '30 days' OR revoked_at < now() - interval '30 days';
