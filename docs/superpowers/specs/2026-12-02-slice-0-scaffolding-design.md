# Slice 0 — Scaffolding — Short Design (Approved)

**Date:** 2026-12-02
**Status:** Approved by human partner ("Yes" on 2026-12-02)
**Source:** `docs/IMPLEMENTATION_PLAN.md §2`, `docs/ARCHITECTURE.md §3`, `docs/DATABASE.md §3`, `.copilot/AGENTS.md`

## Intent and why

Turn the spec-only repo into a bootable monorepo so Slices 1–7 have something to build on. Deliverable: `docker compose up` boots; web hits api hits postgres.

## Goals

- Monorepo layout per PRD §19: `apps/web`, `services/api`, `services/ai`, `packages/schemas`, `infrastructure/`
- Skeletons: Next.js + shadcn/ui + React Flow shell, Go chi skeleton with `/healthz`, FastAPI skeleton with `/healthz`
- `infrastructure/docker-compose.yml` with 8 services (web, api, ai/worker, postgres, redis, qdrant, minio, grobid) + volumes
- `0001_init.sql` verbatim from `DATABASE.md §3` (plus `citext`, `pg_trgm` preamble), applied cleanly
- `.env.example` documenting `GROQ_API_KEY`, `POSTGRES_*`, `MINIO_*`, `SESSION_SECRET`; stack refuses example keys
- CI running lint + unit stubs + compose smoke + migration up/down
- `PROGRESS.md` Slice 0 moved to In Progress → Tested per convention

## Non-goals

- No auth, workspaces, providers, ingestion, RAG, graphs, extraction, or plans (Slices 1–7)
- No seed data beyond what `DATABASE.md §6` describes (deferred to Slice 1 if needed)
- No Turborepo, K8s, graph DB, extra microservices

## Anti-goals

- Placeholders posing as features; fake papers/DOIs; hardcoded secrets; god-file agents

## Constraints

- pnpm workspaces, no Turborepo; Go 1.23 chi+pgx; Python 3.12 FastAPI; Node 22 + pnpm
- Postgres 16 (+pg_trgm, citext, pgcrypto); Redis 7; Qdrant; MinIO; GROBID (`lfoppiano/grobid`)
- Branch `slice/0-scaffolding` off `main`, one slice at a time; update `PROGRESS.md` in every change
- Docs win on conflict; if docs wrong, update doc in same change

## Approaches considered

- **A — Full compose + thin skeletons (picked):** write all 8 services in compose now, skeletons only. Tradeoff: slightly more YAML upfront, but no rewrite in Slice 3. Follows ARCHITECTURE §3 exactly.
- **B — Minimal compose (web/api/postgres) now, add vectors/store later:** faster boot today, but forces compose + networking rework when ingestion lands. Rejected: false economy.
- **C — Tooling variants (Turborepo / ORM automigrate / RLS):** rejected outright — violates AGENTS.md §3 stack discipline and DATABASE §1 conventions.

## Decisions already made (human-approved)

- Slice 0 scope only, no Slice 1 work
- Follow docs verbatim for DDL and topology; thin skeletons, no business logic

## Left to the builder (plan step)

- Exact file contents, base image pins, port map, healthcheck commands, CI yaml shape, pnpm workspace file list, Go module names, Python requirements pins, `0001_init.sql` file location (`services/api/migrations/` vs `infrastructure/postgres/` — DATABASE §6 says both; pick one + symlink/doc)
- Test commands for smoke + migration up/down and where they run (CI vs local)
