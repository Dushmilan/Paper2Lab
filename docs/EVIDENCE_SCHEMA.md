# EVIDENCE_SCHEMA — Paper2Lab Core Data Contracts

**Version:** 1.0
**Status:** Approved for implementation
**Parents:** `docs/PRD.md` §7 (Evidence and Provenance Architecture), §6.2 (Agent Execution Model), §9 (Database Design)
**Referenced by:** `DATABASE.md`, `ARCHITECTURE.md`, `API.md`, `AGENT_DESIGN.md`, `IMPLEMENTATION_PLAN.md`

This document is the single source of truth for every structured artifact the AI produces. If a field is not defined here, it must not be persisted as scientific data.

---

## 1. Design Principles

1. **Evidence-first.** No claim is stored without a classification and, where the source exists, a pointer to the exact chunk(s) it came from.
2. **Never silent.** Missing information is `missing`, not null-without-meaning. Guesses are `inferred`, never `explicit`.
3. **Provenance is mandatory.** Every claim and every extraction records *which* model, *which* prompt, and *which* pipeline version produced it.
4. **Contradictions are preserved, not resolved.** Two sources that disagree both survive, linked, flagged.
5. **Versioned schemas.** Every AI-generated artifact carries a `schema_version` so prompts and parsers can evolve without corrupting old data.
6. **No calibrated probabilities.** We do not store LLM "confidence scores" as scientific truth. Verification state (see §4) is the only trust signal.

---

## 2. Claim Classification Taxonomy

Every `claims` row and every structured field that carries a scientific assertion uses exactly one of these values (PRD §7.1, §FR-06):

| Value | Meaning | When to use |
|---|---|---|
| `explicit` | Directly stated in the publication | The quote/section says it verbatim or with only trivial paraphrase |
| `inferred` | Reasonably derived from published information | Synthesis across sentences, arithmetic over reported numbers, standard-domain implication — must still cite supporting evidence |
| `missing` | Sought but not found in the available document | Extraction target was looked for (e.g. learning rate) and is absent; `evidence_ids` is empty |
| `contradictory` | Different sections or sources conflict | Set on the *claim group*, never silently pick one side (see §6) |

Rules:

- The AI must never emit `explicit` for content it composed. When in doubt, `inferred`.
- `missing` is a first-class result, not a failure. The methodology extractor and reproducibility planner depend on it.
- Frontend must render the four states distinctly (badge colour + tooltip); `inferred` content must never look identical to `explicit`.

---

## 3. Evidence Record

One evidence row = one verifiable anchor into a processed document (maps to `evidence` table, PRD §9.1).

```jsonc
{
  "id": "uuid",
  "workspace_id": "uuid",
  "document_id": "uuid",
  "chunk_id": "uuid",          // FK → document_chunks.id; null only when the claim is about metadata (e.g. DOI from Crossref), never for PDF-derived claims
  "page_number": 4,            // 1-based PDF page; null when source is not paginated (e.g. HTML abstract)
  "section_name": "Methodology",
  "quoted_text": "The proposed architecture incorporates residual connections...",
  "evidence_type": "quote",    // quote | table_cell | figure_caption | metadata | user_provided
  "created_at": "2026-12-01T00:00:00Z"
}
```

Requirements:

- `quoted_text` is verbatim source text, max 1000 chars, never AI-paraphrased.
- `section_name` uses the normalized section vocabulary from ingestion (`abstract | introduction | related_work | methodology | experiments | results | discussion | limitations | conclusion | references | appendix | other`).
- Page numbers refer to the stored PDF, not the publisher's printed pagination. The paper reader uses them for click-to-navigate.
- `user_provided` type covers supervisor/student corrections and manual node edits — these are evidence too, attributed to the user id in `agent_runs` / audit log.

### 3.1 Chunk contract (what evidence points at)

`document_chunks` rows (produced by GROBID + PyMuPDF pipeline, see `ARCHITECTURE.md`):

```jsonc
{
  "id": "uuid",
  "document_id": "uuid",
  "chunk_index": 45,
  "page_number": 4,
  "section_name": "methodology",
  "content": "chunk text, ~500-800 tokens, sentence-aligned…",
  "metadata": {
    "grobid_tei_node": "body/div[3]/p[2]",
    "bbox": [72.0, 144.5, 523.0, 210.0],
    "has_equation": true,
    "equation_original": "x_{t+1} = x_t - η∇L",
    "needs_ocr": false
  }
}
```

---

## 4. Verification States

Stored on `claims.verification_status` and surfaced in the UI (PRD §7.4). This is a workflow state, not a probability:

| State | Meaning |
|---|---|
| `evidence_found` | At least one evidence row directly supports the claim |
| `partially_supports` | Evidence is related but does not fully establish the claim (e.g. architecture described, exact layer count absent) |
| `insufficient` | Only weak/indirect evidence; treat as lead, not fact |
| `conflicting` | Two or more evidence rows disagree (links to §6 handling) |
| `not_verified` | No evidence check has run yet (default for freshly extracted claims before validation pass) |

Transition rule: the evidence-validation step in every agent pipeline (`AGENT_DESIGN.md`) moves claims from `not_verified` to one of the other four. Nothing ships to the UI as verified without that pass.

---

## 5. Provenance Block

Every claim group and every versioned artifact embeds or references:

```jsonc
{
  "extraction_model": "openai/gpt-oss-120b",
  "model_provider": "groq",
  "prompt_name": "methodology_extract",
  "prompt_version": "v1.3.0",
  "pipeline_version": "ingest-v1.0 / extract-v1.0",
  "extracted_at": "2026-12-01T00:00:00Z",
  "source_document_version": "sha256:…",
  "agent_run_id": "uuid"   // FK → agent_runs.id, carries token usage + duration
}
```

`prompt_version` is the git tag of the prompt template in `services/ai/agents/prompts/`. Changing a prompt without bumping the version is a defect. `agent_runs` stores the full input/output references so any artifact can be replayed for audit (see `DATABASE.md`).

---

## 6. Contradiction Handling

When two publications — or two sections of one publication — disagree:

1. Create/keep **both** claims, each with its own evidence.
2. Set both claims' `classification` to `contradictory` and `verification_status` to `conflicting`.
3. Insert a `claim_evidence`-style link row (or `paper_relationships` row of type `contradicts` — see `DATABASE.md`) joining them with a machine-written `relationship_explanation` that quotes both sides.
4. UI shows a "conflicting evidence" banner; the user picks which to carry into the experiment plan, or carries both. The AI never picks silently.

---

## 7. Versioned JSON Schemas

All schemas live in `packages/schemas/` and are validated server-side before persistence. `schema_version` format: `name-v<major>.<minor>` (major = breaking).

### 7.1 Research plan — `research-plan-v1.0`

Produced by the Research Planning Agent (`AGENT_DESIGN.md`), editable by the user before retrieval:

```jsonc
{
  "schema_version": "research-plan-v1.0",
  "research_topic": "CBCT image denoising",
  "domain": "Medical Imaging",
  "concepts": ["Image denoising", "Self-supervised learning"],
  "methods": ["Noise2Noise", "Convolutional Neural Networks"],
  "search_queries": [
    { "query": "CBCT image denoising deep learning", "rationale": "Broad recall over modality + task" },
    { "query": "Self-supervised medical image denoising", "rationale": "Captures Noise2Void-style methods" }
  ],
  "objectives": ["Improve denoising quality", "Reduce compute"],
  "excluded_directions": []
}
```

### 7.2 Methodology extraction — `methodology-v1.0`

One per (paper, extraction run). Every leaf carries classification + evidence (PRD §FR-09):

```jsonc
{
  "schema_version": "methodology-v1.0",
  "experiment_id": "uuid",
  "source_paper_id": "uuid",
  "objective":       { "value": "Evaluate denoising performance", "classification": "explicit", "evidence_ids": ["uuid"] },
  "methodology":     { "value": "Self-supervised denoising",       "classification": "explicit", "evidence_ids": ["uuid"] },
  "dataset":         { "value": null, "classification": "missing", "evidence_ids": [] },
  "model_architecture": { "value": "U-Net variant", "classification": "inferred", "evidence_ids": ["uuid"] },
  "hyperparameters": {
    "learning_rate": { "value": null, "classification": "missing", "evidence_ids": [] },
    "optimizer":     { "value": "Adam", "classification": "explicit", "evidence_ids": ["uuid"] },
    "batch_size":    { "value": null, "classification": "missing", "evidence_ids": [] }
  },
  "evaluation_metrics": [
    { "name": "PSNR", "classification": "explicit", "evidence_ids": ["uuid"] }
  ],
  "hardware":   { "value": null, "classification": "missing", "evidence_ids": [] },
  "software":   { "value": "PyTorch", "classification": "explicit", "evidence_ids": ["uuid"] },
  "limitations": [
    { "value": "No ablation on loss terms", "classification": "inferred", "evidence_ids": ["uuid"] }
  ]
}
```

Validation rules: `classification: explicit|inferred` requires non-empty `evidence_ids`; `missing` requires empty `evidence_ids` and null value; unknown enum values reject the whole artifact (no partial writes).

### 7.3 Experiment graph — `experiment-graph-v1.0`

Node/edge vocabulary is closed (PRD §FR-10). Node `provenance` is one of `explicit | inferred | manual | unverified`:

```jsonc
{
  "schema_version": "experiment-graph-v1.0",
  "nodes": [
    { "id": "n1", "node_type": "input_dataset", "title": "LDCT projections",
      "description": "…", "position": { "x": 0, "y": 0 },
      "properties": { "modality": "CBCT" },
      "provenance": "explicit", "evidence_ids": ["uuid"], "note_ids": [] }
  ],
  "edges": [
    { "id": "e1", "source_node_id": "n1", "target_node_id": "n2", "relationship_type": "input_to" }
  ]
}
```

Allowed `node_type`: `research_objective | input_dataset | preprocessing | algorithm | mathematical_model | model_configuration | training_process | evaluation | output | baseline | hardware | limitation`.
Allowed `relationship_type`: `input_to | processes | depends_on | produces | evaluated_by | compared_against | requires | derived_from`.
Graph validation (disconnected nodes, missing inputs, missing evaluation, unspecified params) runs on save; results are advisory, never auto-"fix" the graph.

### 7.4 Reproducibility plan — `reproducibility-plan-v1.0`

```jsonc
{
  "schema_version": "reproducibility-plan-v1.0",
  "title": "CBCT denoising replication",
  "sections": {
    "objective":      { "body": "…", "status": "source_verified" },
    "hypothesis":     { "body": "…", "status": "user_specified" },
    "datasets":       { "body": "…", "status": "missing" },
    "preprocessing":  { "body": "…", "status": "inferred" },
    "methodology":    { "body": "…", "status": "source_verified" },
    "model_architecture": { "body": "…", "status": "source_verified" },
    "mathematics":    { "body": "…", "status": "needs_verification" },
    "hyperparameters":{ "body": "…", "status": "missing" },
    "hardware":       { "body": "…", "status": "missing" },
    "software":       { "body": "…", "status": "source_verified" },
    "evaluation":     { "body": "…", "status": "source_verified" },
    "baselines":      { "body": "…", "status": "inferred" },
    "expected_outputs": { "body": "…", "status": "user_specified" },
    "open_questions": { "body": "…", "status": "missing" },
    "limitations":    { "body": "…", "status": "inferred" }
  },
  "source_links": [{ "section": "datasets", "evidence_ids": ["uuid"] }]
}
```

Parameter `status` enum: `source_verified | user_specified | inferred | missing | needs_verification`. Export renders `missing` sections as explicit callouts, never silently dropped (Markdown / JSON / YAML — see `API.md`).

---

## 8. Schema Evolution Policy

- Additive minor changes (new optional field) → bump minor, old readers ignore it.
- Any rename, removal, or enum change → bump major, add a migration note in this file, and keep the old validator for reading historical artifacts.
- Prompt changes that alter output shape require a matching schema major bump — prompt version and schema version move together.

---

## 9. Acceptance Checklist (for reviewers)

- [ ] Every persisted claim has classification + provenance.
- [ ] `explicit`/`inferred` without evidence is rejected by validators.
- [ ] `missing` is representable and rendered in every UI surface and export.
- [ ] Contradictions produce two linked claims, never one overwritten.
- [ ] No raw LLM output reaches Postgres without schema validation.
- [ ] `agent_runs` can replay any artifact's model/prompt/inputs.
