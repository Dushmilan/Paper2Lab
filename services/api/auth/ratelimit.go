package auth

import (
	"math"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	// DefaultMaxConcurrentHashes bounds how many Argon2id operations can run
	// at once. Each hash uses 64 MiB, so four concurrent operations cap the
	// password-hashing memory at roughly 256 MiB.
	DefaultMaxConcurrentHashes = 4

	maxRateLimiterEntries = 10000
)

var (
	// DefaultIPRateLimit caps register/login attempts from one client address.
	DefaultIPRateLimit = RateLimit{Limit: 20, Window: time.Minute}
	// DefaultEmailRateLimit caps register/login attempts targeting one email.
	DefaultEmailRateLimit = RateLimit{Limit: 10, Window: 15 * time.Minute}
)

// RateLimit is a fixed-window request budget.
type RateLimit struct {
	Limit  int
	Window time.Duration
}

func (r RateLimit) normalized(fallback RateLimit) RateLimit {
	if r.Limit <= 0 {
		r.Limit = fallback.Limit
	}
	if r.Window <= 0 {
		r.Window = fallback.Window
	}
	return r
}

type rateWindow struct {
	start time.Time
	count int
}

// rateLimiter is an in-memory, mutex-protected fixed-window limiter. The
// entry map is bounded so rotating random keys cannot grow memory forever.
type rateLimiter struct {
	mu         sync.Mutex
	limit      int
	window     time.Duration
	now        func() time.Time
	entries    map[string]*rateWindow
	maxEntries int
}

func newRateLimiter(limit int, window time.Duration, now func() time.Time) *rateLimiter {
	if now == nil {
		now = time.Now
	}
	return &rateLimiter{
		limit:      limit,
		window:     window,
		now:        now,
		entries:    make(map[string]*rateWindow),
		maxEntries: maxRateLimiterEntries,
	}
}

// allow records an attempt for key and reports whether it is within budget.
// When denied, retryAfter is the remaining time in the current window.
func (l *rateLimiter) allow(key string) (allowed bool, retryAfter time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	w, ok := l.entries[key]
	if ok && now.Sub(w.start) >= l.window {
		w.start = now
		w.count = 0
	}
	if !ok {
		if len(l.entries) >= l.maxEntries {
			l.evictExpiredLocked(now)
		}
		if len(l.entries) >= l.maxEntries {
			l.evictOldestLocked()
		}
		w = &rateWindow{start: now}
		l.entries[key] = w
	}
	if w.count >= l.limit {
		retryAfter = w.start.Add(l.window).Sub(now)
		if retryAfter < 0 {
			retryAfter = 0
		}
		return false, retryAfter
	}
	w.count++
	return true, 0
}

func (l *rateLimiter) evictExpiredLocked(now time.Time) {
	for key, w := range l.entries {
		if now.Sub(w.start) >= l.window {
			delete(l.entries, key)
		}
	}
}

func (l *rateLimiter) evictOldestLocked() {
	var oldestKey string
	var oldest time.Time
	first := true
	for key, w := range l.entries {
		if first || w.start.Before(oldest) {
			oldestKey = key
			oldest = w.start
			first = false
		}
	}
	if !first {
		delete(l.entries, oldestKey)
	}
}

func clientIP(r *http.Request) string {
	addr := strings.TrimSpace(r.RemoteAddr)
	if host, _, err := net.SplitHostPort(addr); err == nil && host != "" {
		return host
	}
	if addr != "" {
		return addr
	}
	return "unknown"
}

func allowRateLimit(w http.ResponseWriter, l *rateLimiter, key string) bool {
	allowed, retryAfter := l.allow(key)
	if allowed {
		return true
	}
	writeRateLimited(w, retryAfter, "too many authentication attempts; try again later")
	return false
}

func writeRateLimited(w http.ResponseWriter, retryAfter time.Duration, message string) {
	seconds := int(math.Ceil(retryAfter.Seconds()))
	if seconds < 1 {
		seconds = 1
	}
	w.Header().Set("Retry-After", strconv.Itoa(seconds))
	writeError(w, http.StatusTooManyRequests, "rate_limited", message, nil)
}
