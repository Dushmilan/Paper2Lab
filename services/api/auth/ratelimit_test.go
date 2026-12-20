package auth

import (
	"net/http/httptest"
	"testing"
	"time"
)

func TestRateLimiterFixedWindow(t *testing.T) {
	now := time.Unix(1000, 0)
	l := newRateLimiter(2, time.Minute, func() time.Time { return now })

	for i := 0; i < 2; i++ {
		allowed, retryAfter := l.allow("key")
		if !allowed || retryAfter != 0 {
			t.Fatalf("attempt %d: allowed = %v, retryAfter = %v, want allowed", i+1, allowed, retryAfter)
		}
	}
	allowed, retryAfter := l.allow("key")
	if allowed {
		t.Fatal("third attempt was allowed within the window")
	}
	if retryAfter != time.Minute {
		t.Fatalf("retryAfter = %v, want %v", retryAfter, time.Minute)
	}

	now = now.Add(30 * time.Second)
	if allowed, _ := l.allow("key"); allowed {
		t.Fatal("attempt was allowed before the window elapsed")
	}

	now = now.Add(30 * time.Second)
	if allowed, _ := l.allow("key"); !allowed {
		t.Fatal("attempt was denied after the window elapsed")
	}
}

func TestRateLimiterBoundsEntries(t *testing.T) {
	now := time.Unix(1000, 0)
	l := newRateLimiter(1, time.Minute, func() time.Time { return now })
	l.maxEntries = 2

	if allowed, _ := l.allow("a"); !allowed {
		t.Fatal("initial key a was denied")
	}
	if allowed, _ := l.allow("b"); !allowed {
		t.Fatal("initial key b was denied")
	}
	now = now.Add(10 * time.Second)
	if allowed, _ := l.allow("c"); !allowed {
		t.Fatal("new key c was denied at capacity")
	}
	if len(l.entries) != 2 {
		t.Fatalf("entries = %d, want bounded at 2", len(l.entries))
	}
	if _, ok := l.entries["a"]; ok {
		t.Fatal("oldest entry a was not evicted")
	}
}

func TestClientIP(t *testing.T) {
	cases := map[string]string{
		"192.0.2.1:1234":    "192.0.2.1",
		"[2001:db8::1]:443": "2001:db8::1",
		"192.0.2.2":         "192.0.2.2",
		"":                  "unknown",
		"  10.0.0.1:8080  ": "10.0.0.1",
	}
	for remote, want := range cases {
		req := httptest.NewRequest("GET", "/", nil)
		req.RemoteAddr = remote
		if got := clientIP(req); got != want {
			t.Errorf("clientIP(%q) = %q, want %q", remote, got, want)
		}
	}
}
