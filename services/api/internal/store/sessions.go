package store

import (
	"context"
	"errors"
	"time"

	"samec/api/internal/store/sqlcdb"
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

func toSession(s sqlcdb.Session) Session {
	return Session{
		ID: s.ID, UserAgent: s.UserAgent, IP: s.Ip,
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
	row, err := s.q.CreateSession(ctx, sqlcdb.CreateSessionParams{
		UserID:           userID,
		RefreshTokenHash: refreshHash,
		UserAgent:        truncate(meta.UserAgent, 300),
		Ip:               truncate(meta.IP, 64),
		ExpiresAt:        time.Now().Add(ttl),
	})
	if err != nil {
		return Session{}, mapErr(err)
	}
	return toSession(row), nil
}

// RotateRefreshToken replaces oldHash with newHash and returns the session and its user.
// Errors: ErrNotFound (unknown/expired/revoked token), ErrTokenReused (old token replayed → session revoked).
func (s *Store) RotateRefreshToken(ctx context.Context, oldHash, newHash string, meta SessionMeta, ttl time.Duration) (Session, User, error) {
	cur, err := s.q.GetSessionByRefreshHash(ctx, oldHash)
	if errors.Is(mapErr(err), ErrNotFound) {
		// Not the current token. If it is the previous one, someone is replaying a rotated token.
		if prev, perr := s.q.GetSessionByPreviousHash(ctx, &oldHash); perr == nil {
			if rerr := s.q.RevokeSessionByID(ctx, prev.ID); rerr != nil {
				return Session{}, User{}, rerr
			}
			return Session{}, User{}, ErrTokenReused
		}
		return Session{}, User{}, ErrNotFound
	}
	if err != nil {
		return Session{}, User{}, err
	}

	row, err := s.q.RotateSession(ctx, sqlcdb.RotateSessionParams{
		ID:        cur.ID,
		OldHash:   oldHash,
		NewHash:   newHash,
		ExpiresAt: time.Now().Add(ttl),
		UserAgent: truncate(meta.UserAgent, 300),
		Ip:        truncate(meta.IP, 64),
	})
	if err != nil {
		return Session{}, User{}, mapErr(err) // revoked, expired or lost a concurrent race
	}
	u, err := s.UserByID(ctx, row.UserID)
	if err != nil {
		return Session{}, User{}, err
	}
	return toSession(row), u, nil
}

func (s *Store) SessionActive(ctx context.Context, sessionID, userID string) (bool, error) {
	ok, err := s.q.IsSessionActive(ctx, sqlcdb.IsSessionActiveParams{ID: sessionID, UserID: userID})
	if errors.Is(mapErr(err), ErrNotFound) {
		return false, nil
	}
	return ok, err
}

func (s *Store) ListSessions(ctx context.Context, userID, currentID string) ([]Session, error) {
	rows, err := s.q.ListActiveSessions(ctx, userID)
	if err != nil {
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
	n, err := s.q.RevokeSession(ctx, sqlcdb.RevokeSessionParams{ID: sessionID, UserID: userID})
	if err != nil {
		return mapErr(err)
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// RevokeUserSessions revokes every session of the user except keepID ("" = revoke all).
func (s *Store) RevokeUserSessions(ctx context.Context, userID, keepID string) (int64, error) {
	var keep *string
	if keepID != "" {
		keep = &keepID
	}
	n, err := s.q.RevokeUserSessions(ctx, sqlcdb.RevokeUserSessionsParams{UserID: userID, KeepID: keep})
	return n, mapErr(err)
}

func (s *Store) DeleteStaleSessions(ctx context.Context) (int64, error) {
	return s.q.DeleteStaleSessions(ctx)
}
