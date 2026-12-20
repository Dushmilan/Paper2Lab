# API — Paper2Lab REST Contracts

**Version:** 1.0
**Status:** Approved for implementation
**Parents:** `docs/PRD.md` §10, `docs/DATABASE.md`, `docs/EVIDENCE_SCHEMA.md`
**Base path:** `/api/v1`

---

## 1. Standards (apply to every route)

- **Auth:** session cookie required except `POST /auth/*`. Workspace routes check `workspace_members`; non-members get `404` (never `403`, to avoid id probing).
- **Shape:** success `{ "data": …, "meta": { "page", "per_page", "total" } }`; errors `{ "error": { "code": "string_code", "message": "human text", "details": {} } }`.
- **Validation:** unknown enum values, missing required fields, and schema-invalid AI artifacts are `422`. AI artifacts are validated against `packages/schemas/` before any write.
- **Pagination:** `?page=1&per_page=20` (max 100) on all list routes.
- **Long tasks:** return `202 { "job_id": "uuid", "status": "queued" }`; poll `GET /jobs/:id`. Job payload mirrors `agent_runs` (status, stage, error, token usage).
- **Rate limiting:** per-session throttle on search/ask routes; Groq exhaustion returns `429 { code: "llm_budget_exhausted" }` with per-model reset hints, never a generic 500.

---

## 2. Authentication

All routes below are under `/api/v1`. Success bodies use
`{ "data": …, "meta": {} }`; failures use
`{ "error": { "code", "message", "details" } }`.

| Method | Path | Body | Success | Errors |
|---|---|---|---|---|
| POST | `/auth/register` | `{ email, password, display_name }` | `201` user data + session cookie | `409 email_taken`, `422 validation_error`, `429 rate_limited` |
| POST | `/auth/login` | `{ email, password }` | `200` user data + rotated session cookie | `401 invalid_credentials`, `422 validation_error`, `429 rate_limited` |
| POST | `/auth/logout` | — | `204`, session deleted, cookie cleared | `500 internal_error` |
| GET | `/auth/me` | — | `200 { id, email, display_name, token_usage }` | `401 unauthorized` |

**User data:** `{ "id": "<uuid>", "email": "<normalized email>", "display_name": "<string>" }`.

**Token usage:** `{ "date": "YYYY-MM-DD", "prompt_tokens": 0, "completion_tokens": 0, "total_tokens": 0 }` —
today's UTC total from `agent_runs` for this user; zeros when nothing has run.

**Sessions:** opaque 32-byte id stored server-side as `sess:<id>` → user id in
Redis with a **7-day absolute TTL** (no sliding refresh). The cookie is
`p2l_session` with `HttpOnly; Secure; SameSite=Lax; Path=/`. Login and register
delete any pre-existing session id before issuing a new one (session fixation
defence). Logout is idempotent: it always clears the cookie and returns `204`,
even when the session has already expired. Failed login/register responses
never set a session cookie. `COOKIE_SECURE=false` is only for local plain-HTTP
compose; production must keep it `true`.

**Passwords:** Argon2id (64 MiB, t=3, p=2), 12–128 characters, at least one
letter and one digit. Unknown-email logins still perform one Argon2id verify so
response timing does not enumerate accounts. Passwords and hashes are never
logged.

**Abuse protection:** register and login are rate-limited per client IP (20
attempts/minute) and per normalized email (10 attempts/15 minutes); over-limit
requests return `429 { "error": { "code": "rate_limited", … } }` with a
`Retry-After` header. Argon2id work — including unknown-email dummy verifies —
is capped at 4 concurrent operations (about 256 MiB of hashing memory);
saturation returns the same `429 rate_limited` envelope. If session creation
fails after a new account is inserted, registration rolls the user back before
returning `500` so the client can retry.

---

## 3. Workspaces

| Method | Path | Purpose |
|---|---|---|
| GET | `/workspaces` | List own + shared workspaces |
| POST | `/workspaces` | Create `{ title, research_domain, research_question, description?, keywords?, objectives? }` |
| GET | `/workspaces/:id` | Details + progress counters (papers, concepts, experiments, plans) |
| PATCH | `/workspaces/:id` | Update editable fields |
| DELETE | `/workspaces/:id` | Owner only; cascades per `DATABASE.md` |

---

## 4. Research Planning

| Method | Path | Purpose |
|---|---|---|
| POST | `/workspaces/:id/research-plan` | Generate plan from research question → 202 job (`research_planning` agent). Emits `research-plan-v1.0` |
| GET | `/workspaces/:id/research-plan` | Latest approved plan |
| PATCH | `/workspaces/:id/research-plan` | User edits queries/concepts before retrieval (required control, PRD §FR-03) |

---

## 5. Literature Discovery

| Method | Path | Purpose |
|---|---|---|
| POST | `/workspaces/:id/literature/search` | `{ queries[], filters{year_from, year_to, venue?, method?} }` → synchronous fan-out (OpenAlex/S2/Crossref/arXiv), deduped, ranked with `relevance_explanation` and provider attribution |
| GET | `/workspaces/:id/literature` | Saved collection (`workspace_papers` + joined `papers` + sources) |
| POST | `/workspaces/:id/literature/add` | `{ paper_id }` or inline metadata → canonicalize + link; idempotent on `(workspace_id, paper_id)` |
| DELETE | `/workspaces/:id/literature/:paperId` | Unlink from workspace (canonical paper survives) |
| POST | `/workspaces/:id/literature/expand` | 202 job: citation expansion to bounded depth, new papers appended with `relationship_type: cites` |

Dedup key order: DOI → normalized title + authors + year. Missing metadata is returned as absent, never synthesized.

---

## 6. Documents

| Method | Path | Purpose |
|---|---|---|
| POST | `/workspaces/:id/documents` | Multipart PDF upload (50 MB cap, magic-byte check) **or** `{ source_url }` for OA fetch → 202 ingestion job |
| GET | `/documents/:id` | Metadata + `processing_status` + `extraction_version` |
| GET | `/documents/:id/status` | Lightweight poll: status + stage + error |
| GET | `/documents/:id/content` | Extracted structure: sections, chunks with page/section, tables/figures, equations |

---

## 7. Paper Analysis (sync RAG, streamed)

| Method | Path | Purpose |
|---|---|---|
| POST | `/papers/:id/analyze` | 202 job: overview + technical + beginner + critical + methodology passes (`paper_understanding` agent) |
| POST | `/papers/:id/explain` | Streamed SSE: `{ question, mode: overview\|technical\|beginner\|critical\|methodology, chunk_ids? }` → answer + `evidence[]` with page/section/quotes |
| POST | `/papers/:id/questions` | Alias for follow-up turns (keeps conversation scope server-side) |
| GET | `/papers/:id/analysis` | Cached analysis + verification states |

Every factual answer includes `evidence[]` or an explicit "no evidence found" flag; `classification` travels with each asserted span.

---

## 8. Knowledge Base

| Method | Path | Purpose |
|---|---|---|
| GET | `/workspaces/:id/concepts` | List concepts + categories + classifications |
| POST | `/workspaces/:id/concepts` | Create `{ name, description?, category }` (manual → provenance `manual`) |
| PATCH | `/concepts/:id` | Edit / reclassify |
| GET | `/workspaces/:id/knowledge-graph` | Nodes (concepts + papers) + edges with `relationship_type` + `evidence_status` |
| POST | `/workspaces/:id/knowledge-graph/relationships` | Create edge `{ source_id, target_id, relationship_type }`; AI-suggested vs user-confirmed distinguished |

---

## 9. Experiments & Reproducibility

| Method | Path | Purpose |
|---|---|---|
| POST | `/workspaces/:id/experiments/extract` | 202 job (`methodology` agent) → `methodology-v1.0` per paper, with `missing` slots explicit |
| GET | `/workspaces/:id/experiments` | List with per-experiment completeness summary |
| GET | `/experiments/:id` | Full extraction + evidence links |
| PATCH | `/experiments/:id` | User corrections (writes `user_provided` evidence) |
| GET | `/experiments/:id/graph` | `experiment-graph-v1.0` |
| PUT | `/experiments/:id/graph` | Save graph (validates node/edge vocabularies; returns advisory validation issues, never rejects for incompleteness) |
| POST | `/experiments/:id/reproducibility-plan` | 202 job (`experiment_planning` agent) → `reproducibility-plan-v1.0` |
| GET | `/experiments/:id/reproducibility-plan` | Latest plan with per-section `status` |
| PATCH | `/experiments/:id/reproducibility-plan` | User edits section bodies/statuses |
| GET | `/experiments/:id/export` | `?format=markdown\|json\|yaml` — missing sections rendered as callouts |

---

## 10. Jobs

| Method | Path | Purpose |
|---|---|---|
| GET | `/jobs/:id` | `{ job_id, agent_type, status, stage, error?, token_usage? }` — mirrors `agent_runs` |
| POST | `/jobs/:id/cancel` | Cancel before next stage boundary |

---

## 11. Worked Example — job lifecycle

```jsonc
// POST /workspaces/:id/documents → 202
{ "job_id": "3fa85f64-5717-4562-b3fc-2c963f66afa6", "status": "queued", "message": "Document processing has started." }
// GET /jobs/3fa85f64-… → 200
{ "data": { "job_id": "3fa85f64-…", "agent_type": "ingestion", "status": "processing", "stage": "grobid_parse", "error": null } }
```

---

## 12. Acceptance Checklist

- [ ] Every route in §2–§10 implemented with auth + membership checks.
- [ ] All 202 routes return a pollable job; no synchronous LLM extraction exceeds the 500 ms P95 API budget by blocking.
- [ ] Schema-invalid AI output is 422-logged and never persisted.
- [ ] Exports preserve source ids and evidence references.
