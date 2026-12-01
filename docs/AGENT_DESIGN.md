# AGENT_DESIGN — Paper2Lab Logical Agents

**Version:** 1.0
**Status:** Approved for implementation
**Parents:** `docs/PRD.md` §6–§7, `docs/EVIDENCE_SCHEMA.md`, `docs/ARCHITECTURE.md`, `docs/API.md`

Six **logical** capabilities, not six LLM instances. One model interface, one prompt registry, two shipped models. Complexity without measurable benefit is a defect (PRD §6.1).

---

## 1. Model Routing

Provider interface (`services/ai/providers/`): `chat | structured_json | token_count | stream`, plus retry/timeout/backoff and usage reporting. Groq is the shipped default (`api.groq.com/openai/v1`); swapping providers is env-only.

| Agent | Model | Why |
|---|---|---|
| Research planning | `openai/gpt-oss-20b` | Query expansion is high-volume, low-reasoning; preserves 120b budget |
| Literature discovery (relevance scoring) | `openai/gpt-oss-20b` | Same — scoring dozens of candidates per search |
| Paper understanding (overview/beginner) | `openai/gpt-oss-20b` | Explanatory fluency is sufficient |
| Paper understanding (technical/critical/methodology) | `openai/gpt-oss-120b` | Assumption-checking and math need the stronger model |
| Knowledge extraction | `openai/gpt-oss-20b` | Candidate concepts/prereqs, validated downstream |
| Methodology extraction | `openai/gpt-oss-120b` | The flagship extraction; errors propagate to graphs and plans |
| Experiment planning | `openai/gpt-oss-120b` | Dependency reasoning + gap detection |

Limits respected per `ARCHITECTURE.md` §4: 30 RPM / 1,000 RPD / 8K TPM / 200K TPD **per model**; cached prompt tokens are free; workers self-throttle on 429.

Embeddings are never an LLM call: local `sentence-transformers / BAAI/bge-small-en-v1.5` → Qdrant.

---

## 2. Execution Model (every agent run)

```
Input → Context assembly → Task planning → Tool execution → Evidence retrieval
→ LLM reasoning → Structured-output validation → Evidence validation
→ Persistence → User presentation
```

1. **Context assembly** (RAG priorities, PRD §6.4): current question → selected paper → relevant chunks (Qdrant, workspace-filtered, top-k 8) → supporting evidence → workspace concepts → related papers → conversation history. The included chunk ids are recorded on the `agent_runs` row.
2. **LLM reasoning** with a versioned prompt (`prompts/<agent>/<task>-vX.Y.Z.md`): fixed preamble first (role + schema + rules), variable content last (cache-friendly).
3. **Structured-output validation:** `jsonschema` against `packages/schemas/`; reject-and-retry once with the validator error appended, then fail the job loudly — never persist invalid output.
4. **Evidence validation:** every `explicit`/`inferred` span must resolve to a real `chunk_id` in this workspace; quotes must substring-match the chunk; `missing` must have empty evidence. Violations fail the run.
5. **Persistence:** claims + evidence + artifact JSON in one Postgres transaction; vectors already in Qdrant.

---

## 3. The Six Agents

### 3.1 Research Planning Agent
- **In:** free-text research question. **Out:** `research-plan-v1.0` (concepts, synonyms, methods, 3–8 queries each with a rationale).
- Must not narrow the question silently: `excluded_directions` is explicit, user edits before retrieval (`PATCH /research-plan`).

### 3.2 Literature Discovery Agent
- Deterministic retrieval lives in Go (provider adapters). The agent's LLM role is bounded: query rewriting, relevance scoring with `relevance_explanation`, citation-edge labeling (`extends | same_method | …`) as `explicit | inferred`.
- Citation count is never the sole rank signal.

### 3.3 Paper Understanding Agent
- Five modes (`overview | technical | beginner | critical | methodology`), one prompt family with a mode block.
- Answers stream via SSE; each factual paragraph carries `{ classification, evidence_ids[] }` or a "no evidence found" flag.
- Cross-paper questions pull chunks from up to 3 workspace papers; every span is attributed per-paper.

### 3.4 Knowledge Extraction Agent
- Extracts concepts + math terms + methods; links prerequisites (`requires_prerequisite | application_of | extends | variation_of | mathematically_related | evaluated_using`).
- AI-suggested edges stay `inferred` until user confirm or second-paper corroboration promotes them. Learning pathway (definition → why it matters → prereqs → papers → equations → order) is generated per concept on demand.

### 3.5 Methodology Extraction Agent (flagship)
- Emits `methodology-v1.0` per paper: objective, method, architecture, math, datasets, preprocessing, hyperparameters, hardware, software, metrics, baselines, results, limitations — each leaf classified with evidence.
- **Missing-parameter detection** is the point: absent learning rate / batch size / hardware / dataset splits are `missing` rows, surfaced in the experiment designer and reproducibility plan — never filled by imagination.
- Cross-paper comparison aligns dimensions but refuses to equate numbers across differing conditions (warns in UI).

### 3.6 Experiment Planning Agent
- In: methodology artifacts + user decisions. Out: `experiment-graph-v1.0` + `reproducibility-plan-v1.0`.
- Validates graph (disconnected nodes, missing inputs/evaluation, unspecified params) as advisories. Statuses per section (`source_verified | user_specified | inferred | missing | needs_verification`). Never claims reproducibility — the plan is a scaffold, not a result.

---

## 4. Prompt Template Standard

```markdown
<!-- prompts/methodology/extract-v1.3.0.md — FIXED PREAMBLE (cached) -->
ROLE …
RULES: explicit-only-if-quoted; inferred-must-cite; missing-if-absent; schema-enclosed.
SCHEMA: <frozen methodology-v1.0 JSON Schema>
<!-- VARIABLE TAIL (uncached): paper chunks, workspace concepts -->
```

Registry file `prompts/registry.yaml` pins `prompt_name → version → schema_version → model`. Bumping a prompt that changes output shape requires a schema major bump (`EVIDENCE_SCHEMA.md` §8).

---

## 5. Token Budget Accounting

Every run writes `agent_runs.token_usage = { prompt_tokens, completion_tokens, cached_tokens, model }`. Daily per-model sums back the UI budget meter and the 429-throttle decisions. Background jobs yield to interactive traffic when either model's remaining budget drops below 10%.

---

## 6. Failure Modes

| Failure | Behaviour |
|---|---|
| Schema validation fails twice | Job `failed`, validator error stored, nothing persisted |
| Evidence quote mismatch | Claim demoted to `insufficient`, run flagged for review |
| Groq 429 / 5xx | Exponential backoff, job `retrying`, no user-visible data loss |
| Contradictory sources | Both claims kept, `conflicting`, linked (§6 of EVIDENCE_SCHEMA) |
| Empty retrieval (no chunks) | Answer "no evidence found in this workspace" — never a generic LLM answer presented as sourced |

---

## 7. File Layout (no god-file)

```
services/ai/
  app/          # FastAPI routes (ask, explain, stream)
  agents/       # planning|literature|understanding|knowledge|methodology|planning/ (one package each)
    prompts/    # versioned markdown templates + registry.yaml
  ingestion/    # grobid.py, pdfmeta.py (PyMuPDF), ocr.py (Tesseract), chunk.py
  extraction/   # validators + evidence checker
  retrieval/    # qdrant client, context assembler
  embeddings/   # sentence-transformers wrapper
  evidence/     # claim/evidence builders
  schemas/      # mirrored from packages/schemas (import, don't copy logic)
  providers/    # groq_openai.py + base interface
  tests/        # per-agent golden tests on fixture papers
```

---

## 8. Acceptance Checklist

- [ ] Each agent replays from its `agent_runs` row (model + prompt + inputs recoverable).
- [ ] Golden-paper tests: extraction matches human-annotated fixtures; missing params detected, not hallucinated.
- [ ] No prompt exists outside `prompts/` + registry; no raw LLM JSON reaches Postgres.
- [ ] 429 storm test: queue drains after limits reset with zero lost jobs.
