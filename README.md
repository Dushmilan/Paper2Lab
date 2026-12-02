<div align="center">

# Paper2Lab

**From research question to reproducible experiment plan — with evidence for every claim.**

[![Specs](https://img.shields.io/badge/specs-7_docs_approved-blue?style=flat-square)](docs/PRD.md)
[![Stack](https://img.shields.io/badge/stack-Go_%2B_Python_%2B_Next.js-000000?style=flat-square)](docs/ARCHITECTURE.md)
[![LLM](https://img.shields.io/badge/LLM-Groq_free_tier-ff4b4b?style=flat-square)](docs/AGENT_DESIGN.md)
[![Evidence](https://img.shields.io/badge/integrity-evidence_first-green?style=flat-square)](docs/EVIDENCE_SCHEMA.md)
[![Status](https://img.shields.io/badge/slice_0-not_started-yellow?style=flat-square)](PROGRESS.md)

*Built for early-stage researchers — initial deployment target: MARC, University of Peradeniya.*

[Product Spec](docs/PRD.md) · [Architecture](docs/ARCHITECTURE.md) · [API Contracts](docs/API.md) · [Agent Design](docs/AGENT_DESIGN.md) · [Build Plan](docs/IMPLEMENTATION_PLAN.md) · [Progress](PROGRESS.md)

</div>

---

## Table of Contents

- [Why Paper2Lab](#why-paper2lab)
- [How It Works](#how-it-works)
- [Key Capabilities](#key-capabilities)
- [Architecture](#architecture)
- [Tech Stack](#tech-stack)
- [Repository Structure](#repository-structure)
- [Documentation](#documentation)
- [Getting Started](#getting-started)
- [Configuration](#configuration)
- [API Overview](#api-overview)
- [Integrity Guarantees](#integrity-guarantees)
- [Roadmap](#roadmap)
- [Contributing](#contributing)

---

## Why Paper2Lab

Early-stage researchers face a compounding problem: literature is scattered across databases, papers assume missing mathematical foundations, methodologies hide critical parameters, and generic AI tools fill gaps with confident fabrications.

Paper2Lab is not a chatbot over PDFs. It builds a **structured, traceable representation of research knowledge** — every extraction linked to the exact page, section, and quote it came from, every gap explicitly marked instead of imagined.

```
Research Problem → Literature Discovery → Paper Understanding →
Knowledge Mapping → Methodology Extraction → Experiment Design →
Reproducibility Planning
```

## How It Works

1. **Ask a research question.** The research-planning agent expands it into concepts, synonyms, methods, and 3–8 provider queries — you approve or edit before anything is retrieved.
2. **Discover real literature.** The API fans out to OpenAlex, Semantic Scholar, Crossref, and arXiv concurrently, normalizes, deduplicates (DOI → title/authors/year), and ranks with human-readable relevance explanations.
3. **Ingest deeply.** Uploaded or open-access PDFs flow through GROBID (structure) + PyMuPDF (page/coordinate fidelity) + Tesseract (scanned fallback), are chunked with provenance, embedded locally, and indexed per workspace.
4. **Understand with receipts.** The paper tutor streams answers in five modes — overview, technical, beginner, critical, methodology — each factual span carrying its classification and page-anchored evidence.
5. **Map and extract.** Concepts, prerequisites, and paper relationships form an interactive graph; methodology extraction surfaces datasets, hyperparameters, hardware, and metrics — flagging what's **missing** as a first-class result.
6. **Design reproducibly.** Compose an experiment graph from validated vocabularies, generate a reproducibility plan with per-section verification statuses, and export to Markdown, JSON, or YAML with source links intact.

## Key Capabilities

| Capability | What you get |
|---|---|
| **Literature discovery** | Multi-provider fan-out, cross-provider dedup, relevance explanations, citation-expansion jobs, provider attribution on every result |
| **Paper tutor** | 5 explanation modes over workspace-scoped RAG (top-k 8), streamed via SSE, cross-paper questions across up to 3 papers with per-paper attribution |
| **Evidence-anchored reader** | Click any evidence badge → jump to the exact PDF page/section/quote; `explicit` and `inferred` rendered distinctly, never conflated |
| **Knowledge graph** | Concepts + papers as nodes, typed edges (`requires_prerequisite`, `extends`, `evaluated_using`, …); AI-suggested edges stay `inferred` until confirmed or corroborated |
| **Methodology extraction** | `methodology-v1.0` per paper: objective, architecture, math, datasets, preprocessing, hyperparameters, hardware, software, metrics, baselines, results, limitations |
| **Missing-parameter detection** | Absent learning rates, batch sizes, splits, hardware surface as `missing` rows in the designer and plan — the flagship feature, not an edge case |
| **Reproducibility planning** | `experiment-graph-v1.0` + `reproducibility-plan-v1.0` with per-section statuses (`source_verified`, `user_specified`, `inferred`, `missing`, `needs_verification`); advisory validation, never false claims of reproducibility |

## Architecture

One local-first compose stack per user — local install *is* the production topology. Go owns requests, auth, persistence, and orchestration. Python owns everything numerical: ingestion, embeddings, retrieval, and LLM reasoning.

```mermaid
flowchart TB
    U([Researcher]) --> WEB[Next.js<br/>apps/web]
    WEB <-->|REST + SSE| API[Go API · chi + pgx<br/>services/api]
    API --> PG[(Postgres 16<br/>source of truth)]
    API --> RD[(Redis<br/>sessions + jobs)]
    API --> M[(MinIO<br/>PDF bytes)]
    API -->|sync| AI[Python AI · FastAPI<br/>services/ai]
    API -->|async jobs| RD
    RD --> W[Python Workers<br/>same image]
    AI --> GQ[Groq<br/>gpt-oss-120b / 20b]
    W --> GQ
    AI --> QD[(Qdrant<br/>workspace vectors)]
    W --> QD
    AI --> GR[GROBID<br/>TEI structure]
    W --> GR
    API -->|adapters| OA[OpenAlex · S2 · Crossref · arXiv]
```

**Request patterns:** interactive RAG is synchronous and streamed (Go → Python → Groq → SSE relay); heavy pipelines (ingestion, extraction, plans) are asynchronous Redis jobs with resumable, idempotent stages; literature search is synchronous fan-out with async citation expansion. Full detail in [`docs/ARCHITECTURE.md`](docs/ARCHITECTURE.md).

**Groq free-tier budget strategy:** heavy reasoning (methodology, critical analysis, planning) routes to `openai/gpt-oss-120b`; high-volume light work (scoring, tagging, expansions, overviews) routes to `openai/gpt-oss-20b` — doubling the effective budget since limits are per model (30 RPM / 1,000 RPD / 8K TPM / 200K TPD). Embeddings are fully local (`BAAI/bge-small-en-v1.5`), zero API cost. Workers self-throttle on 429 and requeue — jobs are never dropped.

## Tech Stack

| Layer | Technology | Location |
|---|---|---|
| Frontend | Next.js 15, shadcn/ui, React Flow | `apps/web` |
| API | Go 1.23, chi, pgx, Argon2id | `services/api` |
| AI service + workers | Python 3.12, FastAPI, sentence-transformers, PyMuPDF, Tesseract | `services/ai` |
| LLM | Groq (`openai/gpt-oss-120b` · `openai/gpt-oss-20b`), OpenAI-compatible endpoint | `services/ai/providers` |
| Vectors | Qdrant, workspace-scoped collections, 384-dim local embeddings | compose `qdrant` |
| PDF structure | GROBID (TEI) | compose `grobid` |
| Source of truth | PostgreSQL 16 (+ pg_trgm, citext, pgcrypto) | compose `postgres` |
| Ephemeral state | Redis 7 (sessions, queues, rate-limit counters) | compose `redis` |
| Object store | MinIO (S3-compatible PDF bytes) | compose `minio` |
| Package management | pnpm workspaces (no Turborepo) | `pnpm-workspace.yaml` |

Deliberately omitted from MVP: Kubernetes, Turborepo, graph DB, per-agent microservices, auto-execution, multi-tenant billing. Each omission is reversible behind a documented bottleneck — see [`docs/ARCHITECTURE.md §8`](docs/ARCHITECTURE.md).

## Repository Structure

```
Paper2Lab/
├── apps/web/               # Next.js frontend (Slice 0+)
├── services/
│   ├── api/                # Go API — auth, workspaces, literature adapters, jobs (Slice 0+)
│   └── ai/                 # FastAPI + workers — ingestion, RAG, agents, prompts/registry.yaml
├── packages/schemas/       # Canonical JSON Schemas (research-plan, methodology, graphs, plans)
├── infrastructure/         # docker-compose.yml, 0001_init.sql, .env.example, CI
├── docs/                   # PRD + 6 design docs (source of truth — see below)
├── .copilot/AGENTS.md      # Operating instructions for AI coding agents
├── PROGRESS.md             # Slice-by-slice build tracker
└── README.md               # This file
```

> Pre-Slice-0, only `docs/`, `PROGRESS.md`, `README.md`, and `.copilot/` exist. The tree above is the target the slices converge on.
> Slice 0 paths: compose file lives at repo-root `docker-compose.yml`; canonical migration is `services/api/migrations/0001_init.sql` (mounted into postgres); env template is `infrastructure/.env.example`.

## Documentation

Read in order. Code that contradicts these docs is a bug; docs that are wrong get updated in the same change.

| Document | Authority on |
|---|---|
| [`docs/PRD.md`](docs/PRD.md) | Product scope, users, functional requirements (§1–§21) |
| [`docs/EVIDENCE_SCHEMA.md`](docs/EVIDENCE_SCHEMA.md) | Claim taxonomy, evidence records, verification states, artifact schemas + evolution policy |
| [`docs/DATABASE.md`](docs/DATABASE.md) | Runnable DDL for all 19 entities, enums, indexes, triggers, access-control rule |
| [`docs/ARCHITECTURE.md`](docs/ARCHITECTURE.md) | Topology, sync/async flows, compose table, budget enforcement, job state machine, security |
| [`docs/API.md`](docs/API.md) | `/api/v1` contracts across 10 route groups, error/pagination/job conventions |
| [`docs/AGENT_DESIGN.md`](docs/AGENT_DESIGN.md) | 6 logical agents, model routing, 5-stage execution model, prompt standard |
| [`docs/IMPLEMENTATION_PLAN.md`](docs/IMPLEMENTATION_PLAN.md) | Slices 0–7, dependencies, test strategy, Definition of Done |
| [`PROGRESS.md`](PROGRESS.md) | Live build status per slice |
| [`.copilot/AGENTS.md`](.copilot/AGENTS.md) | Agent operating instructions, constraints, vocabulary |

## Getting Started

**Prerequisites:** Docker + Docker Compose, Node 22 + pnpm, Go 1.23, Python 3.12, and a free [Groq API key](https://console.groq.com).

```bash
# 1. Clone and configure (never commit real keys)
git clone https://github.com/Dushmilan/Paper2Lab.git
cd Paper2Lab
cp infrastructure/.env.example .env   # add your GROQ_API_KEY

# 2. Boot the full stack (Slice 0 delivers this)
docker compose up --build

# 3. Verify
curl localhost:8080/healthz   # api  → {"status":"ok"}
curl localhost:8000/healthz   # ai   → {"status":"ok"}
```

> **Current status (Dec 2026):** specification phase complete and reviewed. Slices 0–7 are queued — the compose stack, skeletons, and migration land in Slice 0.

## Configuration

All secrets flow through the environment. The stack refuses to boot with placeholder values.

| Variable | Purpose |
|---|---|
| `GROQ_API_KEY` | Your personal Groq key (free tier sufficient) |
| `POSTGRES_*` | Database credentials and DSN |
| `MINIO_*` | Object-store credentials |
| `SESSION_SECRET` | Cookie session signing secret (min 32 bytes) |

Each user runs their own stack with their own key — there is no shared-org budget logic in MVP. Full variable reference ships as `infrastructure/.env.example` in Slice 0.

## API Overview

Base path `/api/v1`. Success: `{ "data": …, "meta": { page, per_page, total } }`. Errors: `{ "error": { code, message, details } }`. Long-running work returns `202 { job_id, status: "queued" }` — poll `GET /jobs/:id`.

| Group | Highlights |
|---|---|
| Auth | `POST /auth/register · /login · /logout`, `GET /auth/me` (+ daily token usage) |
| Workspaces | CRUD + members; dashboard progress counters |
| Research planning | `POST /research-plan` (202 job) → `GET` latest → `PATCH` user edits pre-retrieval |
| Literature | Synchronous multi-provider `POST /search`, save/remove, async `POST /expand` |
| Documents | Multipart PDF upload (50 MB, magic-byte checked) or OA `source_url` → 202 ingestion job |
| Paper analysis | `POST /papers/:id/analyze` (202) · `POST /explain` (SSE stream, 5 modes) · `GET /analysis` |
| Knowledge | Concepts CRUD, knowledge-graph nodes/edges, relationship confirmation |
| Experiments | Methodology extraction, experiment graph (validated vocabularies), reproducibility plan + `GET /export?format=markdown\|json\|yaml` |
| Jobs | `GET /jobs/:id` (status/stage/error/tokens), `POST /jobs/:id/cancel` |

Workspace routes enforce membership — non-members receive `404` indistinguishably from missing resources. Schema-invalid AI output is rejected with `422` and never persisted. Complete contracts in [`docs/API.md`](docs/API.md).

## Integrity Guarantees

These are architectural invariants, not aspirations — enforced by validators, tests, and UI rendering alike:

1. **Evidence-first.** No factual claim is stored without a classification and, where a source exists, pointers to exact chunks.
2. **Missing is a result.** Sought-but-absent parameters are `missing` rows with empty evidence — the planner and designer depend on them.
3. **No fabricated references.** Papers, DOIs, and citations originate from providers or user uploads. Absent metadata stays absent.
4. **Contradictions preserved.** Conflicting sources both survive, linked and flagged — the system never silently picks a winner.
5. **Provenance mandatory.** Model, prompt version, and pipeline version travel with every artifact; any run replays from its `agent_runs` row.
6. **Never conflated.** `explicit` (stated) and `inferred` (derived) render distinctly in every surface; doubt defaults to `inferred`.
7. **Workspace isolation.** Membership is checked on every scoped route; exports carry source IDs and evidence references.

## Roadmap

Vertical slices in strict dependency order — one at a time, each meeting Definition of Done (backend + frontend + persistence + authz + errors + tests + docs) before the next begins.

| Slice | Scope | Status |
|---|---|---|
| 0 — Scaffolding | Monorepo, skeletons, compose stack, `0001_init.sql`, CI smoke | Not started |
| 1 — Auth + Workspaces | Sessions, workspace CRUD + members, dashboard | Not started |
| 2 — Literature Discovery | Research-plan flow, 4 provider adapters, dedup + ranking, literature UI — **delivers Phase 1** | Not started |
| 3 — PDF Ingestion | GROBID + PyMuPDF + Tesseract pipeline, chunking, local embeddings → Qdrant | Not started |
| 4 — Evidence + Paper Tutor | Claims/evidence writes, validation gate, 5-mode streamed tutor — **delivers Phase 2** | Not started |
| 5 — Knowledge Acquisition | Concept extraction, literature graph, knowledge-map UI, pathways | Not started |
| 6 — Methodology Extraction | `methodology-v1.0`, missing-parameter detection, comparison view — **delivers Phase 4** | Not started |
| 7 — Experiments + Reproducibility | Graph editor, plan generation, exports, E2E CBCT walkthrough — **delivers Phase 5** | Not started |

Live tracking in [`PROGRESS.md`](PROGRESS.md). No parallel slices until Slice 2 stabilizes `packages/schemas/`.

## Contributing

Human and agent contributors follow the same contract in [`.copilot/AGENTS.md`](.copilot/AGENTS.md):

- Work from `main` on `slice/<n>-<name>` branches, one slice at a time.
- Practice TDD for code slices (failing test → implementation → green); use cross-file consistency checks for docs.
- Update `PROGRESS.md` (Implementation / Files / Tests / Limitations / Remaining) in every change.
- Keep `docker compose up` green, never commit secrets, never ship placeholders as features.

---
<div align="center">

**Paper2Lab** — traceable research intelligence, from question to reproducible plan.

</div>
