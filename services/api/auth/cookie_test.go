package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func responseCookie(t *testing.T, rec *httptest.ResponseRecorder, name string) *http.Cookie {
	t.Helper()
	for _, cookie := range rec.Result().Cookies() {
		if cookie.Name == name {
			return cookie
		}
	}
	return nil
}

func assertSessionCookie(t *testing.T, cookie *http.Cookie, secure bool, ttl time.Duration) {
	t.Helper()
	if cookie == nil {
		t.Fatal("session cookie is missing")
	}
	if cookie.Value == "" {
		t.Fatal("session cookie value is empty")
	}
	if cookie.Path != "/" {
		t.Fatalf("cookie Path = %q, want /", cookie.Path)
	}
	if !cookie.HttpOnly {
		t.Fatal("session cookie is not HttpOnly")
	}
	if cookie.Secure != secure {
		t.Fatalf("cookie Secure = %v, want %v", cookie.Secure, secure)
	}
	if cookie.SameSite != http.SameSiteLaxMode {
		t.Fatalf("cookie SameSite = %v, want Lax", cookie.SameSite)
	}
	wantMaxAge := int(ttl / time.Second)
	if cookie.MaxAge != wantMaxAge {
		t.Fatalf("cookie MaxAge = %d, want %d", cookie.MaxAge, wantMaxAge)
	}
	if cookie.Expires.IsZero() {
		t.Fatal("cookie Expires is zero")
	}
	delta := time.Until(cookie.Expires)
	if delta < ttl-time.Minute || delta > ttl+time.Minute {
		t.Fatalf("cookie Expires is %v away, want about %v", delta, ttl)
	}
}

func TestSessionCookieFlagsOnRegisterAndLogin(t *testing.T) {
	s := newTestServer(t)
	const ttl = time.Hour

	rec := s.do(t, http.MethodPost, "/register", validRegisterBody("student@example.com"), nil)
	if rec.Code != http.StatusCreated {
		t.Fatalf("register status = %d, body = %s", rec.Code, rec.Body.String())
	}
	registerCookie := assertCookieReturn(t, rec)
	assertSessionCookie(t, registerCookie, true, ttl)

	rec = s.do(t, http.MethodPost, "/login", map[string]string{
		"email":    "student@example.com",
		"password": "correct-horse-9",
	}, registerCookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("login status = %d, body = %s", rec.Code, rec.Body.String())
	}
	loginCookie := assertCookieReturn(t, rec)
	assertSessionCookie(t, loginCookie, true, ttl)
	if loginCookie.Value == registerCookie.Value {
		t.Fatal("login did not rotate the session cookie")
	}
}

func assertCookieReturn(t *testing.T, rec *httptest.ResponseRecorder) *http.Cookie {
	t.Helper()
	cookie := responseCookie(t, rec, defaultSessionCookieName)
	if cookie == nil {
		t.Fatalf("no %s cookie in response", defaultSessionCookieName)
	}
	return cookie
}

func TestSessionCookieSecureFalseForLocalHTTP(t *testing.T) {
	users := newFakeUsers()
	sessions := newFakeSessions()
	usage := &fakeUsage{usage: TokenUsage{Date: "2026-12-05"}}
	handler := NewHandler(users, sessions, usage, Options{CookieSecure: false, SessionTTL: time.Hour})
	s := &testServer{handler: handler.Routes(), users: users, sessions: sessions, usage: usage}

	rec := s.do(t, http.MethodPost, "/register", validRegisterBody("local@example.com"), nil)
	if rec.Code != http.StatusCreated {
		t.Fatalf("register status = %d, body = %s", rec.Code, rec.Body.String())
	}
	assertSessionCookie(t, assertCookieReturn(t, rec), false, time.Hour)
}

func TestLogoutClearsSessionCookie(t *testing.T) {
	s := newTestServer(t)
	session := s.register(t, "student@example.com")

	rec := s.do(t, http.MethodPost, "/logout", nil, session)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("logout status = %d, body = %s", rec.Code, rec.Body.String())
	}
	cookie := assertCookieReturn(t, rec)
	if cookie.Value != "" {
		t.Fatalf("cleared cookie value = %q, want empty", cookie.Value)
	}
	if cookie.MaxAge >= 0 {
		t.Fatalf("cleared cookie MaxAge = %d, want negative", cookie.MaxAge)
	}
	if !cookie.Expires.Before(time.Now()) {
		t.Fatalf("cleared cookie Expires = %v, want in the past", cookie.Expires)
	}
	if cookie.Path != "/" || !cookie.HttpOnly || !cookie.Secure || cookie.SameSite != http.SameSiteLaxMode {
		t.Fatalf("cleared cookie attributes = %+v, want same secure session attributes", cookie)
	}
}

func TestLogoutWithoutSessionStillClearsCookie(t *testing.T) {
	s := newTestServer(t)
	rec := s.do(t, http.MethodPost, "/logout", nil, nil)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("logout status = %d, want 204", rec.Code)
	}
	cookie := assertCookieReturn(t, rec)
	if cookie.Value != "" || cookie.MaxAge >= 0 {
		t.Fatalf("cleared cookie = %+v, want empty value and negative MaxAge", cookie)
	}
}

func TestFailedAuthenticationSetsNoCookie(t *testing.T) {
	s := newTestServer(t)
	s.register(t, "student@example.com")

	rec := s.do(t, http.MethodPost, "/login", map[string]string{
		"email":    "student@example.com",
		"password": "wrong-password-9",
	}, nil)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("wrong password status = %d, want 401", rec.Code)
	}
	if cookie := responseCookie(t, rec, defaultSessionCookieName); cookie != nil {
		t.Fatalf("failed login set a session cookie: %+v", cookie)
	}

	rec = s.do(t, http.MethodPost, "/register", validRegisterBody("student@example.com"), nil)
	if rec.Code != http.StatusConflict {
		t.Fatalf("duplicate register status = %d, want 409", rec.Code)
	}
	if cookie := responseCookie(t, rec, defaultSessionCookieName); cookie != nil {
		t.Fatalf("duplicate register set a session cookie: %+v", cookie)
	}
}

func TestCustomSessionCookieName(t *testing.T) {
	users := newFakeUsers()
	sessions := newFakeSessions()
	usage := &fakeUsage{usage: TokenUsage{Date: "2026-12-05"}}
	const customName = "custom_session"
	handler := NewHandler(users, sessions, usage, Options{
		CookieName:   customName,
		CookieSecure: true,
		SessionTTL:   time.Hour,
	})
	s := &testServer{handler: handler.Routes(), users: users, sessions: sessions, usage: usage}

	rec := s.do(t, http.MethodPost, "/register", validRegisterBody("custom@example.com"), nil)
	if rec.Code != http.StatusCreated {
		t.Fatalf("register status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if cookie := responseCookie(t, rec, customName); cookie == nil {
		t.Fatalf("no %s cookie in response", customName)
	}
	if cookie := responseCookie(t, rec, defaultSessionCookieName); cookie != nil {
		t.Fatalf("default cookie was set when CookieName=%q", customName)
	}
}
