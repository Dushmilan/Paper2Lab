package auth

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
)

func sessionIntegrationEnv(t *testing.T) (*RedisSessions, *redis.Client) {
	t.Helper()
	redisURL := os.Getenv("TEST_REDIS_URL")
	if redisURL == "" {
		t.Skip("integration test: set TEST_REDIS_URL to run")
	}
	opts, err := redis.ParseURL(redisURL)
	if err != nil {
		t.Fatalf("parse TEST_REDIS_URL: %v", err)
	}
	client := redis.NewClient(opts)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := client.Ping(ctx).Err(); err != nil {
		_ = client.Close()
		t.Fatalf("ping redis: %v", err)
	}
	t.Cleanup(func() { _ = client.Close() })
	return NewRedisSessions(client), client
}

func waitForCondition(t *testing.T, timeout time.Duration, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(25 * time.Millisecond)
	}
	if !cond() {
		t.Fatalf("condition not met within %s", timeout)
	}
}

func TestIntegrationSessionCreateReadDeleteLifecycle(t *testing.T) {
	sessions, client := sessionIntegrationEnv(t)
	ctx := context.Background()
	userID := fmt.Sprintf("user-%d", time.Now().UnixNano())

	id, err := sessions.Create(ctx, userID, time.Hour)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	t.Cleanup(func() { _ = client.Del(context.Background(), sessionKeyPrefix+id).Err() })

	raw, err := base64.RawURLEncoding.DecodeString(id)
	if err != nil {
		t.Fatalf("session id is not raw URL-safe base64: %v", err)
	}
	if len(raw) != 32 {
		t.Fatalf("decoded session id len = %d, want 32 bytes", len(raw))
	}

	second, err := sessions.Create(ctx, userID, time.Hour)
	if err != nil {
		t.Fatalf("Create second: %v", err)
	}
	t.Cleanup(func() { _ = client.Del(context.Background(), sessionKeyPrefix+second).Err() })
	if second == id {
		t.Fatal("two session ids are identical")
	}

	got, err := client.Get(ctx, sessionKeyPrefix+id).Result()
	if err != nil {
		t.Fatalf("redis GET: %v", err)
	}
	if got != userID {
		t.Fatalf("stored value = %q, want %q", got, userID)
	}

	gotUser, err := sessions.Get(ctx, id)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if gotUser != userID {
		t.Fatalf("Get = %q, want %q", gotUser, userID)
	}

	ttlBefore, err := client.PTTL(ctx, sessionKeyPrefix+id).Result()
	if err != nil || ttlBefore <= 0 {
		t.Fatalf("PTTL before read = %v err=%v, want positive", ttlBefore, err)
	}
	time.Sleep(250 * time.Millisecond)
	if _, err := sessions.Get(ctx, id); err != nil {
		t.Fatalf("Get for TTL check: %v", err)
	}
	ttlAfter, err := client.PTTL(ctx, sessionKeyPrefix+id).Result()
	if err != nil || ttlAfter <= 0 {
		t.Fatalf("PTTL after read = %v err=%v, want positive", ttlAfter, err)
	}
	if ttlAfter >= ttlBefore {
		t.Fatalf("Get extended TTL (before=%v after=%v): sessions must be absolute", ttlBefore, ttlAfter)
	}

	if err := sessions.Delete(ctx, id); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	_, err = sessions.Get(ctx, id)
	if !errors.Is(err, ErrSessionNotFound) {
		t.Fatalf("Get after delete err = %v, want ErrSessionNotFound", err)
	}
	exists, err := client.Exists(ctx, sessionKeyPrefix+id).Result()
	if err != nil {
		t.Fatalf("Exists after delete: %v", err)
	}
	if exists != 0 {
		t.Fatalf("session key still exists after delete")
	}
}

func TestIntegrationSessionCreateDefaultTTL(t *testing.T) {
	sessions, client := sessionIntegrationEnv(t)
	ctx := context.Background()
	userID := fmt.Sprintf("user-%d", time.Now().UnixNano())

	id, err := sessions.Create(ctx, userID, 0)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	t.Cleanup(func() { _ = client.Del(context.Background(), sessionKeyPrefix+id).Err() })

	ttl, err := client.TTL(ctx, sessionKeyPrefix+id).Result()
	if err != nil {
		t.Fatalf("TTL: %v", err)
	}
	min := 6*24*time.Hour + 23*time.Hour
	if ttl < min || ttl > DefaultSessionTTL {
		t.Fatalf("default TTL = %v, want close to %v", ttl, DefaultSessionTTL)
	}
}

func TestIntegrationSessionExpiry(t *testing.T) {
	sessions, client := sessionIntegrationEnv(t)
	ctx := context.Background()
	userID := fmt.Sprintf("user-%d", time.Now().UnixNano())

	id, err := sessions.Create(ctx, userID, 50*time.Millisecond)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	t.Cleanup(func() { _ = client.Del(context.Background(), sessionKeyPrefix+id).Err() })

	waitForCondition(t, 2*time.Second, func() bool {
		exists, err := client.Exists(ctx, sessionKeyPrefix+id).Result()
		return err == nil && exists == 0
	})

	_, err = sessions.Get(ctx, id)
	if !errors.Is(err, ErrSessionNotFound) {
		t.Fatalf("Get after expiry err = %v, want ErrSessionNotFound", err)
	}
}

func TestIntegrationSessionUnknownID(t *testing.T) {
	sessions, _ := sessionIntegrationEnv(t)
	ctx := context.Background()

	_, err := sessions.Get(ctx, "no-such-session-"+fmt.Sprint(time.Now().UnixNano()))
	if !errors.Is(err, ErrSessionNotFound) {
		t.Fatalf("Get unknown err = %v, want ErrSessionNotFound", err)
	}
}

func TestIntegrationSessionDeleteIsIdempotent(t *testing.T) {
	sessions, _ := sessionIntegrationEnv(t)
	ctx := context.Background()

	if err := sessions.Delete(ctx, "missing-session-"+fmt.Sprint(time.Now().UnixNano())); err != nil {
		t.Fatalf("Delete missing session: %v", err)
	}
}
