package auth

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// User is the subset of the users table exposed to auth handlers.
type User struct {
	ID           string
	Email        string
	PasswordHash string
	DisplayName  string
}

// TokenUsage is the current UTC day's Groq usage summary shown on /auth/me.
type TokenUsage struct {
	Date             string `json:"date"`
	PromptTokens     int64  `json:"prompt_tokens"`
	CompletionTokens int64  `json:"completion_tokens"`
	TotalTokens      int64  `json:"total_tokens"`
}

var (
	ErrUserNotFound = errors.New("auth: user not found")
	ErrEmailTaken   = errors.New("auth: email already registered")
)

// UserStore is the persistence surface auth handlers depend on.
type UserStore interface {
	Create(ctx context.Context, email, passwordHash, displayName string) (User, error)
	ByEmail(ctx context.Context, email string) (User, error)
	ByID(ctx context.Context, id string) (User, error)
	Delete(ctx context.Context, id string) error
}

// UsageStore returns the token usage summary for the current day.
type UsageStore interface {
	DailyTokens(ctx context.Context, userID string) (TokenUsage, error)
}

// PGStore implements UserStore and UsageStore on Postgres.
type PGStore struct {
	db *pgxpool.Pool
}

func NewPGStore(db *pgxpool.Pool) *PGStore {
	return &PGStore{db: db}
}

func (s *PGStore) Create(ctx context.Context, email, passwordHash, displayName string) (User, error) {
	const query = `
		INSERT INTO users (email, password_hash, display_name)
		VALUES ($1, $2, $3)
		RETURNING id::text, email, password_hash, display_name`
	var u User
	err := s.db.QueryRow(ctx, query, email, passwordHash, displayName).
		Scan(&u.ID, &u.Email, &u.PasswordHash, &u.DisplayName)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return User{}, ErrEmailTaken
		}
		return User{}, fmt.Errorf("auth: create user: %w", err)
	}
	return u, nil
}

func (s *PGStore) ByEmail(ctx context.Context, email string) (User, error) {
	const query = `SELECT id::text, email, password_hash, display_name FROM users WHERE email = $1`
	return s.scanUser(s.db.QueryRow(ctx, query, email))
}

func (s *PGStore) ByID(ctx context.Context, id string) (User, error) {
	const query = `SELECT id::text, email, password_hash, display_name FROM users WHERE id = $1::uuid`
	return s.scanUser(s.db.QueryRow(ctx, query, id))
}

func (s *PGStore) Delete(ctx context.Context, id string) error {
	const query = `DELETE FROM users WHERE id = $1::uuid`
	if _, err := s.db.Exec(ctx, query, id); err != nil {
		return fmt.Errorf("auth: delete user: %w", err)
	}
	return nil
}

func (s *PGStore) scanUser(row pgx.Row) (User, error) {
	var u User
	err := row.Scan(&u.ID, &u.Email, &u.PasswordHash, &u.DisplayName)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrUserNotFound
	}
	if err != nil {
		return User{}, fmt.Errorf("auth: load user: %w", err)
	}
	return u, nil
}

func (s *PGStore) DailyTokens(ctx context.Context, userID string) (TokenUsage, error) {
	const query = `
		SELECT
			COALESCE(SUM(CASE WHEN jsonb_typeof(token_usage->'prompt_tokens') = 'number'
				THEN (token_usage->>'prompt_tokens')::bigint ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN jsonb_typeof(token_usage->'completion_tokens') = 'number'
				THEN (token_usage->>'completion_tokens')::bigint ELSE 0 END), 0)
		FROM agent_runs
		WHERE user_id = $1::uuid
		  AND created_at >= (date_trunc('day', now() AT TIME ZONE 'UTC') AT TIME ZONE 'UTC')`
	usage := TokenUsage{Date: time.Now().UTC().Format("2006-01-02")}
	err := s.db.QueryRow(ctx, query, userID).Scan(&usage.PromptTokens, &usage.CompletionTokens)
	if err != nil {
		return TokenUsage{}, fmt.Errorf("auth: daily token usage: %w", err)
	}
	usage.TotalTokens = usage.PromptTokens + usage.CompletionTokens
	return usage, nil
}
