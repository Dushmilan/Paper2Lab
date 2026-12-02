package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
)

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func newRouter(databaseURL string) http.Handler {
	r := chi.NewRouter()
	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	r.Get("/readyz", func(w http.ResponseWriter, req *http.Request) {
		if databaseURL == "" || databaseURL == "skip" {
			writeJSON(w, http.StatusServiceUnavailable, map[string]any{"status": "not_ready", "db": false})
			return
		}
		ctx, cancel := context.WithTimeout(req.Context(), 2*time.Second)
		defer cancel()
		conn, err := pgx.Connect(ctx, databaseURL)
		if err != nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]any{"status": "not_ready", "db": false})
			return
		}
		defer conn.Close(ctx)
		if err := conn.Ping(ctx); err != nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]any{"status": "not_ready", "db": false})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"status": "ready", "db": true})
	})
	return r
}

func main() {
	if secret := os.Getenv("SESSION_SECRET"); secret != "" && strings.HasPrefix(secret, "CHANGEME") {
		log.Fatal("refusing to boot: SESSION_SECRET still holds a CHANGEME_* placeholder; copy infrastructure/.env.example to .env and set real values")
	}
	databaseURL := os.Getenv("DATABASE_URL")
	srv := &http.Server{Addr: ":8080", Handler: newRouter(databaseURL)}
	log.Println("api listening on :8080")
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
