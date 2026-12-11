package auth

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

// Integration tests use the real users table and Redis. They are skipped
// unless TEST_DATABASE_URL and TEST_REDIS_URL are set; CI provides both.
func integrationEnv(t *testing.T) (*PGStore, *RedisSessions, *redis.Client, *pgxpool.Pool) {
	t.Helper()
	dbURL := os.Getenv("TEST_DATABASE_URL")
	redisURL := os.Getenv("TEST_REDIS_URL")
	if dbURL == "" || redisURL == "" {
		t.Skip("integration test: set TEST_DATABASE_URL and TEST_REDIS_URL to run")
	}
	ctx := context.Background()

	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		t.Fatalf("connect test postgres: %v", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		t.Fatalf("ping test postgres: %v", err)
	}
	t.Cleanup(pool.Close)

	redisOpts, err := redis.ParseURL(redisURL)
	if err != nil {
		t.Fatalf("parse test redis url: %v", err)
	}
	rdb := redis.NewClient(redisOpts)
	if err := rdb.Ping(ctx).Err(); err != nil {
		rdb.Close()
		t.Fatalf("ping test redis: %v", err)
	}
	t.Cleanup(func() { _ = rdb.Close() })

	return NewPGStore(pool), NewRedisSessions(rdb), rdb, pool
}

func integrationRequest(t *testing.T, client *http.Client, method, url string, body any, cookie *http.Cookie) *http.Response {
	t.Helper()
	var reader *bytes.Reader
	if body == nil {
		reader = bytes.NewReader(nil)
	} else {
		encoded, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal body: %v", err)
		}
		reader = bytes.NewReader(encoded)
	}
	req, err := http.NewRequest(method, url, reader)
	if err != nil {
		t.Fatalf("build request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if cookie != nil {
		req.AddCookie(cookie)
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, url, err)
	}
	return resp
}

func integrationCookie(t *testing.T, resp *http.Response) *http.Cookie {
	t.Helper()
	for _, cookie := range resp.Cookies() {
		if cookie.Name == defaultSessionCookieName {
			return cookie
		}
	}
	t.Fatalf("no %s cookie in response", defaultSessionCookieName)
	return nil
}

func TestIntegrationAuthFlow(t *testing.T) {
	store, sessions, rdb, pool := integrationEnv(t)
	ctx := context.Background()
	h := NewHandler(store, sessions, store, Options{CookieSecure: true, SessionTTL: time.Hour})
	srv := httptest.NewServer(h.Routes())
	defer srv.Close()
	client := srv.Client()

	email := fmt.Sprintf("itest-auth-%d@example.com", time.Now().UnixNano())
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM users WHERE email = $1`, email)
	})
	password := "integration-horse-9"

	resp := integrationRequest(t, client, http.MethodPost, srv.URL+"/register", map[string]string{
		"email":        email,
		"password":     password,
		"display_name": "Integration Test",
	}, nil)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("register status = %d, want 201", resp.StatusCode)
	}
	registerCookie := integrationCookie(t, resp)
	_ = resp.Body.Close()

	userID, err := sessions.Get(ctx, registerCookie.Value)
	if err != nil {
		t.Fatalf("session not stored in redis: %v", err)
	}
	if ttl, err := rdb.TTL(ctx, sessionKeyPrefix+registerCookie.Value).Result(); err != nil || ttl <= 0 {
		t.Fatalf("session ttl = %v, err = %v, want positive", ttl, err)
	}

	// CITEXT makes the duplicate check case-insensitive at the database.
	resp = integrationRequest(t, client, http.MethodPost, srv.URL+"/register", map[string]string{
		"email":        strings.ToUpper(email),
		"password":     password,
		"display_name": "Duplicate",
	}, nil)
	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("duplicate register status = %d, want 409", resp.StatusCode)
	}
	_ = resp.Body.Close()

	resp = integrationRequest(t, client, http.MethodPost, srv.URL+"/login", map[string]string{
		"email":    email,
		"password": "wrong-password-9",
	}, nil)
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("wrong password status = %d, want 401", resp.StatusCode)
	}
	_ = resp.Body.Close()

	resp = integrationRequest(t, client, http.MethodPost, srv.URL+"/login", map[string]string{
		"email":    email,
		"password": password,
	}, registerCookie)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("login status = %d, want 200", resp.StatusCode)
	}
	loginCookie := integrationCookie(t, resp)
	_ = resp.Body.Close()
	if loginCookie.Value == registerCookie.Value {
		t.Fatal("login did not rotate the session id")
	}
	if _, err := sessions.Get(ctx, registerCookie.Value); err == nil {
		t.Fatal("pre-login session still exists after rotation")
	}

	resp = integrationRequest(t, client, http.MethodGet, srv.URL+"/me", nil, loginCookie)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("me status = %d, want 200", resp.StatusCode)
	}
	var me struct {
		Data struct {
			ID         string     `json:"id"`
			Email      string     `json:"email"`
			TokenUsage TokenUsage `json:"token_usage"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&me); err != nil {
		t.Fatalf("decode me: %v", err)
	}
	_ = resp.Body.Close()
	if me.Data.ID != userID || me.Data.Email != email {
		t.Fatalf("me = %+v, want id %s and email %s", me.Data, userID, email)
	}
	if me.Data.TokenUsage.TotalTokens != 0 {
		t.Fatalf("token_usage = %+v, want zeros for a new user", me.Data.TokenUsage)
	}

	var workspaceID string
	if err := pool.QueryRow(ctx,
		`INSERT INTO workspaces (owner_id, title) VALUES ($1::uuid, 'integration auth') RETURNING id::text`,
		userID).Scan(&workspaceID); err != nil {
		t.Fatalf("insert workspace: %v", err)
	}
	if _, err := pool.Exec(ctx,
		`INSERT INTO agent_runs (workspace_id, user_id, agent_type, token_usage)
		 VALUES ($1::uuid, $2::uuid, 'literature', '{"prompt_tokens":120,"completion_tokens":30}'::jsonb)`,
		workspaceID, userID); err != nil {
		t.Fatalf("insert agent run: %v", err)
	}

	resp = integrationRequest(t, client, http.MethodGet, srv.URL+"/me", nil, loginCookie)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("me with usage status = %d, want 200", resp.StatusCode)
	}
	if err := json.NewDecoder(resp.Body).Decode(&me); err != nil {
		t.Fatalf("decode me with usage: %v", err)
	}
	_ = resp.Body.Close()
	if me.Data.TokenUsage.TotalTokens != 150 || me.Data.TokenUsage.PromptTokens != 120 || me.Data.TokenUsage.CompletionTokens != 30 {
		t.Fatalf("token_usage = %+v, want 120 prompt + 30 completion", me.Data.TokenUsage)
	}

	resp = integrationRequest(t, client, http.MethodPost, srv.URL+"/logout", nil, loginCookie)
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("logout status = %d, want 204", resp.StatusCode)
	}
	_ = resp.Body.Close()
	if _, err := sessions.Get(ctx, loginCookie.Value); err == nil {
		t.Fatal("session still exists after logout")
	}

	resp = integrationRequest(t, client, http.MethodGet, srv.URL+"/me", nil, loginCookie)
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("me after logout status = %d, want 401", resp.StatusCode)
	}
	_ = resp.Body.Close()
}

func TestIntegrationSessionExpiryReturnsUnauthorized(t *testing.T) {
	store, sessions, rdb, pool := integrationEnv(t)
	ctx := context.Background()
	h := NewHandler(store, sessions, store, Options{CookieSecure: true, SessionTTL: time.Hour})
	srv := httptest.NewServer(h.Routes())
	defer srv.Close()
	client := srv.Client()

	email := fmt.Sprintf("itest-expiry-%d@example.com", time.Now().UnixNano())
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM users WHERE email = $1`, email)
	})
	password := "integration-horse-9"

	resp := integrationRequest(t, client, http.MethodPost, srv.URL+"/register", map[string]string{
		"email":        email,
		"password":     password,
		"display_name": "Expiry Test",
	}, nil)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("register status = %d, want 201", resp.StatusCode)
	}
	cookie := integrationCookie(t, resp)
	_ = resp.Body.Close()

	if err := rdb.PExpire(ctx, sessionKeyPrefix+cookie.Value, time.Millisecond).Err(); err != nil {
		t.Fatalf("expire session key: %v", err)
	}
	deadline := time.Now().Add(2 * time.Second)
	for {
		if _, err := sessions.Get(ctx, cookie.Value); errors.Is(err, ErrSessionNotFound) {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("session did not expire")
		}
		time.Sleep(25 * time.Millisecond)
	}

	resp = integrationRequest(t, client, http.MethodGet, srv.URL+"/me", nil, cookie)
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("me with expired session status = %d, want 401", resp.StatusCode)
	}
	_ = resp.Body.Close()

	resp = integrationRequest(t, client, http.MethodPost, srv.URL+"/login", map[string]string{
		"email":    email,
		"password": password,
	}, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("login after expiry status = %d, want 200", resp.StatusCode)
	}
	freshCookie := integrationCookie(t, resp)
	_ = resp.Body.Close()
	if freshCookie.Value == cookie.Value {
		t.Fatal("login after expiry reused the expired session id")
	}

	resp = integrationRequest(t, client, http.MethodGet, srv.URL+"/me", nil, freshCookie)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("me with fresh session status = %d, want 200", resp.StatusCode)
	}
	_ = resp.Body.Close()
}
