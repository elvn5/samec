-- name: ListNotes :many
SELECT * FROM notes WHERE user_id = sqlc.arg(user_id) ORDER BY created_at DESC LIMIT sqlc.arg(lim);

-- name: CreateNote :one
INSERT INTO notes (user_id, title, body) VALUES (sqlc.arg(user_id), sqlc.arg(title), sqlc.arg(body))
RETURNING *;

-- name: UpdateNote :one
UPDATE notes SET title = sqlc.arg(title), body = sqlc.arg(body)
WHERE id = sqlc.arg(id) AND user_id = sqlc.arg(user_id)
RETURNING *;

-- name: DeleteNote :execrows
DELETE FROM notes WHERE id = sqlc.arg(id) AND user_id = sqlc.arg(user_id);
