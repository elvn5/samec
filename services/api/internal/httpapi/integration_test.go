package httpapi

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"erkek/api/internal/auth"
	"erkek/api/internal/config"
	"erkek/api/internal/mail"
	"erkek/api/internal/store"
	"erkek/api/internal/testdb"
)

func TestMain(m *testing.M) { testdb.Main(m) }

type apiHarness struct {
	t      *testing.T
	router *gin.Engine
	store  *store.Store
}

func newHarness(t *testing.T) *apiHarness {
	gin.SetMode(gin.TestMode)
	pool := testdb.New(t)
	st := store.New(pool)
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	mailer, _ := mail.New(config.SMTP{}, log) // log-only mailer
	srv := New(Deps{
		Config: config.Config{
			Env: "test", ServiceToken: "svc", PublicURL: "https://example.test",
			JWTTTL: time.Minute, RefreshTTL: time.Hour,
		},
		Store:  st,
		Admin:  store.NewAdmin(pool),
		Tokens: auth.NewTokenManager("test-secret-test-secret-test-secret", time.Minute),
		Mailer: mailer,
		Log:    log,
	})
	srv.limiter = newRateLimiter(10_000, time.Minute)
	return &apiHarness{t: t, router: srv.Router(), store: st}
}

// call performs a request and decodes the JSON response into out (if non-nil).
func (h *apiHarness) call(method, path, token string, body any, wantStatus int, out any) {
	h.t.Helper()
	var r io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		r = bytes.NewReader(b)
	}
	req := httptest.NewRequest(method, path, r)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	h.router.ServeHTTP(w, req)
	if w.Code != wantStatus {
		h.t.Fatalf("%s %s: status %d, want %d; body: %s", method, path, w.Code, wantStatus, w.Body.String())
	}
	if out != nil {
		if err := json.Unmarshal(w.Body.Bytes(), out); err != nil {
			h.t.Fatalf("%s %s: decode: %v; body: %s", method, path, err, w.Body.String())
		}
	}
}

func TestAuthLifecycle(t *testing.T) {
	h := newHarness(t)
	creds := map[string]string{"email": "alice@example.com", "password": "password123", "name": "Alice"}

	var reg authResponse
	h.call("POST", "/api/v1/auth/register", "", creds, http.StatusCreated, &reg)
	if reg.AccessToken == "" || reg.RefreshToken == "" || reg.User.Email != "alice@example.com" {
		t.Fatalf("register response: %+v", reg)
	}
	h.call("POST", "/api/v1/auth/register", "", creds, http.StatusConflict, nil)

	var me store.User
	h.call("GET", "/api/v1/me", reg.AccessToken, nil, http.StatusOK, &me)

	// Refresh rotates the token pair.
	var ref authResponse
	h.call("POST", "/api/v1/auth/refresh", "", map[string]string{"refreshToken": reg.RefreshToken}, http.StatusOK, &ref)
	if ref.RefreshToken == reg.RefreshToken {
		t.Fatal("refresh token must rotate")
	}
	h.call("GET", "/api/v1/me", ref.AccessToken, nil, http.StatusOK, nil)

	// Replaying the old refresh token revokes the session: both tokens die.
	h.call("POST", "/api/v1/auth/refresh", "", map[string]string{"refreshToken": reg.RefreshToken}, http.StatusUnauthorized, nil)
	h.call("GET", "/api/v1/me", ref.AccessToken, nil, http.StatusUnauthorized, nil)
	h.call("POST", "/api/v1/auth/refresh", "", map[string]string{"refreshToken": ref.RefreshToken}, http.StatusUnauthorized, nil)

	// Two devices; logout ends only the current one.
	var phone, laptop authResponse
	h.call("POST", "/api/v1/auth/login", "", creds, http.StatusOK, &phone)
	h.call("POST", "/api/v1/auth/login", "", creds, http.StatusOK, &laptop)
	h.call("POST", "/api/v1/auth/login", "", map[string]string{"email": "alice@example.com", "password": "wrong-password"}, http.StatusUnauthorized, nil)

	var sessions []store.Session
	h.call("GET", "/api/v1/me/sessions", laptop.AccessToken, nil, http.StatusOK, &sessions)
	if len(sessions) != 2 {
		t.Fatalf("want 2 active sessions, got %d", len(sessions))
	}
	h.call("POST", "/api/v1/auth/logout", phone.AccessToken, nil, http.StatusNoContent, nil)
	h.call("GET", "/api/v1/me", phone.AccessToken, nil, http.StatusUnauthorized, nil)
	h.call("GET", "/api/v1/me", laptop.AccessToken, nil, http.StatusOK, nil)

	// Changing the password signs out every other device.
	var tablet authResponse
	h.call("POST", "/api/v1/auth/login", "", creds, http.StatusOK, &tablet)
	h.call("POST", "/api/v1/me/password", laptop.AccessToken,
		map[string]string{"currentPassword": "password123", "newPassword": "newpassword456"}, http.StatusOK, nil)
	h.call("GET", "/api/v1/me", tablet.AccessToken, nil, http.StatusUnauthorized, nil)
	h.call("GET", "/api/v1/me", laptop.AccessToken, nil, http.StatusOK, nil)
	h.call("POST", "/api/v1/auth/login", "", creds, http.StatusUnauthorized, nil)
}

func TestPasswordResetRevokesAllSessions(t *testing.T) {
	h := newHarness(t)
	var reg authResponse
	h.call("POST", "/api/v1/auth/register", "", map[string]string{"email": "bob@example.com", "password": "password123"}, http.StatusCreated, &reg)

	tok, hash, _ := auth.RandomToken(32)
	if err := h.store.CreateEmailToken(t.Context(), reg.User.ID, "reset", hash, time.Hour); err != nil {
		t.Fatal(err)
	}
	h.call("POST", "/api/v1/auth/reset-password", "", map[string]string{"token": tok, "password": "brandnew123"}, http.StatusOK, nil)
	h.call("GET", "/api/v1/me", reg.AccessToken, nil, http.StatusUnauthorized, nil)
	h.call("POST", "/api/v1/auth/reset-password", "", map[string]string{"token": tok, "password": "again12345"}, http.StatusBadRequest, nil)
	h.call("POST", "/api/v1/auth/login", "", map[string]string{"email": "bob@example.com", "password": "brandnew123"}, http.StatusOK, nil)
}

func TestNotesAndAdmin(t *testing.T) {
	h := newHarness(t)
	var user authResponse
	h.call("POST", "/api/v1/auth/register", "", map[string]string{"email": "u@example.com", "password": "password123"}, http.StatusCreated, &user)

	var note store.Note
	h.call("POST", "/api/v1/notes", user.AccessToken, map[string]string{"title": "hello", "body": "world"}, http.StatusCreated, &note)
	h.call("POST", "/api/v1/notes", user.AccessToken, map[string]string{"title": ""}, http.StatusBadRequest, nil)
	h.call("PUT", "/api/v1/notes/"+note.ID, user.AccessToken, map[string]string{"title": "hi"}, http.StatusOK, nil)
	var notes []store.Note
	h.call("GET", "/api/v1/notes", user.AccessToken, nil, http.StatusOK, &notes)
	if len(notes) != 1 || notes[0].Title != "hi" {
		t.Fatalf("notes: %+v", notes)
	}
	h.call("GET", "/api/v1/admin/tables", user.AccessToken, nil, http.StatusForbidden, nil)

	hash, _ := auth.HashPassword("adminpass123")
	if _, err := h.store.EnsureAdmin(t.Context(), "admin@example.com", hash); err != nil {
		t.Fatal(err)
	}
	var admin authResponse
	h.call("POST", "/api/v1/auth/login", "", map[string]string{"email": "admin@example.com", "password": "adminpass123"}, http.StatusOK, &admin)

	var page struct {
		Rows  []map[string]any `json:"rows"`
		Total int              `json:"total"`
	}
	h.call("GET", "/api/v1/admin/tables/users/rows?q=u@example", admin.AccessToken, nil, http.StatusOK, &page)
	if page.Total != 1 {
		t.Fatalf("admin search total = %d", page.Total)
	}
	h.call("PATCH", "/api/v1/admin/tables/users/rows/"+user.User.ID, admin.AccessToken, map[string]any{"id": "x"}, http.StatusBadRequest, nil)
	h.call("GET", "/api/v1/admin/tables/nope/rows", admin.AccessToken, nil, http.StatusNotFound, nil)
	h.call("DELETE", "/api/v1/admin/tables/users/rows/"+admin.User.ID, admin.AccessToken, nil, http.StatusBadRequest, nil)

	// Demoting the admin takes effect immediately, even with a valid token.
	h.call("PATCH", "/api/v1/admin/tables/users/rows/"+admin.User.ID, admin.AccessToken, map[string]any{"role": "user"}, http.StatusOK, nil)
	h.call("GET", "/api/v1/admin/stats", admin.AccessToken, nil, http.StatusForbidden, nil)
}
