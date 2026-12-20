# services/api — Go API

`chi` + `pgx` + `go-redis`. Slice 1 ships session auth:

- `GET /healthz` → `200 {"status":"ok"}` (no DB touch)
- `GET /readyz` → `200 {"status":"ready","db":true,"redis":true}` when Postgres
  and Redis both respond, else `503`
- `POST /api/v1/auth/register` → `201` + `p2l_session` cookie
- `POST /api/v1/auth/login` → `200` + rotated cookie
- `POST /api/v1/auth/logout` → `204`, session deleted
- `GET /api/v1/auth/me` → `200` current user + today's token usage (`401` anonymous)

Passwords are Argon2id (12–128 chars, one letter and one digit); sessions are
opaque 32-byte ids in Redis with a **7-day absolute TTL** (reads never extend
it). Cookies are `p2l_session` with `HttpOnly; Secure; SameSite=Lax; Path=/`;
logout is idempotent and clears the cookie. Failed authentication never sets a
session cookie. Register/login are rate-limited per IP and per email, and
concurrent password hashing is capped (4 slots, ~256 MiB); over-limit requests
return `429 rate_limited`. See `docs/API.md` §2 for the contract.

Session lifecycle coverage lives in `auth/session_test.go` and
`auth/cookie_test.go` (create/read/delete, expiry, default and absolute TTL,
cookie flags on register/login/logout, secure-off local mode, and failed-auth
cookie absence), with the API-level expiry path in `auth/integration_test.go`.

Refuses to boot when `SESSION_SECRET` is short or either secret still holds a
`CHANGEME_*` placeholder. `COOKIE_SECURE` defaults to `true`; compose sets it
to `false` for local HTTP.

```bash
go test ./...        # unit + handler tests (no services required)
go build ./...

# integration (needs a migrated Postgres and Redis):
TEST_DATABASE_URL='postgres://postgres@127.0.0.1:5432/auth_test?sslmode=disable' \
TEST_REDIS_URL='redis://127.0.0.1:6379/0' \
  go test ./... -run Integration -v
```
