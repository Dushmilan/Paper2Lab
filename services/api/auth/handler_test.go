package auth

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

type fakeUsers struct {
	mu        sync.Mutex
	byID      map[string]User
	byEmail   map[string]string
	err       error
	deleteErr error
}

func newFakeUsers() *fakeUsers {
	return &fakeUsers{byID: map[string]User{}, byEmail: map[string]string{}}
}

func (f *fakeUsers) Create(_ context.Context, email, passwordHash, displayName string) (User, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return User{}, f.err
	}
	key := strings.ToLower(email)
	if _, exists := f.byEmail[key]; exists {
		return User{}, ErrEmailTaken
	}
	user := User{
		ID:           fmt.Sprintf("00000000-0000-0000-0000-%012d", len(f.byID)+1),
		Email:        email,
		PasswordHash: passwordHash,
		DisplayName:  displayName,
	}
	f.byID[user.ID] = user
	f.byEmail[key] = user.ID
	return user, nil
}

func (f *fakeUsers) ByEmail(_ context.Context, email string) (User, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return User{}, f.err
	}
	id, ok := f.byEmail[strings.ToLower(email)]
	if !ok {
		return User{}, ErrUserNotFound
	}
	return f.byID[id], nil
}

func (f *fakeUsers) ByID(_ context.Context, id string) (User, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return User{}, f.err
	}
	user, ok := f.byID[id]
	if !ok {
		return User{}, ErrUserNotFound
	}
	return user, nil
}

func (f *fakeUsers) Delete(_ context.Context, id string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.deleteErr != nil {
		return f.deleteErr
	}
	user, ok := f.byID[id]
	if !ok {
		return nil
	}
	delete(f.byID, id)
	delete(f.byEmail, strings.ToLower(user.Email))
	return nil
}

type fakeSessions struct {
	mu        sync.Mutex
	data      map[string]string
	creates   int
	createErr error
	getErr    error
	deleteErr error
}

func newFakeSessions() *fakeSessions {
	return &fakeSessions{data: map[string]string{}}
}

func (f *fakeSessions) Create(_ context.Context, userID string, _ time.Duration) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.createErr != nil {
		return "", f.createErr
	}
	f.creates++
	id := fmt.Sprintf("session-%d", f.creates)
	f.data[id] = userID
	return id, nil
}

func (f *fakeSessions) Get(_ context.Context, id string) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.getErr != nil {
		return "", f.getErr
	}
	userID, ok := f.data[id]
	if !ok {
		return "", ErrSessionNotFound
	}
	return userID, nil
}

func (f *fakeSessions) Delete(_ context.Context, id string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.deleteErr != nil {
		return f.deleteErr
	}
	delete(f.data, id)
	return nil
}

func (f *fakeSessions) has(id string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	_, ok := f.data[id]
	return ok
}

type fakeUsage struct {
	usage TokenUsage
	err   error
}

func (f *fakeUsage) DailyTokens(_ context.Context, _ string) (TokenUsage, error) {
	if f.err != nil {
		return TokenUsage{}, f.err
	}
	return f.usage, nil
}

type testServer struct {
	handler     http.Handler
	authHandler *Handler
	users       *fakeUsers
	sessions    *fakeSessions
	usage       *fakeUsage
}

func newTestServer(t *testing.T) *testServer {
	t.Helper()
	return newTestServerWithOptions(t, Options{
		CookieSecure: true,
		SessionTTL:   time.Hour,
	})
}

func newTestServerWithOptions(t *testing.T, opts Options) *testServer {
	t.Helper()
	users := newFakeUsers()
	sessions := newFakeSessions()
	usage := &fakeUsage{usage: TokenUsage{Date: "2026-12-05"}}
	if opts.SessionTTL <= 0 {
		opts.SessionTTL = time.Hour
	}
	handler := NewHandler(users, sessions, usage, opts)
	return &testServer{
		handler:     handler.Routes(),
		authHandler: handler,
		users:       users,
		sessions:    sessions,
		usage:       usage,
	}
}

func (s *testServer) do(t *testing.T, method, path string, body any, cookie *http.Cookie) *httptest.ResponseRecorder {
	t.Helper()
	var reader *bytes.Reader
	if body == nil {
		reader = bytes.NewReader(nil)
	} else if raw, ok := body.(string); ok {
		reader = bytes.NewReader([]byte(raw))
	} else {
		encoded, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal request body: %v", err)
		}
		reader = bytes.NewReader(encoded)
	}
	req := httptest.NewRequest(method, path, reader)
	req.Header.Set("Content-Type", "application/json")
	if cookie != nil {
		req.AddCookie(cookie)
	}
	rec := httptest.NewRecorder()
	s.handler.ServeHTTP(rec, req)
	return rec
}

type response struct {
	Data  json.RawMessage `json:"data"`
	Error struct {
		Code    string            `json:"code"`
		Message string            `json:"message"`
		Details map[string]string `json:"details"`
	} `json:"error"`
}

func decodeResponse(t *testing.T, rec *httptest.ResponseRecorder) response {
	t.Helper()
	var resp response
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response %q: %v", rec.Body.String(), err)
	}
	return resp
}

func sessionCookie(t *testing.T, rec *httptest.ResponseRecorder) *http.Cookie {
	t.Helper()
	for _, cookie := range rec.Result().Cookies() {
		if cookie.Name == defaultSessionCookieName {
			return cookie
		}
	}
	t.Fatalf("no %s cookie in response headers %v", defaultSessionCookieName, rec.Result().Header)
	return nil
}

func validRegisterBody(email string) map[string]string {
	return map[string]string{
		"email":        email,
		"password":     "correct-horse-9",
		"display_name": "Ada Lovelace",
	}
}

func (s *testServer) register(t *testing.T, email string) *http.Cookie {
	t.Helper()
	rec := s.do(t, http.MethodPost, "/register", validRegisterBody(email), nil)
	if rec.Code != http.StatusCreated {
		t.Fatalf("register status = %d, body = %s", rec.Code, rec.Body.String())
	}
	return sessionCookie(t, rec)
}

func TestRegisterCreatesUserAndSession(t *testing.T) {
	s := newTestServer(t)
	rec := s.do(t, http.MethodPost, "/register", map[string]string{
		"email":        "  Student@Example.COM ",
		"password":     "correct-horse-9",
		"display_name": "  Grace Hopper  ",
	}, nil)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201, body = %s", rec.Code, rec.Body.String())
	}
	resp := decodeResponse(t, rec)
	var data struct {
		ID          string `json:"id"`
		Email       string `json:"email"`
		DisplayName string `json:"display_name"`
	}
	if err := json.Unmarshal(resp.Data, &data); err != nil {
		t.Fatalf("decode data: %v", err)
	}
	if data.Email != "student@example.com" {
		t.Fatalf("email = %q, want normalized lowercase", data.Email)
	}
	if data.DisplayName != "Grace Hopper" {
		t.Fatalf("display_name = %q, want trimmed", data.DisplayName)
	}
	if data.ID == "" {
		t.Fatal("id is empty")
	}

	cookie := sessionCookie(t, rec)
	if !cookie.HttpOnly {
		t.Fatal("session cookie is not HttpOnly")
	}
	if !cookie.Secure {
		t.Fatal("session cookie is not Secure when Options.CookieSecure is true")
	}
	if cookie.SameSite != http.SameSiteLaxMode {
		t.Fatalf("SameSite = %v, want Lax", cookie.SameSite)
	}
	if cookie.MaxAge <= 0 {
		t.Fatalf("MaxAge = %d, want positive", cookie.MaxAge)
	}
	if !s.sessions.has(cookie.Value) {
		t.Fatal("session was not stored")
	}
	stored, err := s.users.ByEmail(context.Background(), "student@example.com")
	if err != nil {
		t.Fatalf("load stored user: %v", err)
	}
	if stored.PasswordHash == "correct-horse-9" {
		t.Fatal("password was stored in plaintext")
	}
	if !VerifyPassword("correct-horse-9", stored.PasswordHash) {
		t.Fatal("stored hash does not verify the password")
	}
}

func TestRegisterDuplicateEmailIsConflict(t *testing.T) {
	s := newTestServer(t)
	s.register(t, "student@example.com")
	rec := s.do(t, http.MethodPost, "/register", validRegisterBody("STUDENT@example.com"), nil)
	if rec.Code != http.StatusConflict {
		t.Fatalf("status = %d, want 409, body = %s", rec.Code, rec.Body.String())
	}
	if got := decodeResponse(t, rec).Error.Code; got != "email_taken" {
		t.Fatalf("error code = %q, want email_taken", got)
	}
}

func TestRegisterValidation(t *testing.T) {
	s := newTestServer(t)
	cases := []struct {
		name string
		body any
	}{
		{"short password", map[string]string{"email": "a@example.com", "password": "short1", "display_name": "A"}},
		{"password without digit", map[string]string{"email": "b@example.com", "password": "onlylettershere", "display_name": "B"}},
		{"password without letter", map[string]string{"email": "c@example.com", "password": "123456789012", "display_name": "C"}},
		{"invalid email", map[string]string{"email": "not-an-email", "password": "correct-horse-9", "display_name": "D"}},
		{"missing display name", map[string]string{"email": "e@example.com", "password": "correct-horse-9", "display_name": "  "}},
		{"unknown field", `{"email":"f@example.com","password":"correct-horse-9","display_name":"F","role":"admin"}`},
		{"malformed json", `{"email":`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := s.do(t, http.MethodPost, "/register", tc.body, nil)
			if rec.Code != http.StatusUnprocessableEntity {
				t.Fatalf("status = %d, want 422, body = %s", rec.Code, rec.Body.String())
			}
			if got := decodeResponse(t, rec).Error.Code; got != "validation_error" {
				t.Fatalf("error code = %q, want validation_error", got)
			}
		})
	}
}

func TestRegisterValidationDetailsNameTheField(t *testing.T) {
	s := newTestServer(t)
	rec := s.do(t, http.MethodPost, "/register", validRegisterBody("a@example.com"), nil)
	if rec.Code != http.StatusCreated {
		t.Fatalf("setup register failed: %d", rec.Code)
	}
	body := map[string]string{"email": "bad", "password": "correct-horse-9", "display_name": "A"}
	rec = s.do(t, http.MethodPost, "/register", body, nil)
	if _, ok := decodeResponse(t, rec).Error.Details["email"]; !ok {
		t.Fatalf("details = %v, want an email entry", decodeResponse(t, rec).Error.Details)
	}
}

func TestLoginRotatesSession(t *testing.T) {
	s := newTestServer(t)
	first := s.register(t, "student@example.com")

	rec := s.do(t, http.MethodPost, "/login", map[string]string{
		"email":    "Student@Example.com",
		"password": "correct-horse-9",
	}, first)
	if rec.Code != http.StatusOK {
		t.Fatalf("login status = %d, body = %s", rec.Code, rec.Body.String())
	}
	second := sessionCookie(t, rec)
	if second.Value == first.Value {
		t.Fatal("login reused the pre-authentication session id")
	}
	if s.sessions.has(first.Value) {
		t.Fatal("old session id still exists after login")
	}
	if !s.sessions.has(second.Value) {
		t.Fatal("new session id was not stored")
	}
}

func TestLoginWrongPasswordIsUnauthorized(t *testing.T) {
	s := newTestServer(t)
	s.register(t, "student@example.com")
	rec := s.do(t, http.MethodPost, "/login", map[string]string{
		"email":    "student@example.com",
		"password": "wrong-password-9",
	}, nil)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401, body = %s", rec.Code, rec.Body.String())
	}
	if got := decodeResponse(t, rec).Error.Code; got != "invalid_credentials" {
		t.Fatalf("error code = %q, want invalid_credentials", got)
	}
}

func TestLoginUnknownEmailIsUnauthorized(t *testing.T) {
	s := newTestServer(t)
	rec := s.do(t, http.MethodPost, "/login", map[string]string{
		"email":    "nobody@example.com",
		"password": "correct-horse-9",
	}, nil)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401, body = %s", rec.Code, rec.Body.String())
	}
	if got := decodeResponse(t, rec).Error.Code; got != "invalid_credentials" {
		t.Fatalf("error code = %q, want invalid_credentials", got)
	}
}

func TestLoginValidation(t *testing.T) {
	s := newTestServer(t)
	for _, body := range []map[string]string{
		{"email": "", "password": ""},
		{"email": "bad", "password": "correct-horse-9"},
		{"email": "a@example.com", "password": ""},
	} {
		rec := s.do(t, http.MethodPost, "/login", body, nil)
		if rec.Code != http.StatusUnprocessableEntity {
			t.Fatalf("body %v: status = %d, want 422", body, rec.Code)
		}
	}
}

func TestMeRequiresAuthentication(t *testing.T) {
	s := newTestServer(t)
	if rec := s.do(t, http.MethodGet, "/me", nil, nil); rec.Code != http.StatusUnauthorized {
		t.Fatalf("no cookie: status = %d, want 401", rec.Code)
	}
	bogus := &http.Cookie{Name: defaultSessionCookieName, Value: "not-a-session"}
	if rec := s.do(t, http.MethodGet, "/me", nil, bogus); rec.Code != http.StatusUnauthorized {
		t.Fatalf("bogus cookie: status = %d, want 401", rec.Code)
	}
}

func TestMeReturnsUserAndTokenUsage(t *testing.T) {
	s := newTestServer(t)
	cookie := s.register(t, "student@example.com")
	s.usage.usage = TokenUsage{Date: "2026-12-05", PromptTokens: 120, CompletionTokens: 30, TotalTokens: 150}

	rec := s.do(t, http.MethodGet, "/me", nil, cookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var data struct {
		Email      string     `json:"email"`
		TokenUsage TokenUsage `json:"token_usage"`
	}
	if err := json.Unmarshal(decodeResponse(t, rec).Data, &data); err != nil {
		t.Fatalf("decode data: %v", err)
	}
	if data.Email != "student@example.com" {
		t.Fatalf("email = %q", data.Email)
	}
	if data.TokenUsage.TotalTokens != 150 || data.TokenUsage.Date != "2026-12-05" {
		t.Fatalf("token_usage = %+v, want 150 tokens on 2026-12-05", data.TokenUsage)
	}
}

func TestLogoutDestroysSession(t *testing.T) {
	s := newTestServer(t)
	cookie := s.register(t, "student@example.com")
	rec := s.do(t, http.MethodPost, "/logout", nil, cookie)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204, body = %s", rec.Code, rec.Body.String())
	}
	if s.sessions.has(cookie.Value) {
		t.Fatal("session still exists after logout")
	}
	cleared := sessionCookie(t, rec)
	if cleared.Value != "" || cleared.MaxAge >= 0 {
		t.Fatalf("clearing cookie = %+v, want empty value and negative MaxAge", cleared)
	}
	if rec := s.do(t, http.MethodGet, "/me", nil, cookie); rec.Code != http.StatusUnauthorized {
		t.Fatalf("me after logout: status = %d, want 401", rec.Code)
	}
}

func TestLogoutIsIdempotentWithoutSession(t *testing.T) {
	s := newTestServer(t)
	rec := s.do(t, http.MethodPost, "/logout", nil, nil)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", rec.Code)
	}
}

func TestRegisterReplacesExistingSession(t *testing.T) {
	s := newTestServer(t)
	first := s.register(t, "first@example.com")
	rec := s.do(t, http.MethodPost, "/register", validRegisterBody("second@example.com"), first)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	second := sessionCookie(t, rec)
	if s.sessions.has(first.Value) {
		t.Fatal("previous session survived a new registration")
	}
	if !s.sessions.has(second.Value) {
		t.Fatal("new session was not stored")
	}
}

func TestInternalErrorsAreNotLeaked(t *testing.T) {
	s := newTestServer(t)
	s.users.err = errors.New("database down")
	rec := s.do(t, http.MethodPost, "/register", validRegisterBody("student@example.com"), nil)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "database down") {
		t.Fatal("internal error text leaked to the client")
	}
}

func TestLogoutDeleteFailureDoesNotClearCookie(t *testing.T) {
	s := newTestServer(t)
	cookie := s.register(t, "student@example.com")
	s.sessions.deleteErr = errors.New("redis down")

	rec := s.do(t, http.MethodPost, "/logout", nil, cookie)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500, body = %s", rec.Code, rec.Body.String())
	}
	if len(rec.Result().Cookies()) != 0 {
		t.Fatal("logout returned a clearing cookie despite failing to delete the session")
	}
	if !s.sessions.has(cookie.Value) {
		t.Fatal("session was unexpectedly deleted on error path")
	}

	s.sessions.deleteErr = nil
	rec = s.do(t, http.MethodPost, "/logout", nil, cookie)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("retry status = %d, want 204", rec.Code)
	}
}

func TestRegisterRollsBackUserWhenSessionCreateFails(t *testing.T) {
	s := newTestServer(t)
	s.sessions.createErr = errors.New("redis down")
	body := validRegisterBody("student@example.com")

	rec := s.do(t, http.MethodPost, "/register", body, nil)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500, body = %s", rec.Code, rec.Body.String())
	}
	if len(rec.Result().Cookies()) != 0 {
		t.Fatal("register returned a cookie despite failing to create a session")
	}
	if _, err := s.users.ByEmail(context.Background(), "student@example.com"); !errors.Is(err, ErrUserNotFound) {
		t.Fatalf("orphan user remains after session failure: err = %v", err)
	}

	s.sessions.createErr = nil
	rec = s.do(t, http.MethodPost, "/register", body, nil)
	if rec.Code != http.StatusCreated {
		t.Fatalf("retry status = %d, want 201 after rollback, body = %s", rec.Code, rec.Body.String())
	}
}

func TestLoginRateLimitedByIP(t *testing.T) {
	s := newTestServerWithOptions(t, Options{
		CookieSecure:   true,
		SessionTTL:     time.Hour,
		IPRateLimit:    RateLimit{Limit: 1, Window: time.Minute},
		EmailRateLimit: RateLimit{Limit: 100, Window: time.Minute},
	})
	body := map[string]string{"email": "nobody@example.com", "password": "correct-horse-9"}

	if rec := s.do(t, http.MethodPost, "/login", body, nil); rec.Code != http.StatusUnauthorized {
		t.Fatalf("first login status = %d, want 401", rec.Code)
	}
	rec := s.do(t, http.MethodPost, "/login", body, nil)
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("second login status = %d, want 429, body = %s", rec.Code, rec.Body.String())
	}
	if got := decodeResponse(t, rec).Error.Code; got != "rate_limited" {
		t.Fatalf("error code = %q, want rate_limited", got)
	}
	if rec.Header().Get("Retry-After") == "" {
		t.Fatal("429 response is missing Retry-After")
	}
}

func TestRegisterRateLimitedByEmail(t *testing.T) {
	s := newTestServerWithOptions(t, Options{
		CookieSecure:   true,
		SessionTTL:     time.Hour,
		IPRateLimit:    RateLimit{Limit: 100, Window: time.Minute},
		EmailRateLimit: RateLimit{Limit: 1, Window: time.Minute},
	})
	body := validRegisterBody("student@example.com")
	if rec := s.do(t, http.MethodPost, "/register", body, nil); rec.Code != http.StatusCreated {
		t.Fatalf("first register status = %d, want 201", rec.Code)
	}
	rec := s.do(t, http.MethodPost, "/register", body, nil)
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("second register status = %d, want 429, body = %s", rec.Code, rec.Body.String())
	}
	if got := decodeResponse(t, rec).Error.Code; got != "rate_limited" {
		t.Fatalf("error code = %q, want rate_limited", got)
	}
	// A different email from the same IP still has budget.
	rec = s.do(t, http.MethodPost, "/register", validRegisterBody("other@example.com"), nil)
	if rec.Code != http.StatusCreated {
		t.Fatalf("other email register status = %d, want 201", rec.Code)
	}
}

func TestLoginRateLimitedByEmail(t *testing.T) {
	s := newTestServerWithOptions(t, Options{
		CookieSecure:   true,
		SessionTTL:     time.Hour,
		IPRateLimit:    RateLimit{Limit: 100, Window: time.Minute},
		EmailRateLimit: RateLimit{Limit: 2, Window: time.Minute},
	})
	s.register(t, "student@example.com")

	// First login attempt uses the second email budget slot.
	wrong := map[string]string{"email": "student@example.com", "password": "wrong-password-9"}
	if rec := s.do(t, http.MethodPost, "/login", wrong, nil); rec.Code != http.StatusUnauthorized {
		t.Fatalf("first login status = %d, want 401", rec.Code)
	}
	// Even correct credentials are throttled once the email budget is spent.
	rec := s.do(t, http.MethodPost, "/login", map[string]string{
		"email":    "student@example.com",
		"password": "correct-horse-9",
	}, nil)
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("limited login status = %d, want 429, body = %s", rec.Code, rec.Body.String())
	}
}

func TestPasswordWorkConcurrencyBound(t *testing.T) {
	s := newTestServerWithOptions(t, Options{
		CookieSecure:        true,
		SessionTTL:          time.Hour,
		MaxConcurrentHashes: 1,
		IPRateLimit:         RateLimit{Limit: 100, Window: time.Minute},
		EmailRateLimit:      RateLimit{Limit: 100, Window: time.Minute},
	})
	s.register(t, "student@example.com")

	s.authHandler.passwordSlots <- struct{}{} // occupy the only hash slot
	rec := s.do(t, http.MethodPost, "/login", map[string]string{
		"email":    "student@example.com",
		"password": "correct-horse-9",
	}, nil)
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("saturated login status = %d, want 429, body = %s", rec.Code, rec.Body.String())
	}
	if got := decodeResponse(t, rec).Error.Code; got != "rate_limited" {
		t.Fatalf("error code = %q, want rate_limited", got)
	}

	rec = s.do(t, http.MethodPost, "/register", validRegisterBody("second@example.com"), nil)
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("saturated register status = %d, want 429, body = %s", rec.Code, rec.Body.String())
	}
	if _, err := s.users.ByEmail(context.Background(), "second@example.com"); !errors.Is(err, ErrUserNotFound) {
		t.Fatalf("saturated register created a user: err = %v", err)
	}

	<-s.authHandler.passwordSlots
	rec = s.do(t, http.MethodPost, "/login", map[string]string{
		"email":    "student@example.com",
		"password": "correct-horse-9",
	}, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("login after slot release status = %d, want 200, body = %s", rec.Code, rec.Body.String())
	}
}
