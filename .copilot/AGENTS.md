# AGENTS.md — Instructions for AI Coding Agents (Paper2Lab)

> Canonical location: `.copilot/AGENTS.md`. If a root `AGENTS.md` exists it mirrors here — this file wins on conflict.

## 1. What this repo is

Paper2Lab: Research Problem → Literature → Paper Understanding → Knowledge Map → Methodology → Experiment Plan.
Local-first monorepo: `apps/web` (Next.js), `services/api` (Go chi+pgx), `services/ai` (FastAPI + Redis workers), `packages/schemas`, `infrastructure/`, `docs/`.

## 2. Source of truth (read before coding)

1. `docs/PRD.md` — WHAT (authority on scope)
2. `docs/EVIDENCE_SCHEMA.md` — claim taxonomy, evidence records, artifact versions — **normative, never drift**
3. `docs/DATABASE.md` — runnable DDL (19 entities, enums, triggers)
4. `docs/ARCHITECTURE.md` — topology, Groq budget, job state machine
5. `docs/API.md` — `/api/v1` contracts (success `{data, meta}`, errors `{error:{code,message,details}}`, 202 jobs)
6. `docs/AGENT_DESIGN.md` — 6 logical agents, routing, prompt registry
7. `docs/IMPLEMENTATION_PLAN.md` + `PROGRESS.md` — slice order + current status

If code contradicts docs, fix code. If docs are wrong, update the doc in the same change.

## 3. Hard constraints (never violate)

- **Models only:** `openai/gpt-oss-120b` (heavy: methodology, critical, planning) and `openai/gpt-oss-20b` (light: scoring, tagging, overview). Never reference Llama, qwen, or any non-Groq model. Endpoint: `api.groq.com/openai/v1`.
- **Embeddings:** local `BAAI/bge-small-en-v1.5` → Qdrant only. No Groq embeddings call exists.
- **Evidence-first:** every claim persisted with `classification: explicit|inferred|missing|contradictory`; `explicit`/`inferred` must resolve to real `chunk_id`s with substring-matching quotes; `missing` has empty evidence.
- **No fabricated references:** papers/DOIs/citations only from providers (OpenAlex/S2/Crossref/arXiv) or user upload. Missing metadata stays missing.
- **No god-file agents:** `services/ai/agents/<name>/` one package each; prompts live in `prompts/<agent>/<task>-vX.Y.Z.md` + `registry.yaml`; no raw LLM JSON reaches Postgres (validate via `packages/schemas/` first, retry once, then fail loud).
- **Auth:** Redis sessions + HttpOnly cookies, Argon2id, workspace middleware returns `404` for non-members (never `403`).
- **Stack discipline:** pnpm workspaces, no Turborepo. No K8s, no graph DB, no extra microservices, no auto-execution, no multi-tenant billing.
- **Groq budget:** 30 RPM / 1,000 RPD / 8K TPM / 200K TPD per model; cache-friendly prompts (fixed preamble first); workers back off on 429 and requeue as `retrying` — never drop jobs.

## 4. How to work

- **One slice at a time** in `IMPLEMENTATION_PLAN.md` order (0→7). Check `PROGRESS.md` for current status before starting.
- **Branch per slice:** `slice/<n>-<name>` off `main`; keep changes scoped to the slice.
- **TDD for code slices:** write failing test first (unit/integration/AI-eval per plan §11), then implement. Docs-only changes use cross-file grep checks instead.
- **Update `PROGRESS.md`** in every change: Implementation / Files / Tests (command → result) / Limitations / Remaining. Advance statuses Not Started → In Progress → Implemented → Tested (only when listed tests ran green).
- **Frontend + backend together:** a slice is not done until integrated, persisted, authorized, error-handled, tested, and docs updated (Definition of Done, plan §1).
- **Secrets:** only via `.env` (`GROQ_API_KEY`, `POSTGRES_*`, `MINIO_*`, `SESSION_SECRET`). Never hardcode or commit keys; stack must refuse example keys.
- **Commits:** conventional (`docs:`, `feat(slice-0):`, `fix:`), small, push to `origin main` only when asked or slice is Tested.

## 5. Key commands (post-Slice-0)

```bash
docker compose up --build          # full stack
curl localhost:8080/healthz       # Go api
curl localhost:8000/healthz       # Python ai
pnpm --filter web dev              # frontend dev (apps/web)
go test ./...                     # from services/api
pytest                            # from services/ai
```

Pre-Slice-0 these targets may not exist — check the repo tree first, don't invent them.

## 6. Schema / API vocabulary (use exactly)

- Artifact versions: `research-plan-v1.0`, `methodology-v1.0`, `experiment-graph-v1.0`, `reproducibility-plan-v1.0`
- Tables: `workspace_members`, `agent_runs`, `document_chunks`, `claims`, `evidence`, `claim_evidence`
- Job lifecycle: `queued → processing → completed | failed | retrying → processing … | cancelled`
- Base path: `/api/v1`; long tasks return `202 {job_id, status: queued}`, poll `GET /jobs/:id`
