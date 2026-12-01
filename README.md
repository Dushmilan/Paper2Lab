# Paper2Lab — AI Research Discovery, Knowledge Acquisition & Experiment Design Platform

**Paper2Lab** helps early-stage researchers go from a research question to a reproducible experiment plan:

**Research Problem → Literature Discovery → Paper Understanding → Knowledge Mapping → Methodology Extraction → Experiment Design → Reproducibility Planning**

Built for undergraduates and research assistants (initial target: MARC, University of Peradeniya). Every AI-generated claim is traceable to its source — no fabricated papers, DOIs, or citations, ever.

---

## ✨ What it does

- **Literature discovery** — fan-out search across OpenAlex, Semantic Scholar, Crossref, arXiv with dedup + relevance explanations
- **Paper tutor** — 5 explanation modes (overview / technical / beginner / critical / methodology) with streamed RAG answers and page-level evidence badges
- **Knowledge mapping** — concepts, prerequisites, paper relationships as an interactive graph
- **Methodology extraction** — structured datasets, hyperparameters, hardware, metrics — with **missing-parameter detection** (absent ≠ imagined)
- **Experiment design** — editable experiment graph + reproducibility plan exports (Markdown / JSON / YAML)

## 🧱 Tech stack (local-first, free-tier)

| Layer | Choice |
|---|---|
| Frontend | Next.js + shadcn/ui + React Flow (`apps/web`) |
| API | Go + chi + pgx (`services/api`) |
| AI + workers | Python FastAPI + Redis queue (`services/ai`) |
| LLM | Groq free tier — `openai/gpt-oss-120b` (heavy) + `openai/gpt-oss-20b` (light), OpenAI-compatible `api.groq.com/openai/v1` |
| Embeddings | Local `BAAI/bge-small-en-v1.5` → Qdrant (zero API cost) |
| PDF | GROBID (TEI) + PyMuPDF (coords) + Tesseract fallback |
| Data | Postgres 16 (source of truth), Redis (sessions + jobs), MinIO (PDFs), Qdrant (vectors) |
| Infra | `docker compose up` — one compose stack + your own Groq key per user |

## 📚 Docs (source of truth)

| Doc | Contents |
|---|---|
| `docs/PRD.md` | Product spec — WHAT is built |
| `docs/EVIDENCE_SCHEMA.md` | Claim taxonomy (`explicit`/`inferred`/`missing`/`contradictory`), evidence records, versioned artifact schemas |
| `docs/DATABASE.md` | Runnable DDL — all tables, enums, indexes, RLS rule |
| `docs/ARCHITECTURE.md` | Service topology, sync/async flows, Groq budget strategy, job state machine |
| `docs/API.md` | `/api/v1` contracts for all 10 route groups |
| `docs/AGENT_DESIGN.md` | 6 logical agents, model routing, prompt standard |
| `docs/IMPLEMENTATION_PLAN.md` | Slices 0–7 build order, test strategy |
| `PROGRESS.md` | Build tracker — slice statuses |
| `.copilot/AGENTS.md` | Instructions for AI coding agents working in this repo |

Read them in that order. If code and docs disagree, the docs win until updated.

## 🚀 Quickstart (from Slice 0 onwards)

```bash
# 1. Configure — never commit real keys
cp .env.example .env   # add your GROQ_API_KEY

# 2. Boot the full stack (postgres, redis, qdrant, minio, grobid, api, ai, worker, web)
docker compose up --build

# 3. Check health
curl localhost:8080/healthz   # api
curl localhost:8000/healthz   # ai
```

> **Status (Dec 2026):** spec docs committed, Slices 0–7 not started. `docker compose` stack lands in Slice 0.

## 🛡️ Non-negotiable rules

1. **Evidence-first** — every factual claim carries `classification` + `evidence_ids[]`, or an explicit "no evidence found" flag.
2. **Missing is a result** — absent params are `missing` rows, never hallucinated.
3. **No fake references** — papers/DOIs/citations come from providers or user upload only.
4. **Contradictions preserved** — conflicting sources both survive, linked, flagged.
5. **Provenance mandatory** — model + prompt version + pipeline version on every artifact.
6. **Workspace isolation** — non-members get `404` (never `403`) on every workspace route.

## 🗺️ Roadmap

Slices build vertically in `IMPLEMENTATION_PLAN.md` order: `0 Scaffolding → 1 Auth+Workspaces → 2 Literature → 3 Ingestion → 4 Tutor → 5 Knowledge → 6 Methodology → 7 Experiments`. One slice at a time; each must meet Definition of Done before the next begins.

## 🤝 Contributing

See `.copilot/AGENTS.md` for agent/human workflow: branch per slice, update `PROGRESS.md`, TDD for code slices, `docker compose up` must stay green.
