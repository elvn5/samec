package auth

import (
	"testing"
	"time"
)

func TestPasswordHashing(t *testing.T) {
	if _, err := HashPassword("short"); err == nil {
		t.Fatal("expected error for short password")
	}
	h, err := HashPassword("correct horse battery")
	if err != nil {
		t.Fatal(err)
	}
	if !CheckPassword(h, "correct horse battery") {
		t.Fatal("password should match")
	}
	if CheckPassword(h, "wrong password") {
		t.Fatal("wrong password should not match")
	}
}

func TestRandomToken(t *testing.T) {
	tok, hash, err := RandomToken(32)
	if err != nil {
		t.Fatal(err)
	}
	if len(tok) != 64 {
		t.Fatalf("token length = %d, want 64", len(tok))
	}
	if HashToken(tok) != hash {
		t.Fatal("hash mismatch")
	}
	tok2, _, _ := RandomToken(32)
	if tok == tok2 {
		t.Fatal("tokens must be random")
	}
}

func TestJWTRoundTrip(t *testing.T) {
	m := NewTokenManager("test-secret-test-secret-test-secret", time.Hour)
	tok, exp, err := m.Issue("user-1", "admin", "sess-1")
	if err != nil {
		t.Fatal(err)
	}
	if time.Until(exp) <= 0 {
		t.Fatal("expiry must be in the future")
	}
	c, err := m.Parse(tok)
	if err != nil {
		t.Fatal(err)
	}
	if c.Subject != "user-1" || c.Role != "admin" || c.SessionID != "sess-1" {
		t.Fatalf("unexpected claims: %+v", c)
	}
}

func TestJWTRejectsTamperedAndExpired(t *testing.T) {
	m := NewTokenManager("test-secret-test-secret-test-secret", time.Hour)
	other := NewTokenManager("another-secret-another-secret-xx", time.Hour)
	tok, _, _ := other.Issue("user-1", "admin", "s")
	if _, err := m.Parse(tok); err == nil {
		t.Fatal("token signed with another secret must be rejected")
	}

	m.now = func() time.Time { return time.Now().Add(-2 * time.Hour) }
	old, _, _ := m.Issue("user-1", "user", "s")
	m.now = time.Now
	if _, err := m.Parse(old); err == nil {
		t.Fatal("expired token must be rejected")
	}
}
