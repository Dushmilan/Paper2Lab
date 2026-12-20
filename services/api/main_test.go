package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
)

func TestHealthz(t *testing.T) {
	r := newRouter(deps{DatabaseURL: "skip"})
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("healthz status = %d, want 200", rec.Code)
	}
	var body map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("healthz body is not JSON: %v", err)
	}
	if body["status"] != "ok" {
		t.Fatalf("healthz status = %q, want %q", body["status"], "ok")
	}
}

func TestRouterRecoversHandlerPanic(t *testing.T) {
	r, ok := newRouter(deps{DatabaseURL: "skip"}).(chi.Router)
	if !ok {
		t.Fatal("newRouter did not return a chi.Router")
	}
	r.Get("/panic", func(http.ResponseWriter, *http.Request) {
		panic("boom")
	})

	req := httptest.NewRequest(http.MethodGet, "/panic", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("panic status = %d, want 500", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "boom") {
		t.Fatal("panic details leaked to the response")
	}
}

func TestReadyzWithoutDB(t *testing.T) {
	r := newRouter(deps{DatabaseURL: "skip"})
	req := httptest.NewRequest(http.MethodGet, "/readyz", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("readyz status = %d, want 503 without DB", rec.Code)
	}
}

func TestBootCheckRejectsPlaceholderSecret(t *testing.T) {
	err := bootCheck("CHANGEME_session_secret_min_32_bytes_long_xxxx", "postgres://u:p@h/db?sslmode=disable")
	if err == nil {
		t.Fatal("bootCheck = nil, want error for CHANGEME SESSION_SECRET")
	}
}

func TestBootCheckRejectsPlaceholderDatabaseURL(t *testing.T) {
	err := bootCheck("a-very-long-real-session-secret-32bytes!", "postgres://paper2lab:CHANGEME_postgres_password@postgres:5432/paper2lab?sslmode=disable")
	if err == nil {
		t.Fatal("bootCheck = nil, want error for CHANGEME inside DATABASE_URL")
	}
}

func TestBootCheckRejectsShortSecret(t *testing.T) {
	for _, secret := range []string{"", "short", "1234567890123456789012345678901"} {
		if err := bootCheck(secret, "postgres://u:p@h/db?sslmode=disable"); err == nil {
			t.Fatalf("bootCheck(%q) = nil, want error for short/empty secret", secret)
		}
	}
}

func TestBootCheckAcceptsGoodValues(t *testing.T) {
	if err := bootCheck("test_session_secret_32bytes_long_xx", "postgres://u:p@h/db?sslmode=disable"); err != nil {
		t.Fatalf("bootCheck = %v, want nil for good values", err)
	}
}
