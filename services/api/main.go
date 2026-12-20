package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"paper2lab/api/auth"
)

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

type deps struct {
	DatabaseURL  string
	Redis        *redis.Client
	Users        auth.UserStore
	Sessions     auth.SessionStore
	Usage        auth.UsageStore
	CookieSecure bool
	SessionTTL   time.Duration
}

func newRouter(d deps) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Recoverer)
	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	r.Get("/readyz", func(w http.ResponseWriter, req *http.Request) {
		ctx, cancel := context.WithTimeout(req.Context(), 2*time.Second)
		defer cancel()
		if d.DatabaseURL == "" || d.DatabaseURL == "skip" {
			writeJSON(w, http.StatusServiceUnavailable, map[string]any{"status": "not_ready", "db": false, "redis": false})
			return
		}
		conn, err := pgx.Connect(ctx, d.DatabaseURL)
		if err != nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]any{"status": "not_ready", "db": false, "redis": false})
			return
		}
		defer conn.Close(ctx)
		if err := conn.Ping(ctx); err != nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]any{"status": "not_ready", "db": false, "redis": false})
			return
		}
		if d.Redis == nil || d.Redis.Ping(ctx).Err() != nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]any{"status": "not_ready", "db": true, "redis": false})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"status": "ready", "db": true, "redis": true})
	})

	authHandler := auth.NewHandler(d.Users, d.Sessions, d.Usage, auth.Options{
		CookieSecure: d.CookieSecure,
		SessionTTL:   d.SessionTTL,
	})
	r.Mount("/api/v1/auth", authHandler.Routes())
	return r
}

// bootCheck refuses placeholder secrets and short session secrets before
// the server starts. DATABASE_URL embeds POSTGRES_PASSWORD, so scanning it
// for CHANGEME covers the postgres password transitively.
func bootCheck(sessionSecret, databaseURL string) error {
	for name, v := range map[string]string{
		"SESSION_SECRET": sessionSecret,
		"DATABASE_URL":   databaseURL,
	} {
		if strings.Contains(v, "CHANGEME") {
			return fmt.Errorf("refusing to boot: %s still holds a CHANGEME_* placeholder; copy infrastructure/.env.example to .env and set real values", name)
		}
	}
	if len(sessionSecret) < 32 {
		return fmt.Errorf("refusing to boot: SESSION_SECRET must be at least 32 bytes")
	}
	return nil
}

func envBool(key string, fallback bool) bool {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	parsed, err := strconv.ParseBool(v)
	if err != nil {
		return fallback
	}
	return parsed
}

func main() {
	sessionSecret := os.Getenv("SESSION_SECRET")
	databaseURL := os.Getenv("DATABASE_URL")
	if err := bootCheck(sessionSecret, databaseURL); err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		log.Fatalf("api: connect postgres: %v", err)
	}
	defer pool.Close()

	redisURL := os.Getenv("REDIS_URL")
	if redisURL == "" {
		redisURL = "redis://127.0.0.1:6379/0"
	}
	redisOpts, err := redis.ParseURL(redisURL)
	if err != nil {
		log.Fatalf("api: parse REDIS_URL: %v", err)
	}
	redisClient := redis.NewClient(redisOpts)
	defer redisClient.Close()

	store := auth.NewPGStore(pool)
	srv := &http.Server{
		Addr: ":8080",
		Handler: newRouter(deps{
			DatabaseURL:  databaseURL,
			Redis:        redisClient,
			Users:        store,
			Sessions:     auth.NewRedisSessions(redisClient),
			Usage:        store,
			CookieSecure: envBool("COOKIE_SECURE", true),
			SessionTTL:   auth.DefaultSessionTTL,
		}),
	}
	log.Println("api listening on :8080")
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
