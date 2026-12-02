# PROGRESS — Paper2Lab Build Tracker

Spec docs (`docs/PRD.md` + six design docs) are approved and committed. Code slices below follow `docs/IMPLEMENTATION_PLAN.md` order. Status values: Not Started / In Progress / Implemented / Tested / Blocked.

---

## Spec docs — Status: Tested
- Implementation: PRD saved; EVIDENCE_SCHEMA, DATABASE, ARCHITECTURE, API, AGENT_DESIGN, IMPLEMENTATION_PLAN drafted and cross-checked (model names, schema versions, table names, routes consistent).
- Files: `docs/PRD.md`, `docs/EVIDENCE_SCHEMA.md`, `docs/DATABASE.md`, `docs/ARCHITECTURE.md`, `docs/API.md`, `docs/AGENT_DESIGN.md`, `docs/IMPLEMENTATION_PLAN.md`
- Tests: cross-doc grep checks (no Llama/qwen refs; schema versions match; `/api/v1` + table names consistent) → pass.
- Limitations: detail expands during slice builds; golden fixtures not yet created.
- Remaining: none for specs.

## Slice 0 — Scaffolding — Status: Tested
- Implementation: monorepo (pnpm workspaces), Go chi `/healthz`+`/readyz` (refuses CHANGEME secrets), FastAPI `/healthz` + worker stub, Next.js status page (server-side api/ai checks), root `docker-compose.yml` (postgres/redis/qdrant/grobid + api/ai/worker/web), `services/api/migrations/0001_init.sql` verbatim from DATABASE.md §3, `infrastructure/.env.example`, CI smoke workflow.
- Files: `package.json`, `pnpm-workspace.yaml`, `pnpm-lock.yaml`, `docker-compose.yml`, `apps/web/` (page, layout, Dockerfile), `services/api/` (main, Dockerfile), `services/ai/` (app, worker, Dockerfile), `services/api/migrations/0001_init.sql`, `infrastructure/.env.example`, `infrastructure/postgres/seed.sql` (stub), `packages/schemas/` (stub), `scripts/smoke-slice-0.sh`, `.github/workflows/slice-0.yml`
- Tests: `bash scripts/smoke-slice-0.sh` → PASS on live stack (static checks + 8080/8000/3000); `go test ./...` 2/2 PASS; `pytest` 1/1 PASS; migration applies clean on postgres:16 with all 20 tables; clean `down` + `up --build` reproduces green smoke; `curl localhost:3000` shows api:ok ai:ok; `readyz` reports db:true.
- Limitations: minio service disabled — upstream `minio/minio` images gone from Docker Hub and quay.io needs auth (revisit pre-Slice-3: build-from-source or ARCHITECTURE.md amendment); grobid pinned `lfoppiano/grobid:0.8.2-crf` + `JAVA_OPTS -XX:-UseContainerSupport` (JDK cgroupv2 NPE workaround); Go 1.22 toolchain/image vs spec 1.23 (bump in Slice 1); `worker` exits 0 by design until Slice 3; host-port remap (`5433`/`6380`) needed only when another stack holds 5432/6379 — committed file keeps spec ports.
- Remaining: Slice 1 (auth + workspaces).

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
