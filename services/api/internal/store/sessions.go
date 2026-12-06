package store

import (
	"context"
	"errors"
	"time"

	"github.com/uptrace/bun"
)

type Session struct {
	ID         string    `json:"id"`
	UserAgent  string    `json:"userAgent"`
	IP         string    `json:"ip"`
	CreatedAt  time.Time `json:"createdAt"`
	LastUsedAt time.Time `json:"lastUsedAt"`
	ExpiresAt  time.Time `json:"expiresAt"`
	Current    bool      `json:"current"`
}

func toSession(s sessionRow) Session {
	return Session{
		ID: s.ID, UserAgent: s.UserAgent, IP: s.IP,
		CreatedAt: s.CreatedAt, LastUsedAt: s.LastUsedAt, ExpiresAt: s.ExpiresAt,
	}
}

// SessionMeta describes the client that signs in or refreshes.
type SessionMeta struct {
	UserAgent string
	IP        string
}

func truncate(s string, n int) string {
	if len(s) > n {
		return s[:n]
	}
	return s
}

func (s *Store) CreateSession(ctx context.Context, userID, refreshHash string, meta SessionMeta, ttl time.Duration) (Session, error) {
	row := sessionRow{
		UserID:           userID,
		RefreshTokenHash: refreshHash,
		UserAgent:        truncate(meta.UserAgent, 300),
		IP:               truncate(meta.IP, 64),
		ExpiresAt:        time.Now().Add(ttl),
	}
	if _, err := s.db.NewInsert().Model(&row).Returning("*").Exec(ctx); err != nil {
		return Session{}, mapErr(err)
	}
	return toSession(row), nil
}

// RotateRefreshToken replaces oldHash with newHash and returns the session and its user.
// Errors: ErrNotFound (unknown/expired/revoked token), ErrTokenReused (old token replayed → session revoked).
func (s *Store) RotateRefreshToken(ctx context.Context, oldHash, newHash string, meta SessionMeta, ttl time.Duration) (Session, User, error) {
	var cur sessionRow
	err := mapErr(s.db.NewSelect().Model(&cur).Where("refresh_token_hash = ?", oldHash).Scan(ctx))
	if errors.Is(err, ErrNotFound) {
		// Not the current token. If it is the previous one, someone is replaying a rotated token.
		var prev sessionRow
		if perr := s.db.NewSelect().Model(&prev).Where("previous_token_hash = ?", oldHash).Scan(ctx); perr == nil {
			if _, rerr := s.db.NewUpdate().Model((*sessionRow)(nil)).Set("revoked_at = now()").
				Where("id = ? AND revoked_at IS NULL", prev.ID).Exec(ctx); rerr != nil {
				return Session{}, User{}, rerr
			}
			return Session{}, User{}, ErrTokenReused
		}
		return Session{}, User{}, ErrNotFound
	}
	if err != nil {
		return Session{}, User{}, err
	}

	// Rotation succeeds only if the token is still the current one (guards against concurrent refreshes).
	var row sessionRow
	err = s.db.NewUpdate().Model((*sessionRow)(nil)).
		Set("previous_token_hash = refresh_token_hash").
		Set("refresh_token_hash = ?", newHash).
		Set("last_used_at = now()").
		Set("expires_at = ?", time.Now().Add(ttl)).
		Set("user_agent = ?", truncate(meta.UserAgent, 300)).
		Set("ip = ?", truncate(meta.IP, 64)).
		Where("id = ? AND refresh_token_hash = ? AND revoked_at IS NULL AND expires_at > now()", cur.ID, oldHash).
		Returning("*").Scan(ctx, &row)
	if err != nil {
		return Session{}, User{}, mapErr(err) // revoked, expired or lost a concurrent race
	}
	u, err := s.UserByID(ctx, row.UserID)
	if err != nil {
		return Session{}, User{}, err
	}
	return toSession(row), u, nil
}

func activeSessions(q *bun.SelectQuery) *bun.SelectQuery {
	return q.Where("revoked_at IS NULL AND expires_at > now()")
}

func (s *Store) SessionActive(ctx context.Context, sessionID, userID string) (bool, error) {
	ok, err := activeSessions(s.db.NewSelect().Model((*sessionRow)(nil))).
		Where("id = ? AND user_id = ?", sessionID, userID).Exists(ctx)
	if errors.Is(mapErr(err), ErrNotFound) {
		return false, nil
	}
	return ok, err
}

func (s *Store) ListSessions(ctx context.Context, userID, currentID string) ([]Session, error) {
	var rows []sessionRow
	if err := activeSessions(s.db.NewSelect().Model(&rows)).
		Where("user_id = ?", userID).Order("last_used_at DESC").Scan(ctx); err != nil {
		return nil, mapErr(err)
	}
	out := make([]Session, 0, len(rows))
	for _, r := range rows {
		sess := toSession(r)
		sess.Current = r.ID == currentID
		out = append(out, sess)
	}
	return out, nil
}

func (s *Store) RevokeSession(ctx context.Context, userID, sessionID string) error {
	return mustAffect(s.db.NewUpdate().Model((*sessionRow)(nil)).Set("revoked_at = now()").
		Where("id = ? AND user_id = ? AND revoked_at IS NULL", sessionID, userID).Exec(ctx))
}

// RevokeUserSessions revokes every session of the user except keepID ("" = revoke all).
func (s *Store) RevokeUserSessions(ctx context.Context, userID, keepID string) (int64, error) {
	q := s.db.NewUpdate().Model((*sessionRow)(nil)).Set("revoked_at = now()").
		Where("user_id = ? AND revoked_at IS NULL", userID)
	if keepID != "" {
		q = q.Where("id <> ?", keepID)
	}
	res, err := q.Exec(ctx)
	if err != nil {
		return 0, mapErr(err)
	}
	return res.RowsAffected()
}

func (s *Store) DeleteStaleSessions(ctx context.Context) (int64, error) {
	res, err := s.db.NewDelete().Model((*sessionRow)(nil)).
		Where("expires_at < now() - interval '30 days' OR revoked_at < now() - interval '30 days'").Exec(ctx)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
