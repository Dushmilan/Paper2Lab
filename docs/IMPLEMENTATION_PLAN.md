# IMPLEMENTATION_PLAN — Paper2Lab Build Order

**Version:** 1.0
**Status:** Approved for execution
**Parents:** `docs/PRD.md` §15 + §21, plus `EVIDENCE_SCHEMA.md`, `DATABASE.md`, `ARCHITECTURE.md`, `API.md`, `AGENT_DESIGN.md`

One vertical slice at a time, in PRD §21.2 order. Each slice is integrated, tested, and documented before the next begins. No slice is "done" until PRD §21.5 Definition of Done is met.

---

## 1. Global Rules

- **Repo layout** per PRD §19 (`apps/web`, `services/api`, `services/ai`, `packages/schemas`, `infrastructure/`, `docs/`). pnpm workspaces, no Turborepo. Go uses chi + pgx. Python uses FastAPI + workers on Redis.
- **Restrictions** (PRD §21.3): no placeholders posing as features, no fake papers/DOIs/citations, no skipped provenance, no god-file agents, no provider coupling, no extra microservices, no auto-execution, no integrity shortcuts.
- **Progress tracking:** `PROGRESS.md` at repo root, updated per slice (statuses: Not Started / In Progress / Implemented / Tested / Blocked + implementation notes, files touched, tests, limitations, remaining work).
- **Definition of Done (per slice):** backend works, frontend integrated, data persisted, authorization enforced, error handling present, tests pass, docs updated, no critical integration failures.

---

## 2. Slice 0 — Scaffolding (prerequisite, ~days)

- Monorepo + pnpm workspaces; Next.js + shadcn/ui + React Flow shells; Go chi skeleton with `/healthz`; FastAPI skeleton with `/healthz`; `docker-compose.yml` (postgres, redis, qdrant, minio, grobid) + `.env.example`; `0001_init.sql` applied; CI running lint + unit stubs.
- **Deliverable:** `docker compose up` boots; web hits api hits postgres.
- **Tests:** compose smoke, migration up/down, auth-less health checks.

## 3. Slice 1 — Auth + Workspaces (PRD Phase 1 start)

- Register/login/logout/me, Argon2id, Redis sessions, HttpOnly cookies; workspace CRUD + members; workspace dashboard shell with progress counters.
- **Tests:** password hashing, session lifecycle, non-member 404 isolation, cascade delete.

## 4. Slice 2 — Literature Discovery (PRD Phase 1 end)

- Research-plan generate/edit endpoints; provider adapters (OpenAlex → Semantic Scholar → Crossref → arXiv); normalization + dedup (DOI → title/authors/year); ranking + explanations; save/remove/expand; literature UI with provider badges and relevance reasons.
- **Deliverable:** PRD Phase 1 — a workspace with real, deduplicated literature.
- **Tests:** adapter fixtures, dedup matrix (same paper, 3 providers → 1 row), ranking explanation presence, expand bounded-depth.

## 5. Slice 3 — PDF Ingestion (PRD Phase 2 start)

- Upload + OA fetch → MinIO; GROBID TEI + PyMuPDF pages/coords + Tesseract fallback; section normalization; chunking (~500–800 tokens, sentence-aligned) with page/section/bbox metadata; `bge-small-en-v1.5` embeddings → Qdrant (workspace-scoped); async job pipeline with resumable stages.
- **Tests:** fixture PDFs (clean, scanned, math-heavy); chunk provenance intact; kill-worker-mid-run resume; Tesseract fallback triggers correctly.

## 6. Slice 4 — Evidence + Paper Tutor (PRD Phase 2 end)

- `claims`/`evidence`/`claim_evidence` writes; evidence validation gate; five explanation modes over streamed RAG; click-evidence-to-page reader; explicit/inferred/missing badges.
- **Deliverable:** PRD Phase 2 — understandable papers with traceable evidence.
- **Tests:** golden-paper Q&A (answers cite correct pages), quote-mismatch demotion, "no evidence found" path, SSE streaming contract.

## 7. Slice 5 — Knowledge Acquisition (PRD Phase 3)

- Concept + relationship extraction; literature graph (papers as nodes, semantic edges with evidence); interactive knowledge map (React Flow); learning pathways; user confirm/edit of AI edges.
- **Tests:** prereq-chain fixture (e.g. PINNs → PDE → numerics); `inferred`-until-confirmed promotion; graph persistence round-trip.

## 8. Slice 6 — Methodology Extraction (PRD Phase 4)

- `methodology-v1.0` per paper; dataset/algorithm/param/metric/hardware extraction; **missing-parameter detection**; cross-paper comparison view (no cross-condition number equivalence).
- **Deliverable:** PRD Phase 4 — comparable, gap-surfaced methodologies.
- **Tests:** human-annotated fixture papers vs extraction (precision/recall on params; missing-detection accuracy); contradictory-sections fixture → two linked claims.

## 9. Slice 7 — Experiment Design + Reproducibility (PRD Phase 5)

- Editable experiment graph (closed vocabularies, advisory validation); reproducibility-plan generation with per-section statuses; Markdown/JSON/YAML exports with source links; notes + persistence.
- **Deliverable:** PRD Phase 5 — full workflow to an exportable plan. Triggers the PRD §16 end-to-end acceptance scenario (CBCT denoising walkthrough).
- **Tests:** graph save/load round-trip; export content parity (missing sections present as callouts); E2E walkthrough script green.

---

## 10. Slice Sequencing & Dependencies

```
0 → 1 → 2 → 3 → 4 → 5 → 6 → 7
        │         │         └── needs 4 (evidence) + 6 (methodologies)
        │         └──────────── needs 3 (chunks/vectors)
        └────────────────────── needs 1 (workspaces) + research-plan schema
```

No parallel slices until Slice 2 is merged — schemas (`packages/schemas/`) stabilize there.

---

## 11. Test Strategy (PRD §17, condensed)

- **Unit:** query parsing, normalization, dedup, chunking, schema validators, evidence linker, graph ops, authz.
- **Integration:** provider adapters (recorded fixtures), Go↔Python (HTTP + Redis), Postgres persistence, Qdrant retrieval, PDF pipeline, exports.
- **AI eval:** retrieval precision@K/recall, citation/page correctness, claim support rate, explicit/inferred accuracy, missing-param detection — against human-annotated fixtures, never LLM-judged-only.
- **User eval:** with MARC/Peradeniya undergraduates — time-to-papers, comprehension, plan usability.

---

## 12. PROGRESS.md Convention

```markdown
## Slice N — Title — Status: In Progress
- Implementation: …
- Files: …
- Tests: … (command → result)
- Limitations: …
- Remaining: …
```

One section per slice; statuses advance Not Started → In Progress → Implemented → Tested (Blocked with reason + unblock plan when stuck). A slice reaches Tested only when its §-listed tests ran green in-session.

---

## 13. Acceptance Checklist (whole plan)

- [ ] All six spec docs + PRD consistent (entity names, routes, schema versions).
- [ ] Slices 0–7 Tested in order; `PROGRESS.md` complete.
- [ ] PRD §16 CBCT walkthrough passes with zero fabricated references and all missing params marked.
- [ ] `docker compose up` from clean checkout reproduces the demo workspace from seed.
