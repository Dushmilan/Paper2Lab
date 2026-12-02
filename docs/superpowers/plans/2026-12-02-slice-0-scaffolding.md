# Slice 0 — Scaffolding Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Bootable monorepo where `docker compose up` starts web → api → postgres with health checks green.

**Architecture:** Thin skeletons only, no business logic. Go owns HTTP + DB ping, Python owns FastAPI health, Next.js renders status, Postgres migration verbatim from DATABASE.md §3. Full 8-service compose lands now so Slice 3 needs no topology rewrite.

**Tech Stack:** pnpm workspaces (no Turborepo), Node 22, Go 1.23 (chi + pgx), Python 3.12 (FastAPI + uvicorn), Postgres 16 (+pg_trgm, citext, pgcrypto), Redis 7, Qdrant, MinIO, GROBID (lfoppiano/grobid), GitHub Actions.

**Spec:** `docs/superpowers/specs/2026-12-02-slice-0-scaffolding-design.md` (parents: `docs/IMPLEMENTATION_PLAN.md §2`, `docs/ARCHITECTURE.md §3`, `docs/DATABASE.md §3`, `.copilot/AGENTS.md`)

## Global Constraints

- pnpm workspaces, no Turborepo.
- Go 1.23 with chi + pgx; Python 3.12 with FastAPI.
- Postgres 16 with extensions `pgcrypto`, `citext`, `pg_trgm` — migration must enable all three.
- API health: `GET localhost:8080/healthz → {"status":"ok"}`; AI health: `GET localhost:8000/healthz → {"status":"ok"}`.
- Ports (pinned for Slice 0): api `8080:8080`, ai `8000:8000`, postgres `5432:5432`, redis `6379:6379`, qdrant `6333:6333` + `6334:6334`, minio `9000:9000` + `9001:9001`, grobid `8070:8070`, web `3000:3000`.
- Env only via `.env`; vars: `GROQ_API_KEY`, `POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_DB`, `DATABASE_URL`, `MINIO_ROOT_USER`, `MINIO_ROOT_PASSWORD`, `SESSION_SECRET` (min 32 bytes); stack refuses example/placeholder values with a clear error.
- Branch `slice/0-scaffolding` off `main`; update `PROGRESS.md` in every change; conventional commits (`feat(slice-0): …`).
- No placeholders posing as features; no fake papers/DOIs; no hardcoded secrets.
- Migration canonical path: `services/api/migrations/0001_init.sql` (DATABASE.md §6 wins over README tree); compose mounts it to `/docker-entrypoint-initdb.d/`.
- Compose canonical path: root `docker-compose.yml` (so bare `docker compose up` works); `infrastructure/.env.example` holds example env. README tree discrepancy fixed in same change.

## Review Focus

- Placeholder `.env.example` values used as real `.env` → stack must refuse to boot with explicit error, not silently run degraded.
- Migration re-run on non-empty volume → must be idempotent-safe (`CREATE EXTENSION IF NOT EXISTS`, `CREATE TABLE IF NOT EXISTS` or clean-fail with guidance), operator expects no data loss.
- Port already in use (e.g. local postgres on 5432) → `docker compose up` fails fast naming the conflicted service, not a cryptic pgx timeout.
- Web → API URL misconfigured (hardcoded `localhost:8080` breaks inside compose network) → web must use `http://api:8080` server-side / relative path client-side and status page must show which URL failed.
- `docker compose up` on cold machine pulling grobid/qdrant slowly → dependent services must wait via healthchecks/`depends_on: condition: service_healthy`, not crash-loop.

---

### Task 1: Monorepo root + pnpm workspaces + schemas stub

**Files:**
- Create: `package.json`, `pnpm-workspace.yaml`, `.gitignore`, `.dockerignore`, `packages/schemas/package.json`, `packages/schemas/README.md`
- Modify: `README.md:132` (note compose/migration path clarification, 2 lines)
- Test: `scripts/smoke-slice-0.sh` (created here, extended in later tasks)

**Interfaces:**
- Consumes: none (first task)
- Produces: workspace globs `apps/*`, `services/*`, `packages/*`; script `scripts/smoke-slice-0.sh` with `check <name> <command>` helper used by Tasks 2–6

- [ ] **Step 1: Write the failing check**

  In `scripts/smoke-slice-0.sh`, add:
  ```bash
  test -f pnpm-workspace.yaml && grep -q "apps/\*" pnpm-workspace.yaml
  test -f packages/schemas/package.json
  ```
  Run: `bash scripts/smoke-slice-0.sh`
  Expected: FAIL (files do not exist)

- [ ] **Step 2: Create root + schemas stub**

  Create `package.json` (`private: true`, `packageManager: pnpm@9`), `pnpm-workspace.yaml` with packages `apps/*`, `services/*`, `packages/*`, `.gitignore` (node_modules, .next, .env, pgdata, miniodata, qdrantdata), `packages/schemas/package.json` (`name: @paper2lab/schemas`, stub validator export), `packages/schemas/README.md` (points to EVIDENCE_SCHEMA artifact versions).

- [ ] **Step 3: Run check to verify it passes**

  Run: `bash scripts/smoke-slice-0.sh`
  Expected: PASS

- [ ] **Step 4: Commit**

  ```bash
  git add package.json pnpm-workspace.yaml .gitignore .dockerignore packages/schemas scripts/smoke-slice-0.sh
  git commit -m "feat(slice-0): monorepo root with pnpm workspaces and schemas stub"
  ```

### Task 2: Env example + Postgres migration + data-services compose fragment

**Files:**
- Create: `infrastructure/.env.example`, `services/api/migrations/0001_init.sql`, `infrastructure/postgres/seed.sql` (empty stub with comment only, no demo rows yet)
- Modify: `scripts/smoke-slice-0.sh` (append migration + env checks)
- Test: `scripts/smoke-slice-0.sh` + `psql` migration up/down check

**Interfaces:**
- Consumes: `scripts/smoke-slice-0.sh` helper from Task 1
- Produces: `DATABASE_URL` format `postgres://$POSTGRES_USER:$POSTGRES_PASSWORD@postgres:5432/$POSTGRES_DB?sslmode=disable`; migration file path `services/api/migrations/0001_init.sql` consumed by Task 5 compose mount

- [ ] **Step 1: Write the failing checks**

  Append to `scripts/smoke-slice-0.sh`:
  ```bash
  grep -q "SESSION_SECRET" infrastructure/.env.example
  grep -q "CREATE EXTENSION IF NOT EXISTS citext" services/api/migrations/0001_init.sql
  grep -q "CREATE TABLE users" services/api/migrations/0001_init.sql
  ```
  Run: `bash scripts/smoke-slice-0.sh`
  Expected: FAIL

- [ ] **Step 2: Implement `.env.example` + `0001_init.sql`**

  `.env.example`: all Global Constraints vars with `CHANGEME_…` placeholders + comment "stack refuses these values". `0001_init.sql`: verbatim `DATABASE.md §3` DDL, prepended with `CREATE EXTENSION IF NOT EXISTS "pgcrypto"; CREATE EXTENSION IF NOT EXISTS "citext"; CREATE EXTENSION IF NOT EXISTS "pg_trgm";`. Keep `services/api/migrations/` as canonical location. Approach: copy-paste from doc, do not rephrase types/enums.

- [ ] **Step 3: Verify migration applies cleanly**

  Run: `docker run --rm -e POSTGRES_PASSWORD=test -d --name p2l-mig-test postgres:16 && sleep 5 && psql "$TEST_DSN" -f services/api/migrations/0001_init.sql && psql "$TEST_DSN" -c "\dt" | grep -q users && docker rm -f p2l-mig-test`
  Expected: PASS (`users`, `workspaces`, `papers`, `agent_runs` listed). Review Focus line 2 pinned here: re-running the file on the same DB must fail with a clear "already exists" error, never silently duplicate.

- [ ] **Step 4: Run smoke script**

  Run: `bash scripts/smoke-slice-0.sh`
  Expected: PASS

- [ ] **Step 5: Commit**

  ```bash
  git add infrastructure/.env.example services/api/migrations/0001_init.sql infrastructure/postgres scripts/smoke-slice-0.sh
  git commit -m "feat(slice-0): env example and 0001_init migration"
  ```

### Task 3: Go API skeleton with /healthz + DB ping

**Files:**
- Create: `services/api/go.mod`, `services/api/main.go`, `services/api/Dockerfile`, `services/api/README.md`
- Modify: `scripts/smoke-slice-0.sh` (append api health check)
- Test: `go test ./...` (from `services/api`) + `curl localhost:8080/healthz`

**Interfaces:**
- Consumes: `DATABASE_URL` from Task 2
- Produces: `GET /healthz → 200 {"status":"ok"}`; `GET /readyz → 200 {"status":"ready","db":true}` when postgres reachable, `503` otherwise; Docker image `paper2lab-api:local`

- [ ] **Step 1: Write the failing test**

  Create `services/api/main_test.go`:
  ```go
  func TestHealthz(t *testing.T) {
      // GET /healthz expects 200 {"status":"ok"}
  }
  ```
  Run: `go test ./...` from `services/api`
  Expected: FAIL (no code yet)

- [ ] **Step 2: Implement minimal chi server in `services/api/main.go`**

  `func main()` listens `:8080`; routes `/healthz` (static ok, no auth), `/readyz` (pgx ping `DATABASE_URL`, 200/503). Refuse to boot when `SESSION_SECRET` starts with `CHANGEME` (log explicit error + exit 1 — pins Review Focus line 1). No other routes.

- [ ] **Step 3: Run tests**

  Run: `go test ./...`
  Expected: PASS. Then `go build ./...` must succeed.

- [ ] **Step 4: Verify Dockerfile builds**

  Run: `docker build -t paper2lab-api:local services/api && docker run --rm -p 8080:8080 -e DATABASE_URL=skip paper2lab-api:local & sleep 3; curl -sf localhost:8080/healthz | grep -q '"status":"ok"'`
  Expected: PASS

- [ ] **Step 5: Commit**

  ```bash
  git add services/api
  git commit -m "feat(slice-0): go api skeleton with healthz and readyz"
  ```

### Task 4: Python AI skeleton with /healthz

**Files:**
- Create: `services/ai/requirements.txt`, `services/ai/app.py`, `services/ai/Dockerfile`, `services/ai/README.md`, `services/ai/test_health.py`
- Modify: `scripts/smoke-slice-0.sh` (append ai health check)
- Test: `pytest` (from `services/ai`) + `curl localhost:8000/healthz`

**Interfaces:**
- Consumes: none (independent of Task 3 except shared smoke script)
- Produces: `GET /healthz → 200 {"status":"ok"}`; image `paper2lab-ai:local`; worker entrypoint stub `python -m worker` logging "no jobs in slice 0" and exiting 0

- [ ] **Step 1: Write the failing test**

  In `services/ai/test_health.py`:
  ```python
  def test_healthz(client):
      assert client.get("/healthz").json() == {"status": "ok"}
  ```
  Run: `pytest` from `services/ai`
  Expected: FAIL

- [ ] **Step 2: Implement `services/ai/app.py` in FastAPI**

  `def create_app() -> FastAPI` with `/healthz`; `requirements.txt` pins `fastapi`, `uvicorn`; Dockerfile `python:3.12-slim`, runs `uvicorn app:create_app --host 0.0.0.0 --port 8000`. No Groq/model code in Slice 0.

- [ ] **Step 3: Run tests**

  Run: `pytest -v`
  Expected: PASS

- [ ] **Step 4: Verify Docker**

  Run: `docker build -t paper2lab-ai:local services/ai && docker run --rm -p 8000:8000 paper2lab-ai:local & sleep 4; curl -sf localhost:8000/healthz | grep -q '"status":"ok"'`
  Expected: PASS

- [ ] **Step 5: Commit**

  ```bash
  git add services/ai
  git commit -m "feat(slice-0): python ai skeleton with healthz"
  ```

### Task 5: Next.js web skeleton + full docker-compose.yml

**Files:**
- Create: `apps/web/package.json`, `apps/web/app/page.tsx`, `apps/web/Dockerfile`, `docker-compose.yml`
- Modify: `scripts/smoke-slice-0.sh` (append compose boot + web→api checks)
- Test: compose smoke

**Interfaces:**
- Consumes: images + health contracts from Tasks 3–4; migration path from Task 2
- Produces: `docker compose up --build` boots 8 services; `GET localhost:3000` renders status page showing api/ai/db reachability; compose service names `web, api, ai, worker, postgres, redis, qdrant, minio, grobid`

- [ ] **Step 1: Write the failing smoke checks**

  Append:
  ```bash
  curl -sf localhost:8080/healthz | grep -q '"status":"ok"'
  curl -sf localhost:8000/healthz | grep -q '"status":"ok"'
  curl -sf localhost:3000 | grep -qi "paper2lab"
  ```
  Run: `bash scripts/smoke-slice-0.sh`
  Expected: FAIL (no compose yet)

- [ ] **Step 2: Implement `docker-compose.yml` at repo root**

  8 services + volumes `pgdata, qdrantdata, miniodata`; postgres mounts `services/api/migrations/0001_init.sql:/docker-entrypoint-initdb.d/0001_init.sql:ro`, healthcheck `pg_isready`; api `depends_on: postgres condition: service_healthy`, env `DATABASE_URL`, refuses `CHANGEME`; ai + worker share image with different `command`; grobid `lfoppiano/grobid:latest` port 8070; qdrant `qdrant/qdrant:latest`; minio `minio/minio` with `server /data`; web `depends_on: api`. Pins Review Focus lines 3–5: no host-network mode, explicit ports, healthchecks on postgres/redis/api/ai.

- [ ] **Step 3: Implement minimal Next.js status page in `apps/web/app/page.tsx`**

  Server component fetches `http://api:8080/healthz` + `http://ai:8000/healthz` (fallback to `localhost` in dev), renders ok/down per dependency with the URL that failed — pins Review Focus line 4. `pnpm --filter web build` must pass.

- [ ] **Step 4: Boot and verify**

  Run: `cp infrastructure/.env.example .env  # then set real test values per script header` then `docker compose up --build -d && sleep 15 && bash scripts/smoke-slice-0.sh`
  Expected: PASS (all three curls green; `docker compose ps` shows 8 healthy/running)

- [ ] **Step 5: Commit**

  ```bash
  git add apps/web docker-compose.yml scripts/smoke-slice-0.sh
  git commit -m "feat(slice-0): web skeleton and full compose stack"
  ```

### Task 6: CI smoke + PROGRESS + final verification

**Files:**
- Create: `.github/workflows/slice-0.yml`
- Modify: `PROGRESS.md` (Slice 0 → Tested with Implementation/Files/Tests/Limitations/Remaining), `README.md:132,168` (fix tree + status line)
- Test: CI workflow + local full run

**Interfaces:**
- Consumes: all Tasks 1–5 outputs
- Produces: green CI; `PROGRESS.md` Slice 0 Tested; clean `docker compose down -v` + `up` reproduces green smoke

- [ ] **Step 1: Write the failing CI check**

  Create `.github/workflows/slice-0.yml` running: `pnpm install`, `go vet ./...`, `pytest`, `psql migration`, `docker compose up`, `bash scripts/smoke-slice-0.sh`. Push branch, observe CI red on missing steps.
  Expected: FAIL until all prior tasks merged

- [ ] **Step 2: Implement CI + docs updates**

  Minimal CI (lint + unit stubs + smoke, no E2E). Update `PROGRESS.md` Slice 0 block + `README.md` status badge area. Document Review Focus resolutions (refuse-placeholder behavior, port map, canonical paths).

- [ ] **Step 3: Final clean verification**

  Run: `docker compose down -v && docker compose up --build -d && sleep 20 && bash scripts/smoke-slice-0.sh && curl -sf localhost:8080/healthz && curl -sf localhost:8000/healthz`
  Expected: PASS end-to-end; `docker compose down -v` leaves no orphans

- [ ] **Step 4: Commit**

  ```bash
  git add .github/workflows/slice-0.yml PROGRESS.md README.md
  git commit -m "feat(slice-0): ci smoke and progress tracking"
  ```
