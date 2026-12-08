package store_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"erkek/api/internal/store"
	"erkek/api/internal/testdb"
)

func TestMain(m *testing.M) { testdb.Main(m) }

var ctx = context.Background()

func newUser(t *testing.T, st *store.Store, email string) store.User {
	t.Helper()
	u, err := st.CreateUser(ctx, email, "Test", "", "hash", "user")
	if err != nil {
		t.Fatalf("create user: %v", err)
	}
	return u
}

func TestUsers(t *testing.T) {
	st := store.New(testdb.New(t))

	u := newUser(t, st, "  Alice@Example.com ")
	if u.Email != "alice@example.com" || u.Role != "user" || u.EmailVerifiedAt != nil {
		t.Fatalf("unexpected user: %+v", u)
	}
	if _, err := st.CreateUser(ctx, "ALICE@example.com", "", "", "h", "user"); !errors.Is(err, store.ErrConflict) {
		t.Fatalf("duplicate email (case-insensitive) must conflict, got %v", err)
	}
	got, err := st.UserByEmail(ctx, "alice@EXAMPLE.com")
	if err != nil || got.ID != u.ID {
		t.Fatalf("UserByEmail: %v %+v", err, got)
	}
	if _, err := st.UserByID(ctx, "not-a-uuid"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("malformed id must be ErrNotFound, got %v", err)
	}
	if err := st.MarkEmailVerified(ctx, u.ID); err != nil {
		t.Fatal(err)
	}
	if got, _ := st.UserByID(ctx, u.ID); got.EmailVerifiedAt == nil {
		t.Fatal("email must be verified")
	}
	created, err := st.EnsureAdmin(ctx, "admin@example.com", "h")
	if err != nil || !created {
		t.Fatalf("EnsureAdmin first: %v %v", created, err)
	}
	if created, _ := st.EnsureAdmin(ctx, "admin@example.com", "h"); created {
		t.Fatal("EnsureAdmin must be idempotent")
	}
}

func TestEmailTokensAreSingleUseAndExpire(t *testing.T) {
	st := store.New(testdb.New(t))
	u := newUser(t, st, "a@example.com")

	if err := st.CreateEmailToken(ctx, u.ID, "verify", "h1", time.Hour); err != nil {
		t.Fatal(err)
	}
	if _, err := st.ConsumeEmailToken(ctx, "reset", "h1"); !errors.Is(err, store.ErrNotFound) {
		t.Fatal("token kind must match")
	}
	if id, err := st.ConsumeEmailToken(ctx, "verify", "h1"); err != nil || id != u.ID {
		t.Fatalf("consume: %v %s", err, id)
	}
	if _, err := st.ConsumeEmailToken(ctx, "verify", "h1"); !errors.Is(err, store.ErrNotFound) {
		t.Fatal("token must be single-use")
	}
	_ = st.CreateEmailToken(ctx, u.ID, "verify", "h2", -time.Minute)
	if _, err := st.ConsumeEmailToken(ctx, "verify", "h2"); !errors.Is(err, store.ErrNotFound) {
		t.Fatal("expired token must be rejected")
	}
}

func TestSessionRotationAndReuseDetection(t *testing.T) {
	st := store.New(testdb.New(t))
	u := newUser(t, st, "a@example.com")
	meta := store.SessionMeta{UserAgent: "test", IP: "127.0.0.1"}

	s, err := st.CreateSession(ctx, u.ID, "r1", meta, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if ok, _ := st.SessionActive(ctx, s.ID, u.ID); !ok {
		t.Fatal("new session must be active")
	}

	s2, gotUser, err := st.RotateRefreshToken(ctx, "r1", "r2", meta, time.Hour)
	if err != nil || s2.ID != s.ID || gotUser.ID != u.ID {
		t.Fatalf("rotate: %v", err)
	}
	if _, _, err := st.RotateRefreshToken(ctx, "unknown", "x", meta, time.Hour); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("unknown token: %v", err)
	}
	// Replaying the rotated-out token revokes the session.
	if _, _, err := st.RotateRefreshToken(ctx, "r1", "r3", meta, time.Hour); !errors.Is(err, store.ErrTokenReused) {
		t.Fatalf("reuse must be detected, got %v", err)
	}
	if ok, _ := st.SessionActive(ctx, s.ID, u.ID); ok {
		t.Fatal("session must be revoked after reuse")
	}
	if _, _, err := st.RotateRefreshToken(ctx, "r2", "r4", meta, time.Hour); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("current token of a revoked session must not work, got %v", err)
	}
}

func TestRevokeSessions(t *testing.T) {
	st := store.New(testdb.New(t))
	u := newUser(t, st, "a@example.com")
	other := newUser(t, st, "b@example.com")
	meta := store.SessionMeta{}

	a, _ := st.CreateSession(ctx, u.ID, "a", meta, time.Hour)
	b, _ := st.CreateSession(ctx, u.ID, "b", meta, time.Hour)
	c, _ := st.CreateSession(ctx, u.ID, "c", meta, time.Hour)
	o, _ := st.CreateSession(ctx, other.ID, "o", meta, time.Hour)
	_, _ = st.CreateSession(ctx, u.ID, "expired", meta, -time.Minute)

	list, err := st.ListSessions(ctx, u.ID, b.ID)
	if err != nil || len(list) != 3 {
		t.Fatalf("expected 3 active sessions, got %d (%v)", len(list), err)
	}
	for _, s := range list {
		if s.Current != (s.ID == b.ID) {
			t.Fatalf("current flag wrong for %s", s.ID)
		}
	}

	if err := st.RevokeSession(ctx, other.ID, a.ID); !errors.Is(err, store.ErrNotFound) {
		t.Fatal("must not revoke another user's session")
	}
	if err := st.RevokeSession(ctx, u.ID, a.ID); err != nil {
		t.Fatal(err)
	}
	if n, err := st.RevokeUserSessions(ctx, u.ID, b.ID); err != nil || n != 2 { // c + expired
		t.Fatalf("revoke others: n=%d err=%v", n, err)
	}
	for id, want := range map[string]bool{a.ID: false, b.ID: true, c.ID: false} {
		if ok, _ := st.SessionActive(ctx, id, u.ID); ok != want {
			t.Fatalf("session %s active=%v want %v", id, ok, want)
		}
	}
	if ok, _ := st.SessionActive(ctx, o.ID, other.ID); !ok {
		t.Fatal("other user's session must stay active")
	}
	if ok, _ := st.SessionActive(ctx, b.ID, other.ID); ok {
		t.Fatal("session must be bound to its user")
	}
}

func TestTelegramLinkMovesChat(t *testing.T) {
	st := store.New(testdb.New(t))
	a := newUser(t, st, "a@example.com")
	b := newUser(t, st, "b@example.com")

	_ = st.CreateTelegramLinkCode(ctx, a.ID, "code-a", time.Minute)
	_ = st.CreateTelegramLinkCode(ctx, b.ID, "code-b", time.Minute)
	_ = st.CreateTelegramLinkCode(ctx, b.ID, "expired", -time.Minute)

	u, err := st.LinkTelegram(ctx, "code-a", 42, "alice")
	if err != nil || *u.TelegramChatID != 42 || *u.TelegramUsername != "alice" {
		t.Fatalf("link a: %v %+v", err, u)
	}
	if _, err := st.LinkTelegram(ctx, "code-a", 42, ""); !errors.Is(err, store.ErrNotFound) {
		t.Fatal("code must be single-use")
	}
	if _, err := st.LinkTelegram(ctx, "expired", 42, ""); !errors.Is(err, store.ErrNotFound) {
		t.Fatal("expired code must be rejected")
	}
	u, err = st.LinkTelegram(ctx, "code-b", 42, "")
	if err != nil || u.ID != b.ID || u.TelegramUsername != nil {
		t.Fatalf("link b: %v %+v", err, u)
	}
	if got, _ := st.UserByID(ctx, a.ID); got.TelegramChatID != nil {
		t.Fatal("chat must be detached from the previous account")
	}
	if got, err := st.UserByTelegramChatID(ctx, 42); err != nil || got.ID != b.ID {
		t.Fatalf("by chat: %v", err)
	}
}

func TestNotesOwnership(t *testing.T) {
	st := store.New(testdb.New(t))
	a := newUser(t, st, "a@example.com")
	b := newUser(t, st, "b@example.com")

	n1, _ := st.CreateNote(ctx, a.ID, "one", "")
	time.Sleep(5 * time.Millisecond)
	n2, _ := st.CreateNote(ctx, a.ID, "two", "body")

	list, err := st.ListNotes(ctx, a.ID, 10)
	if err != nil || len(list) != 2 || list[0].ID != n2.ID {
		t.Fatalf("list newest first: %v %+v", err, list)
	}
	if _, err := st.UpdateNote(ctx, b.ID, n1.ID, "hack", ""); !errors.Is(err, store.ErrNotFound) {
		t.Fatal("must not update another user's note")
	}
	if err := st.DeleteNote(ctx, b.ID, n1.ID); !errors.Is(err, store.ErrNotFound) {
		t.Fatal("must not delete another user's note")
	}
	upd, err := st.UpdateNote(ctx, a.ID, n1.ID, "one!", "x")
	if err != nil || upd.Title != "one!" || !upd.UpdatedAt.After(n1.UpdatedAt) {
		t.Fatalf("update: %v %+v", err, upd)
	}
	if err := st.DeleteNote(ctx, a.ID, n1.ID); err != nil {
		t.Fatal(err)
	}
	st2, err := st.Stats(ctx)
	if err != nil || st2.Users != 2 || st2.Notes != 1 {
		t.Fatalf("stats: %v %+v", err, st2)
	}
}

func TestAdminBrowser(t *testing.T) {
	pool := testdb.New(t)
	st := store.New(pool)
	adm := store.NewAdmin(pool)
	u := newUser(t, st, "alice@example.com")
	_, _ = st.CreateSession(ctx, u.ID, "secret-hash", store.SessionMeta{}, time.Hour)

	tables, err := adm.Tables(ctx)
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]store.Table{}
	for _, tb := range tables {
		names[tb.Name] = tb
	}
	for _, want := range []string{"users", "notes", "sessions", "email_tokens", "telegram_link_codes"} {
		if _, ok := names[want]; !ok {
			t.Fatalf("table %s missing from %v", want, names)
		}
	}
	if _, ok := names["schema_migrations"]; ok {
		t.Fatal("schema_migrations must be hidden")
	}
	users := names["users"]
	if users.PrimaryKey != "id" {
		t.Fatalf("users pk = %q", users.PrimaryKey)
	}

	rows, total, err := adm.Rows(ctx, users, store.ListParams{Query: "ALICE", Sort: "email"})
	if err != nil || total != 1 || len(rows) != 1 {
		t.Fatalf("search: %v total=%d", err, total)
	}
	if _, leaked := rows[0]["password_hash"]; leaked {
		t.Fatal("password_hash leaked")
	}
	sessRows, _, _ := adm.Rows(ctx, names["sessions"], store.ListParams{})
	if _, leaked := sessRows[0]["refresh_token_hash"]; leaked {
		t.Fatal("refresh_token_hash leaked")
	}

	row, err := adm.Update(ctx, users, u.ID, map[string]any{"name": "Renamed", "telegram_chat_id": json.Number("9007199254740993"), "role": "admin"})
	if err != nil {
		t.Fatal(err)
	}
	if row["name"] != "Renamed" || row["telegram_chat_id"].(json.Number).String() != "9007199254740993" || row["role"] != "admin" {
		t.Fatalf("update result: %+v", row)
	}
	if _, err := adm.Update(ctx, users, u.ID, map[string]any{"role": "superuser"}); err == nil {
		t.Fatal("invalid enum value must fail")
	} else if msg, ok := store.PgErrorMessage(err); !ok || msg == "" {
		t.Fatalf("expected a Postgres error message, got %v", err)
	}

	created, err := adm.Insert(ctx, users, map[string]any{"email": "bob@example.com", "password_hash": "x"})
	if err != nil {
		t.Fatal(err)
	}
	id := created["id"].(string)
	if _, err := adm.Get(ctx, users, id); err != nil {
		t.Fatal(err)
	}
	if err := adm.Delete(ctx, users, id); err != nil {
		t.Fatal(err)
	}
	if err := adm.Delete(ctx, users, id); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("second delete: %v", err)
	}
}
