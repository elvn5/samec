// Package store is the data access layer, built on the Bun ORM (github.com/uptrace/bun) over the
// shared pgx pool. Models live in models.go; the dynamic admin browser lives in admin.go.
package store

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"math/big"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/pgdialect"
)

var (
	ErrNotFound = errors.New("not found")
	ErrConflict = errors.New("already exists")
	// ErrTokenReused means an already-rotated refresh token was presented (likely stolen);
	// the whole session has been revoked.
	ErrTokenReused = errors.New("refresh token reuse detected")
	// ErrForbidden means the record exists but the caller may not see or change it.
	ErrForbidden = errors.New("forbidden")
)

type Store struct {
	pool *pgxpool.Pool
	db   *bun.DB
}

func New(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool, db: bun.NewDB(stdlib.OpenDBFromPool(pool), pgdialect.New())}
}

func (s *Store) Ping(ctx context.Context) error { return s.pool.Ping(ctx) }

func mapErr(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, sql.ErrNoRows) || errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			if pgErr.ConstraintName == "users_username_lower_idx" {
				return ValidationError{Msg: "this username is taken"}
			}
			return ErrConflict
		case "23503": // foreign_key_violation: the referenced post or user is gone
			return ErrNotFound
		case "22P02": // invalid_text_representation, e.g. malformed uuid
			return ErrNotFound
		}
	}
	return err
}

// mustAffect turns "no rows changed" into ErrNotFound.
func mustAffect(res sql.Result, err error) error {
	if err != nil {
		return mapErr(err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

func NormalizeEmail(e string) string { return strings.ToLower(strings.TrimSpace(e)) }

// ---- users ----

var (
	usernameRe     = regexp.MustCompile(`^[A-Za-z0-9_]{3,15}$`)
	usernameStrip  = regexp.MustCompile(`[^a-z0-9_]`)
	reservedHandle = map[string]bool{
		"home": true, "explore": true, "notifications": true, "history": true, "settings": true, "login": true,
		"logout": true, "register": true, "signup": true, "signin": true, "admin": true, "api": true, "search": true,
		"status": true, "compose": true, "about": true, "help": true, "support": true, "root": true, "system": true,
		"erkek": true, "verify_email": true, "i": true,
	}
)

// ValidateUsername checks the handle format and the reserved list.
func ValidateUsername(u string) error {
	if !usernameRe.MatchString(u) {
		return ValidationError{Msg: "username must be 3–15 characters: letters, digits and _"}
	}
	if reservedHandle[strings.ToLower(u)] {
		return ValidationError{Msg: "this username is reserved"}
	}
	return nil
}

func (s *Store) CreateUser(ctx context.Context, email, name, username, passwordHash, role string) (User, error) {
	email = NormalizeEmail(email)
	if username == "" {
		var err error
		if username, err = s.freeUsername(ctx, email); err != nil {
			return User{}, err
		}
	} else if err := ValidateUsername(username); err != nil {
		return User{}, err
	}
	u := User{Email: email, Name: strings.TrimSpace(name), Username: username, PasswordHash: passwordHash, Role: role}
	_, err := s.db.NewInsert().Model(&u).Returning("*").Exec(ctx)
	return u, mapErr(err)
}

// freeUsername derives an unused handle from the email's local part.
func (s *Store) freeUsername(ctx context.Context, email string) (string, error) {
	base := usernameStrip.ReplaceAllString(strings.SplitN(email, "@", 2)[0], "")
	if len(base) > 10 {
		base = base[:10]
	}
	if len(base) < 3 {
		base = "user" + base
	}
	for attempt := 0; attempt < 8; attempt++ {
		candidate := base
		if attempt > 0 || reservedHandle[base] {
			n, err := rand.Int(rand.Reader, big.NewInt(10000))
			if err != nil {
				return "", err
			}
			candidate = fmt.Sprintf("%s%04d", base, n.Int64())
		}
		taken, err := s.db.NewSelect().Model((*User)(nil)).Where("lower(username) = lower(?)", candidate).Exists(ctx)
		if err != nil {
			return "", err
		}
		if !taken {
			return candidate, nil
		}
	}
	return "", errors.New("could not pick a free username")
}

func (s *Store) userWhere(ctx context.Context, where string, args ...any) (User, error) {
	var u User
	err := s.db.NewSelect().Model(&u).Where(where, args...).Limit(1).Scan(ctx)
	return u, mapErr(err)
}

func (s *Store) UserByEmail(ctx context.Context, email string) (User, error) {
	return s.userWhere(ctx, "lower(email) = lower(?)", NormalizeEmail(email))
}

func (s *Store) UserByID(ctx context.Context, id string) (User, error) {
	return s.userWhere(ctx, "id = ?", id)
}

func (s *Store) UserByUsername(ctx context.Context, username string) (User, error) {
	return s.userWhere(ctx, "lower(username) = lower(?)", username)
}

func (s *Store) UserByTelegramChatID(ctx context.Context, chatID int64) (User, error) {
	return s.userWhere(ctx, "telegram_chat_id = ?", chatID)
}

// ProfilePatch holds the editable profile fields; nil means "leave unchanged".
type ProfilePatch struct {
	Name     *string
	Username *string
	Bio      *string
	Location *string
	Website  *string
}

func (s *Store) UpdateProfile(ctx context.Context, id string, p ProfilePatch) (User, error) {
	q := s.db.NewUpdate().Model((*User)(nil)).Where("id = ?", id).Returning("*")
	set := func(col string, v *string) {
		if v != nil {
			q = q.Set("? = ?", bun.Ident(col), strings.TrimSpace(*v))
		}
	}
	if p.Username != nil {
		if err := ValidateUsername(strings.TrimSpace(*p.Username)); err != nil {
			return User{}, err
		}
	}
	set("name", p.Name)
	set("username", p.Username)
	set("bio", p.Bio)
	set("location", p.Location)
	set("website", p.Website)
	if p == (ProfilePatch{}) {
		return s.UserByID(ctx, id)
	}
	var u User
	err := q.Scan(ctx, &u)
	return u, mapErr(err)
}

func (s *Store) SetPassword(ctx context.Context, id, passwordHash string) error {
	return mustAffect(s.db.NewUpdate().Model((*User)(nil)).Set("password_hash = ?", passwordHash).Where("id = ?", id).Exec(ctx))
}

func (s *Store) MarkEmailVerified(ctx context.Context, id string) error {
	_, err := s.db.NewUpdate().Model((*User)(nil)).
		Set("email_verified_at = coalesce(email_verified_at, now())").Where("id = ?", id).Exec(ctx)
	return mapErr(err)
}

// EnsureAdmin creates the bootstrap admin if no user with that email exists.
func (s *Store) EnsureAdmin(ctx context.Context, email, passwordHash string) (created bool, err error) {
	email = NormalizeEmail(email)
	exists, err := s.db.NewSelect().Model((*User)(nil)).Where("lower(email) = ?", email).Exists(ctx)
	if err != nil || exists {
		return false, mapErr(err)
	}
	username, err := s.freeUsername(ctx, email)
	if err != nil {
		return false, err
	}
	now := time.Now()
	u := User{Email: email, Name: "Administrator", Username: username, PasswordHash: passwordHash, Role: "admin", EmailVerifiedAt: &now}
	res, err := s.db.NewInsert().Model(&u).On("CONFLICT DO NOTHING").Exec(ctx)
	if err != nil {
		return false, mapErr(err)
	}
	n, _ := res.RowsAffected()
	return n == 1, nil
}

// ---- email tokens ----

func (s *Store) CreateEmailToken(ctx context.Context, userID, kind, tokenHash string, ttl time.Duration) error {
	_, err := s.db.NewInsert().Model(&EmailToken{UserID: userID, Kind: kind, TokenHash: tokenHash, ExpiresAt: time.Now().Add(ttl)}).Exec(ctx)
	return mapErr(err)
}

// ConsumeEmailToken marks a valid token as used and returns its user id.
func (s *Store) ConsumeEmailToken(ctx context.Context, kind, tokenHash string) (string, error) {
	var userID string
	err := s.db.NewUpdate().Model((*EmailToken)(nil)).
		Set("used_at = now()").
		Where("kind = ? AND token_hash = ? AND used_at IS NULL AND expires_at > now()", kind, tokenHash).
		Returning("user_id").Scan(ctx, &userID)
	return userID, mapErr(err)
}

// ---- telegram ----

func (s *Store) CreateTelegramLinkCode(ctx context.Context, userID, code string, ttl time.Duration) error {
	_, err := s.db.NewInsert().Model(&TelegramLinkCode{Code: code, UserID: userID, ExpiresAt: time.Now().Add(ttl)}).Exec(ctx)
	return mapErr(err)
}

func (s *Store) LinkTelegram(ctx context.Context, code string, chatID int64, username string) (User, error) {
	var u User
	err := s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		var userID string
		if err := tx.NewDelete().Model((*TelegramLinkCode)(nil)).
			Where("code = ? AND expires_at > now()", code).Returning("user_id").Scan(ctx, &userID); err != nil {
			return mapErr(err)
		}
		// A chat can be linked to only one account: detach it from any previous one.
		if _, err := tx.NewUpdate().Model((*User)(nil)).
			Set("telegram_chat_id = NULL, telegram_username = NULL").
			Where("telegram_chat_id = ? AND id <> ?", chatID, userID).Exec(ctx); err != nil {
			return mapErr(err)
		}
		var uname *string
		if username != "" {
			uname = &username
		}
		return mapErr(tx.NewUpdate().Model((*User)(nil)).
			Set("telegram_chat_id = ?, telegram_username = ?", chatID, uname).
			Where("id = ?", userID).Returning("*").Scan(ctx, &u))
	})
	return u, err
}

func (s *Store) UnlinkTelegram(ctx context.Context, userID string) error {
	_, err := s.db.NewUpdate().Model((*User)(nil)).
		Set("telegram_chat_id = NULL, telegram_username = NULL").Where("id = ?", userID).Exec(ctx)
	return mapErr(err)
}

// ---- notes ----

func (s *Store) ListNotes(ctx context.Context, userID string, limit int32) ([]Note, error) {
	notes := []Note{}
	err := s.db.NewSelect().Model(&notes).Where("user_id = ?", userID).Order("created_at DESC").Limit(int64(limit)).Scan(ctx)
	return notes, mapErr(err)
}

func (s *Store) CreateNote(ctx context.Context, userID, title, body string) (Note, error) {
	n := Note{UserID: userID, Title: title, Body: body}
	_, err := s.db.NewInsert().Model(&n).Returning("*").Exec(ctx)
	return n, mapErr(err)
}

func (s *Store) UpdateNote(ctx context.Context, userID, id, title, body string) (Note, error) {
	var n Note
	err := s.db.NewUpdate().Model((*Note)(nil)).Set("title = ?, body = ?", title, body).
		Where("id = ? AND user_id = ?", id, userID).Returning("*").Scan(ctx, &n)
	return n, mapErr(err)
}

func (s *Store) DeleteNote(ctx context.Context, userID, id string) error {
	return mustAffect(s.db.NewDelete().Model((*Note)(nil)).Where("id = ? AND user_id = ?", id, userID).Exec(ctx))
}

// ---- stats ----

type Stats struct {
	Users           int64 `bun:"users" json:"users"`
	VerifiedUsers   int64 `bun:"verified_users" json:"verifiedUsers"`
	TelegramLinked  int64 `bun:"telegram_linked" json:"telegramLinked"`
	Notes           int64 `bun:"notes" json:"notes"`
	Posts           int64 `bun:"posts" json:"posts"`
	UsersLast7Days  int64 `bun:"users_last_7_days" json:"usersLast7Days"`
	ActiveSessions  int64 `bun:"active_sessions" json:"activeSessions"`
	DatabaseSizeMiB int64 `bun:"database_size_mib" json:"databaseSizeMiB"`
}

func (s *Store) Stats(ctx context.Context) (Stats, error) {
	var st Stats
	err := s.db.NewRaw(`SELECT
		(SELECT count(*) FROM users)                                                     AS users,
		(SELECT count(*) FROM users WHERE email_verified_at IS NOT NULL)                 AS verified_users,
		(SELECT count(*) FROM users WHERE telegram_chat_id IS NOT NULL)                  AS telegram_linked,
		(SELECT count(*) FROM notes)                                                     AS notes,
		(SELECT count(*) FROM posts)                                                     AS posts,
		(SELECT count(*) FROM users WHERE created_at > now() - interval '7 days')        AS users_last_7_days,
		(SELECT count(*) FROM sessions WHERE revoked_at IS NULL AND expires_at > now())  AS active_sessions,
		(pg_database_size(current_database()) / 1048576)                                 AS database_size_mib`).Scan(ctx, &st)
	return st, err
}
