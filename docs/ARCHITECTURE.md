# ARCHITECTURE — Paper2Lab System Design

**Version:** 1.0
**Status:** Approved for implementation
**Parents:** `docs/PRD.md` §8, `docs/EVIDENCE_SCHEMA.md`, `docs/DATABASE.md`

---

## 1. Service Topology

```
                    USER
                     │
                     ▼
             NEXT.JS FRONTEND (apps/web)
               │            ▲
               │ REST       │ SSE/stream (RAG answers)
               ▼            │
              GO API (services/api, chi + pgx) ──► MinIO (PDF bytes)
               │  │  │
               │  │  └──► PostgreSQL (source of truth)
               │  └─────► Redis (sessions, job queue, rate-limit state)
               │
               ├──sync──► PYTHON AI SERVICE (services/ai, FastAPI)
               │              │  ├──► Groq (gpt-oss-120b / gpt-oss-20b)
               │              │  ├──► Qdrant (vectors, payload → chunk ids)
               │              │  └──► GROBID (TEI structure)
               │
               └──async─► Redis queue ──► PYTHON WORKERS (same image, worker entrypoint)
                                             ├──► Groq / Qdrant / GROBID / PyMuPDF / Tesseract
                                             └──► Postgres (results) + Redis (job status)
```

**Why this split (PRD §8.1 rationale):** Go owns requests, auth, persistence, provider fan-out, and job coordination. Python owns anything with NumPy/PDF/LLM SDKs: ingestion, embeddings (`sentence-transformers/BAAI/bge-small-en-v1.5`, local, 384-dim), RAG, structured extraction. Postgres never stores PDFs or vectors. Redis never stores durable data.

**External academic providers** (OpenAlex, Semantic Scholar, Crossref, arXiv) are called only from Go, behind per-provider adapters with rate-limit respect. No API keys leak to the browser.

---

## 2. Request Flows

### 2.1 Interactive RAG (paper tutor, explanations) — synchronous, streamed

`Frontend → Go (auth + load chunks/evidence ids) → FastAPI /ask (context assembly + Groq stream) → Go relays SSE → Frontend renders with evidence badges`. Go records the `agent_runs` row; Python never writes billing tables directly.

### 2.2 Heavy pipelines (ingestion, extraction, plans) — asynchronous

`Frontend → Go (create agent_runs row, status queued, push Redis job) → Python worker claims job → stage loop (download PDF → GROBID TEI → PyMuPDF pages/coords → Tesseract fallback if <50 chars/page → chunk → embed → Qdrant upsert → LLM extract → schema validate → evidence validate → Postgres write) → Redis status → Frontend polls /jobs/:id`. Each stage is idempotent and resumable; a failed extraction never deletes the document or prior evidence (PRD §12.3).

### 2.3 Literature search — synchronous fan-out, async expansion

`Go fans out to OpenAlex + Semantic Scholar + Crossref (+ arXiv) concurrently → normalize → deduplicate (DOI → normalized title+authors+year) → rank → return with provider attribution`. Citation expansion (`/literature/expand`) is a background job: it walks Semantic Scholar citations in bounded depth and appends new canonical papers.

---

## 3. docker-compose Topology (local install = production topology)

One user = one compose stack + their own Groq key. No shared-org budget logic in MVP.

| Service | Image | Purpose |
|---|---|---|
| `web` | node:22 (pnpm workspaces, no Turborepo) | Next.js frontend |
| `api` | golang:1.23 | Go API |
| `ai` / `worker` | python:3.12 (same image, two commands) | FastAPI server + Redis-consuming workers |
| `postgres` | postgres:16 (+pg_trgm, citext, pgcrypto) | Source of truth |
| `redis` | redis:7 | Sessions, queues, job status, rate-limit counters |
| `qdrant` | qdrant/qdrant | Vectors, workspace-scoped collections |
| `grobid` | lfoppiano/grobid | TEI structure extraction |
| `minio` | minio/minio | S3-compatible PDF store |

Volumes: `pgdata`, `qdrantdata`, `miniodata`. Secrets only via `.env` (`GROQ_API_KEY`, `POSTGRES_*`, `MINIO_*`, `SESSION_SECRET`). `.env.example` documents every variable; the stack refuses to boot with the example key.

---

## 4. Groq Free-Tier Budget Strategy

Verified limits (Nov 2026), per org **per model**: **30 RPM, 1,000 RPD, 8K TPM, 200K TPD**. Cached prompt tokens don't count. Routing doubles the daily budget because each model has its own:

| Workload | Model | Why |
|---|---|---|
| Methodology extraction, critical analysis, reproducibility plans | `openai/gpt-oss-120b` | Reasoning quality dominates; runs are infrequent and user-initiated |
| Chunk tagging, concept candidates, query expansion, relevance scoring | `openai/gpt-oss-20b` | High-volume, low-reasoning; cheap per call, keeps 120b budget intact |
| Embeddings | local `bge-small-en-v1.5` | Zero Groq cost, no Groq embeddings API exists |

Enforcement:

1. **Cache-friendly prompts** (mandatory): fixed system preamble + frozen schema block first, variable document text last. Template code asserts this ordering in review.
2. **Queue self-throttle:** workers read `x-ratelimit-remaining-*` / `retry-after` on every Groq response; on 429 they back off exponentially and requeue the job as `retrying` — never drop user work.
3. **Accounting:** every LLM call writes `token_usage {prompt_tokens, completion_tokens, cached_tokens}` into `agent_runs`; a workspace endpoint sums daily usage so the UI can show "X / 200K (120b), Y / 200K (20b)".
4. **Degradation order** when budgets exhaust: pause background extraction first, keep interactive tutor (20b) alive longest, always tell the user which queue is paused and why.

---

## 5. Job State Machine

`QUEUED → PROCESSING → COMPLETED | FAILED | RETRYING → PROCESSING … | CANCELLED` (PRD §12.2). Stored in `agent_runs.task_status` + Redis status key with TTL. Rules: transient provider errors retry with exponential backoff (max 5); duplicate job submissions return the existing job id (idempotency key = workspace + task hash); `FAILED` keeps partial outputs and the error string; `CANCELLED` stops before the next stage boundary.

---

## 6. Auth & Security Posture

- **Sessions:** opaque 32-byte session id in Redis (`sess:<id>` → user id, 7-day absolute TTL), cookie `HttpOnly; Secure; SameSite=Lax`. Login/register rotate the id. No JWTs, no localStorage tokens. `COOKIE_SECURE=false` is local-compose only.
- **Passwords:** Argon2id (Go `golang.org/x/crypto`), never logged, password recovery via single-use emailed token.
- **Authorization:** workspace middleware checks `workspace_members` on every workspace-scoped route; integration tests prove non-members get 404s (indistinguishable from missing).
- **Uploads:** PDF magic-byte check, 50 MB cap, stored to MinIO without execution, scanned pages go through Tesseract in a sandboxed worker with no network.
- **Copyright:** only openly licensed/abstract-accessible full text is auto-fetched; everything else is user-upload. Source attribution travels with every export.
- **AI data policy:** the provider (Groq default) is shown in settings; unpublished PDFs are sent to the configured provider only — documented in the privacy notice, never silently.

---

## 7. Observability

Structured JSON logs (request id propagates Go → Python → Groq call), `/healthz` per service, worker heartbeat in Redis, token/duration percentiles from `agent_runs`. Failed jobs alert with the job id and stage, not with document contents.

---

## 8. What This Architecture Deliberately Omits (MVP)

No Kubernetes, no Turborepo, no graph DB, no separate microservices per agent (six *logical* agents, two Python processes), no auto experiment execution, no shared multi-tenant billing. Each omission is reversible when a documented bottleneck demands it.

---

## 9. Acceptance Checklist

- [ ] `docker compose up` boots all eight services from `.env.example` + one real Groq key.
- [ ] Tutor answer streams end-to-end with evidence badges.
- [ ] Killing a worker mid-extraction leaves document + prior evidence intact; retry resumes.
- [ ] Groq 429 pauses the queue and resumes without data loss.
- [ ] Non-member workspace access returns 404 in every route group.
