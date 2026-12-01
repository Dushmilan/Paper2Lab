# PROGRESS — Paper2Lab Build Tracker

Spec docs (`docs/PRD.md` + six design docs) are approved and committed. Code slices below follow `docs/IMPLEMENTATION_PLAN.md` order. Status values: Not Started / In Progress / Implemented / Tested / Blocked.

---

## Spec docs — Status: Tested
- Implementation: PRD saved; EVIDENCE_SCHEMA, DATABASE, ARCHITECTURE, API, AGENT_DESIGN, IMPLEMENTATION_PLAN drafted and cross-checked (model names, schema versions, table names, routes consistent).
- Files: `docs/PRD.md`, `docs/EVIDENCE_SCHEMA.md`, `docs/DATABASE.md`, `docs/ARCHITECTURE.md`, `docs/API.md`, `docs/AGENT_DESIGN.md`, `docs/IMPLEMENTATION_PLAN.md`
- Tests: cross-doc grep checks (no Llama/qwen refs; schema versions match; `/api/v1` + table names consistent) → pass.
- Limitations: detail expands during slice builds; golden fixtures not yet created.
- Remaining: none for specs.

## Slice 0 — Scaffolding — Status: Not Started
- Implementation: —
- Files: —
- Tests: —
- Limitations: —
- Remaining: monorepo + pnpm, web/api/ai skeletons, docker-compose (postgres, redis, qdrant, minio, grobid), `0001_init.sql`, `.env.example`, CI smoke.

## Slice 1 — Auth + Workspaces — Status: Not Started
- Implementation: —
- Files: —
- Tests: —
- Limitations: —
- Remaining: register/login/logout/me, Redis sessions, workspace CRUD + members, dashboard shell, isolation tests.

## Slice 2 — Literature Discovery — Status: Not Started
- Implementation: —
- Files: —
- Tests: —
- Limitations: —
- Remaining: research-plan endpoints, 4 provider adapters, dedup + ranking, save/remove/expand, literature UI.

## Slice 3 — PDF Ingestion — Status: Not Started
- Implementation: —
- Files: —
- Tests: —
- Limitations: —
- Remaining: MinIO upload/OA fetch, GROBID + PyMuPDF + Tesseract, chunking, bge-small-en-v1.5 → Qdrant, resumable jobs.

## Slice 4 — Evidence + Paper Tutor — Status: Not Started
- Implementation: —
- Files: —
- Tests: —
- Limitations: —
- Remaining: claims/evidence writes, validation gate, 5 explanation modes, streamed RAG, evidence-to-page reader.

## Slice 5 — Knowledge Acquisition — Status: Not Started
- Implementation: —
- Files: —
- Tests: —
- Limitations: —
- Remaining: concept/relationship extraction, literature graph, knowledge map UI, learning pathways.

## Slice 6 — Methodology Extraction — Status: Not Started
- Implementation: —
- Files: —
- Tests: —
- Limitations: —
- Remaining: methodology-v1.0 per paper, missing-parameter detection, cross-paper comparison.

## Slice 7 — Experiment Design + Reproducibility — Status: Not Started
- Implementation: —
- Files: —
- Tests: —
- Limitations: —
- Remaining: experiment graph editor, plan generation, Markdown/JSON/YAML exports, notes, E2E CBCT walkthrough.
