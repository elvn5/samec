package httpapi

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"erkek/api/internal/auth"
	"erkek/api/internal/config"
)

func testServer() *gin.Engine {
	gin.SetMode(gin.TestMode)
	s := New(Deps{
		Config: config.Config{
			Env:          "test",
			ServiceToken: "svc-secret",
			CORSOrigins:  []string{"http://localhost:4200"},
		},
		Tokens: auth.NewTokenManager("test-secret-test-secret-test-secret", time.Hour),
		Log:    slog.New(slog.NewTextHandler(io.Discard, nil)),
	})
	return s.Router()
}

func do(r http.Handler, method, path string, headers map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, nil)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestHealthz(t *testing.T) {
	w := do(testServer(), http.MethodGet, "/healthz", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d", w.Code)
	}
}

func TestProtectedRoutesRequireToken(t *testing.T) {
	r := testServer()
	for _, path := range []string{"/api/v1/me", "/api/v1/notes", "/api/v1/admin/tables"} {
		if w := do(r, http.MethodGet, path, nil); w.Code != http.StatusUnauthorized {
			t.Errorf("%s: status = %d, want 401", path, w.Code)
		}
		if w := do(r, http.MethodGet, path, map[string]string{"Authorization": "Bearer garbage"}); w.Code != http.StatusUnauthorized {
			t.Errorf("%s with bad token: status = %d, want 401", path, w.Code)
		}
	}
}

func TestInternalRequiresServiceToken(t *testing.T) {
	r := testServer()
	if w := do(r, http.MethodGet, "/internal/stats", nil); w.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", w.Code)
	}
	if w := do(r, http.MethodGet, "/internal/stats", map[string]string{"X-Service-Token": "wrong"}); w.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", w.Code)
	}
}

func TestCORSPreflight(t *testing.T) {
	r := testServer()
	w := do(r, http.MethodOptions, "/api/v1/auth/login", map[string]string{"Origin": "http://localhost:4200"})
	if w.Code != http.StatusNoContent {
		t.Fatalf("status = %d", w.Code)
	}
	if got := w.Header().Get("Access-Control-Allow-Origin"); got != "http://localhost:4200" {
		t.Fatalf("allow-origin = %q", got)
	}
	w = do(r, http.MethodOptions, "/api/v1/auth/login", map[string]string{"Origin": "https://evil.example"})
	if got := w.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("unexpected allow-origin %q for foreign origin", got)
	}
}

func TestRateLimiter(t *testing.T) {
	l := newRateLimiter(2, time.Minute)
	now := time.Now()
	l.now = func() time.Time { return now }
	for i := range 2 {
		if !l.Allow("a") {
			t.Fatalf("request %d must pass", i+1)
		}
	}
	if l.Allow("a") {
		t.Fatal("third request must be limited")
	}
	if !l.Allow("b") {
		t.Fatal("other keys are independent")
	}
	now = now.Add(2 * time.Minute)
	if !l.Allow("a") {
		t.Fatal("window must reset")
	}
}
