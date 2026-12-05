package store

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound = errors.New("not found")
	ErrConflict = errors.New("already exists")
)

type Store struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Store { return &Store{pool: pool} }

func (s *Store) Ping(ctx context.Context) error { return s.pool.Ping(ctx) }

type User struct {
	ID               string     `json:"id"`
	Email            string     `json:"email"`
	Name             string     `json:"name"`
	PasswordHash     string     `json:"-"`
	Role             string     `json:"role"`
	EmailVerifiedAt  *time.Time `json:"emailVerifiedAt"`
	TelegramChatID   *int64     `json:"telegramChatId"`
	TelegramUsername *string    `json:"telegramUsername"`
	CreatedAt        time.Time  `json:"createdAt"`
	UpdatedAt        time.Time  `json:"updatedAt"`
}

const userCols = `id::text, email, name, password_hash, role::text, email_verified_at,
	telegram_chat_id, telegram_username, created_at, updated_at`

func scanUser(row pgx.Row) (User, error) {
	var u User
	err := row.Scan(&u.ID, &u.Email, &u.Name, &u.PasswordHash, &u.Role, &u.EmailVerifiedAt,
		&u.TelegramChatID, &u.TelegramUsername, &u.CreatedAt, &u.UpdatedAt)
	return u, mapErr(err)
}

func mapErr(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			return ErrConflict
		case "22P02": // invalid_text_representation, e.g. malformed uuid
			return ErrNotFound
		}
	}
	return err
}

func NormalizeEmail(e string) string { return strings.ToLower(strings.TrimSpace(e)) }

// ---- users ----

func (s *Store) CreateUser(ctx context.Context, email, name, passwordHash, role string) (User, error) {
	return scanUser(s.pool.QueryRow(ctx,
		`INSERT INTO users (email, name, password_hash, role) VALUES ($1, $2, $3, $4::text::user_role)
		 RETURNING `+userCols, NormalizeEmail(email), strings.TrimSpace(name), passwordHash, role))
}

func (s *Store) UserByEmail(ctx context.Context, email string) (User, error) {
	return scanUser(s.pool.QueryRow(ctx, `SELECT `+userCols+` FROM users WHERE lower(email) = $1`, NormalizeEmail(email)))
}

func (s *Store) UserByID(ctx context.Context, id string) (User, error) {
	return scanUser(s.pool.QueryRow(ctx, `SELECT `+userCols+` FROM users WHERE id = $1::text::uuid`, id))
}

func (s *Store) UserByTelegramChatID(ctx context.Context, chatID int64) (User, error) {
	return scanUser(s.pool.QueryRow(ctx, `SELECT `+userCols+` FROM users WHERE telegram_chat_id = $1`, chatID))
}

func (s *Store) UpdateUserName(ctx context.Context, id, name string) (User, error) {
	return scanUser(s.pool.QueryRow(ctx,
		`UPDATE users SET name = $2 WHERE id = $1::text::uuid RETURNING `+userCols, id, strings.TrimSpace(name)))
}

func (s *Store) SetPassword(ctx context.Context, id, passwordHash string) error {
	tag, err := s.pool.Exec(ctx, `UPDATE users SET password_hash = $2 WHERE id = $1::text::uuid`, id, passwordHash)
	if err != nil {
		return mapErr(err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) MarkEmailVerified(ctx context.Context, id string) error {
	_, err := s.pool.Exec(ctx, `UPDATE users SET email_verified_at = coalesce(email_verified_at, now()) WHERE id = $1::text::uuid`, id)
	return mapErr(err)
}

// EnsureAdmin creates the bootstrap admin if no user with that email exists.
func (s *Store) EnsureAdmin(ctx context.Context, email, passwordHash string) (created bool, err error) {
	tag, err := s.pool.Exec(ctx,
		`INSERT INTO users (email, name, password_hash, role, email_verified_at)
		 VALUES ($1, 'Administrator', $2, 'admin', now())
		 ON CONFLICT DO NOTHING`, NormalizeEmail(email), passwordHash)
	if err != nil {
		return false, mapErr(err)
	}
	return tag.RowsAffected() == 1, nil
}

// ---- email tokens ----

func (s *Store) CreateEmailToken(ctx context.Context, userID, kind, tokenHash string, ttl time.Duration) error {
	_, err := s.pool.Exec(ctx,
		`INSERT INTO email_tokens (user_id, kind, token_hash, expires_at) VALUES ($1::text::uuid, $2, $3, now() + make_interval(secs => $4))`,
		userID, kind, tokenHash, ttl.Seconds())
	return mapErr(err)
}

// ConsumeEmailToken marks a valid token as used and returns its user id.
func (s *Store) ConsumeEmailToken(ctx context.Context, kind, tokenHash string) (string, error) {
	var userID string
	err := s.pool.QueryRow(ctx,
		`UPDATE email_tokens SET used_at = now()
		 WHERE kind = $1 AND token_hash = $2 AND used_at IS NULL AND expires_at > now()
		 RETURNING user_id::text`, kind, tokenHash).Scan(&userID)
	return userID, mapErr(err)
}

// ---- telegram ----

func (s *Store) CreateTelegramLinkCode(ctx context.Context, userID, code string, ttl time.Duration) error {
	_, err := s.pool.Exec(ctx,
		`INSERT INTO telegram_link_codes (code, user_id, expires_at) VALUES ($1, $2::text::uuid, now() + make_interval(secs => $3))`,
		code, userID, ttl.Seconds())
	return mapErr(err)
}

func (s *Store) LinkTelegram(ctx context.Context, code string, chatID int64, username string) (User, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return User{}, err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	var userID string
	if err := tx.QueryRow(ctx,
		`DELETE FROM telegram_link_codes WHERE code = $1 AND expires_at > now() RETURNING user_id::text`, code,
	).Scan(&userID); err != nil {
		return User{}, mapErr(err)
	}
	// A chat can be linked to only one account: detach it from any previous one.
	if _, err := tx.Exec(ctx,
		`UPDATE users SET telegram_chat_id = NULL, telegram_username = NULL WHERE telegram_chat_id = $1 AND id <> $2::text::uuid`,
		chatID, userID); err != nil {
		return User{}, mapErr(err)
	}
	u, err := scanUser(tx.QueryRow(ctx,
		`UPDATE users SET telegram_chat_id = $2, telegram_username = nullif($3::text, '') WHERE id = $1::text::uuid RETURNING `+userCols,
		userID, chatID, username))
	if err != nil {
		return User{}, err
	}
	return u, tx.Commit(ctx)
}

func (s *Store) UnlinkTelegram(ctx context.Context, userID string) error {
	_, err := s.pool.Exec(ctx, `UPDATE users SET telegram_chat_id = NULL, telegram_username = NULL WHERE id = $1::text::uuid`, userID)
	return mapErr(err)
}

// ---- notes ----

type Note struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

const noteCols = `id::text, title, body, created_at, updated_at`

func scanNote(row pgx.Row) (Note, error) {
	var n Note
	err := row.Scan(&n.ID, &n.Title, &n.Body, &n.CreatedAt, &n.UpdatedAt)
	return n, mapErr(err)
}

func (s *Store) ListNotes(ctx context.Context, userID string, limit int) ([]Note, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT `+noteCols+` FROM notes WHERE user_id = $1::text::uuid ORDER BY created_at DESC LIMIT $2`, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	notes := []Note{}
	for rows.Next() {
		n, err := scanNote(rows)
		if err != nil {
			return nil, err
		}
		notes = append(notes, n)
	}
	return notes, rows.Err()
}

func (s *Store) CreateNote(ctx context.Context, userID, title, body string) (Note, error) {
	return scanNote(s.pool.QueryRow(ctx,
		`INSERT INTO notes (user_id, title, body) VALUES ($1::text::uuid, $2, $3) RETURNING `+noteCols, userID, title, body))
}

func (s *Store) UpdateNote(ctx context.Context, userID, id, title, body string) (Note, error) {
	return scanNote(s.pool.QueryRow(ctx,
		`UPDATE notes SET title = $3, body = $4 WHERE id = $2::text::uuid AND user_id = $1::text::uuid RETURNING `+noteCols,
		userID, id, title, body))
}

func (s *Store) DeleteNote(ctx context.Context, userID, id string) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM notes WHERE id = $2::text::uuid AND user_id = $1::text::uuid`, userID, id)
	if err != nil {
		return mapErr(err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// ---- stats ----

type Stats struct {
	Users           int64 `json:"users"`
	VerifiedUsers   int64 `json:"verifiedUsers"`
	TelegramLinked  int64 `json:"telegramLinked"`
	Notes           int64 `json:"notes"`
	UsersLast7Days  int64 `json:"usersLast7Days"`
	DatabaseSizeMiB int64 `json:"databaseSizeMiB"`
}

func (s *Store) Stats(ctx context.Context) (Stats, error) {
	var st Stats
	err := s.pool.QueryRow(ctx, `SELECT
		(SELECT count(*) FROM users),
		(SELECT count(*) FROM users WHERE email_verified_at IS NOT NULL),
		(SELECT count(*) FROM users WHERE telegram_chat_id IS NOT NULL),
		(SELECT count(*) FROM notes),
		(SELECT count(*) FROM users WHERE created_at > now() - interval '7 days'),
		(SELECT pg_database_size(current_database()) / 1048576)`).
		Scan(&st.Users, &st.VerifiedUsers, &st.TelegramLinked, &st.Notes, &st.UsersLast7Days, &st.DatabaseSizeMiB)
	return st, err
}
