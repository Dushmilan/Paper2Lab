# DATABASE — Paper2Lab Relational Schema

**Version:** 1.0
**Status:** Approved for implementation
**Parents:** `docs/PRD.md` §9, `docs/EVIDENCE_SCHEMA.md`
**Referenced by:** `ARCHITECTURE.md`, `API.md`, `AGENT_DESIGN.md`

PostgreSQL is the source of truth. No graph database (PRD §9.2). Qdrant holds vectors only; Redis holds jobs/sessions only; MinIO holds PDF bytes only. Everything queryable lives here.

---

## 1. Conventions

- PKs: `UUID DEFAULT gen_random_uuid()` everywhere. Extension `pgcrypto` required.
- Timestamps: `TIMESTAMPTZ NOT NULL DEFAULT now()`; `updated_at` maintained by trigger `set_updated_at()`.
- Flexible metadata: `JSONB NOT NULL DEFAULT '{}'` — never uncontrolled blobs; shapes are defined in `EVIDENCE_SCHEMA.md`.
- Enums: native Postgres enums (listed in §3). Changing an enum = migration + schema-version bump.
- Auth: every workspace-scoped row is reachable only through `workspace_members` membership checks in the Go API layer; RLS is not used (single app role + connection pool via pgx).
- Migrations: sequential SQL files in `services/api/migrations/` (`0001_init.sql`, …). No ORM auto-migrate in production.

---

## 2. Entity Map

PRD §9.1 entities, grouped by lifecycle: identity → workspace → literature → documents/evidence → knowledge → experiments → activity.

---

## 3. DDL (runnable — apply in order)

```sql
-- 0001_init.sql
CREATE EXTENSION IF NOT EXISTS pgcrypto;

-- ---------- enums ----------
CREATE TYPE workspace_role AS ENUM ('student', 'collaborator', 'supervisor', 'admin');
CREATE TYPE workspace_status AS ENUM ('active', 'archived');
CREATE TYPE paper_user_status AS ENUM ('saved', 'important', 'dismissed');
CREATE TYPE document_type AS ENUM ('pdf_upload', 'fetched_pdf', 'metadata_only');
CREATE TYPE processing_status AS ENUM ('queued', 'processing', 'completed', 'failed', 'retrying', 'cancelled');
CREATE TYPE claim_classification AS ENUM ('explicit', 'inferred', 'missing', 'contradictory');
CREATE TYPE verification_status AS ENUM ('evidence_found', 'partially_supports', 'insufficient', 'conflicting', 'not_verified');
CREATE TYPE evidence_kind AS ENUM ('quote', 'table_cell', 'figure_caption', 'metadata', 'user_provided');
CREATE TYPE concept_category AS ENUM ('concept', 'method', 'algorithm', 'mathematics', 'dataset', 'metric', 'other');
CREATE TYPE relation_evidence AS ENUM ('explicit', 'inferred', 'user_confirmed');
CREATE TYPE node_provenance AS ENUM ('explicit', 'inferred', 'manual', 'unverified');
CREATE TYPE plan_section_status AS ENUM ('source_verified', 'user_specified', 'inferred', 'missing', 'needs_verification');
CREATE TYPE agent_task_status AS ENUM ('queued', 'processing', 'completed', 'failed', 'retrying', 'cancelled');

CREATE OR REPLACE FUNCTION set_updated_at() RETURNS TRIGGER AS $$
BEGIN NEW.updated_at = now(); RETURN NEW; END; $$ LANGUAGE plpgsql;

-- ---------- identity ----------
CREATE TABLE users (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  email CITEXT UNIQUE NOT NULL,
  password_hash TEXT NOT NULL,
  display_name TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE TRIGGER trg_users_updated BEFORE UPDATE ON users FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- ---------- workspaces ----------
CREATE TABLE workspaces (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  owner_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  title TEXT NOT NULL,
  research_domain TEXT NOT NULL DEFAULT '',
  research_question TEXT NOT NULL DEFAULT '',
  description TEXT NOT NULL DEFAULT '',
  status workspace_status NOT NULL DEFAULT 'active',
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_workspaces_owner ON workspaces(owner_id);
CREATE TRIGGER trg_workspaces_updated BEFORE UPDATE ON workspaces FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE workspace_members (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  workspace_id UUID NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  role workspace_role NOT NULL DEFAULT 'collaborator',
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE (workspace_id, user_id)
);
CREATE INDEX idx_members_workspace ON workspace_members(workspace_id);

-- ---------- literature (canonical papers) ----------
CREATE TABLE papers (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  title TEXT NOT NULL,
  abstract TEXT NOT NULL DEFAULT '',
  doi TEXT,
  publication_year INT,
  venue TEXT NOT NULL DEFAULT '',
  publication_type TEXT NOT NULL DEFAULT '',
  canonical_url TEXT NOT NULL DEFAULT '',
  metadata JSONB NOT NULL DEFAULT '{}',
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE (doi)
);
CREATE INDEX idx_papers_year ON papers(publication_year);
CREATE INDEX idx_papers_title_trgm ON papers USING gin (title gin_trgm_ops); -- requires pg_trgm

CREATE TABLE paper_sources (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  paper_id UUID NOT NULL REFERENCES papers(id) ON DELETE CASCADE,
  provider TEXT NOT NULL,             -- openalex | semantic_scholar | crossref | arxiv
  external_id TEXT NOT NULL,
  source_url TEXT NOT NULL DEFAULT '',
  retrieved_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE (provider, external_id)
);
CREATE INDEX idx_sources_paper ON paper_sources(paper_id);

CREATE TABLE workspace_papers (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  workspace_id UUID NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
  paper_id UUID NOT NULL REFERENCES papers(id) ON DELETE CASCADE,
  relevance_score DOUBLE PRECISION NOT NULL DEFAULT 0,
  relevance_explanation TEXT NOT NULL DEFAULT '',
  user_status paper_user_status NOT NULL DEFAULT 'saved',
  added_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE (workspace_id, paper_id)
);
CREATE INDEX idx_wp_workspace ON workspace_papers(workspace_id);

-- ---------- documents & chunks ----------
CREATE TABLE documents (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  paper_id UUID NOT NULL REFERENCES papers(id) ON DELETE CASCADE,
  storage_key TEXT NOT NULL,          -- MinIO object key; '' when metadata_only
  document_type document_type NOT NULL,
  processing_status processing_status NOT NULL DEFAULT 'queued',
  extraction_version TEXT NOT NULL DEFAULT 'ingest-v1.0',
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_documents_paper ON documents(paper_id);
CREATE INDEX idx_documents_status ON documents(processing_status);

CREATE TABLE document_chunks (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  document_id UUID NOT NULL REFERENCES documents(id) ON DELETE CASCADE,
  chunk_index INT NOT NULL,
  page_number INT,
  section_name TEXT NOT NULL DEFAULT 'other',
  content TEXT NOT NULL,
  metadata JSONB NOT NULL DEFAULT '{}',
  UNIQUE (document_id, chunk_index)
);
CREATE INDEX idx_chunks_document ON document_chunks(document_id);

-- ---------- evidence & claims ----------
CREATE TABLE evidence (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  workspace_id UUID NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
  document_id UUID REFERENCES documents(id) ON DELETE SET NULL,
  chunk_id UUID REFERENCES document_chunks(id) ON DELETE SET NULL,
  page_number INT,
  section_name TEXT NOT NULL DEFAULT '',
  quoted_text TEXT NOT NULL,
  evidence_type evidence_kind NOT NULL DEFAULT 'quote',
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_evidence_workspace ON evidence(workspace_id);
CREATE INDEX idx_evidence_chunk ON evidence(chunk_id);

CREATE TABLE claims (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  workspace_id UUID NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
  paper_id UUID REFERENCES papers(id) ON DELETE SET NULL,
  content TEXT NOT NULL,
  classification claim_classification NOT NULL,
  verification_status verification_status NOT NULL DEFAULT 'not_verified',
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_claims_workspace ON claims(workspace_id);

CREATE TABLE claim_evidence (
  claim_id UUID NOT NULL REFERENCES claims(id) ON DELETE CASCADE,
  evidence_id UUID NOT NULL REFERENCES evidence(id) ON DELETE CASCADE,
  relationship_type TEXT NOT NULL DEFAULT 'supports',  -- supports | contradicts
  PRIMARY KEY (claim_id, evidence_id)
);

-- ---------- knowledge ----------
CREATE TABLE concepts (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  workspace_id UUID NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
  name TEXT NOT NULL,
  description TEXT NOT NULL DEFAULT '',
  category concept_category NOT NULL DEFAULT 'concept',
  classification claim_classification NOT NULL DEFAULT 'inferred',
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE (workspace_id, name)
);
CREATE INDEX idx_concepts_workspace ON concepts(workspace_id);

CREATE TABLE concept_relationships (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  source_concept_id UUID NOT NULL REFERENCES concepts(id) ON DELETE CASCADE,
  target_concept_id UUID NOT NULL REFERENCES concepts(id) ON DELETE CASCADE,
  relationship_type TEXT NOT NULL,   -- requires_prerequisite | application_of | extends | variation_of | mathematically_related | evaluated_using
  evidence_status relation_evidence NOT NULL DEFAULT 'inferred',
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE (source_concept_id, target_concept_id, relationship_type)
);

CREATE TABLE paper_relationships (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  source_paper_id UUID NOT NULL REFERENCES papers(id) ON DELETE CASCADE,
  target_paper_id UUID NOT NULL REFERENCES papers(id) ON DELETE CASCADE,
  relationship_type TEXT NOT NULL,   -- cites | extends | improves_upon | challenges | same_method | same_dataset | same_problem | foundational_for | contradicts
  classification claim_classification NOT NULL DEFAULT 'inferred',
  evidence_status relation_evidence NOT NULL DEFAULT 'inferred',
  UNIQUE (source_paper_id, target_paper_id, relationship_type)
);

-- ---------- experiments ----------
CREATE TABLE experiments (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  workspace_id UUID NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
  source_paper_id UUID REFERENCES papers(id) ON DELETE SET NULL,
  title TEXT NOT NULL,
  objective TEXT NOT NULL DEFAULT '',
  description TEXT NOT NULL DEFAULT '',
  schema_version TEXT NOT NULL DEFAULT 'methodology-v1.0',
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_experiments_workspace ON experiments(workspace_id);
CREATE TRIGGER trg_experiments_updated BEFORE UPDATE ON experiments FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE experiment_nodes (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  experiment_id UUID NOT NULL REFERENCES experiments(id) ON DELETE CASCADE,
  node_type TEXT NOT NULL,           -- closed vocabulary, EVIDENCE_SCHEMA §7.3
  title TEXT NOT NULL,
  description TEXT NOT NULL DEFAULT '',
  position_x DOUBLE PRECISION NOT NULL DEFAULT 0,
  position_y DOUBLE PRECISION NOT NULL DEFAULT 0,
  properties JSONB NOT NULL DEFAULT '{}',
  provenance node_provenance NOT NULL DEFAULT 'unverified',
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_nodes_experiment ON experiment_nodes(experiment_id);

CREATE TABLE experiment_edges (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  experiment_id UUID NOT NULL REFERENCES experiments(id) ON DELETE CASCADE,
  source_node_id UUID NOT NULL REFERENCES experiment_nodes(id) ON DELETE CASCADE,
  target_node_id UUID NOT NULL REFERENCES experiment_nodes(id) ON DELETE CASCADE,
  relationship_type TEXT NOT NULL    -- closed vocabulary, EVIDENCE_SCHEMA §7.3
);
CREATE INDEX idx_edges_experiment ON experiment_edges(experiment_id);

CREATE TABLE experiment_plans (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  workspace_id UUID NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
  experiment_id UUID REFERENCES experiments(id) ON DELETE SET NULL,
  title TEXT NOT NULL,
  content JSONB NOT NULL DEFAULT '{}',  -- reproducibility-plan-vX schema
  status plan_section_status NOT NULL DEFAULT 'needs_verification',
  schema_version TEXT NOT NULL DEFAULT 'reproducibility-plan-v1.0',
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE TRIGGER trg_plans_updated BEFORE UPDATE ON experiment_plans FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- ---------- notes & agent audit ----------
CREATE TABLE research_notes (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  workspace_id UUID NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  title TEXT NOT NULL DEFAULT '',
  content TEXT NOT NULL DEFAULT '',
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_notes_workspace ON research_notes(workspace_id);
CREATE TRIGGER trg_notes_updated BEFORE UPDATE ON research_notes FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE agent_runs (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  workspace_id UUID NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
  user_id UUID REFERENCES users(id) ON DELETE SET NULL,
  agent_type TEXT NOT NULL,           -- research_planning | literature | paper_understanding | knowledge | methodology | experiment_planning
  task_status agent_task_status NOT NULL DEFAULT 'queued',
  model_provider TEXT NOT NULL DEFAULT 'groq',
  model_name TEXT NOT NULL DEFAULT '',
  prompt_version TEXT NOT NULL DEFAULT '',
  input_reference TEXT NOT NULL DEFAULT '',
  output_reference TEXT NOT NULL DEFAULT '',
  error_details TEXT NOT NULL DEFAULT '',
  token_usage JSONB NOT NULL DEFAULT '{}',  -- {prompt_tokens, completion_tokens, cached_tokens, cost_estimate}
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  completed_at TIMESTAMPTZ
);
CREATE INDEX idx_runs_workspace ON agent_runs(workspace_id);
CREATE INDEX idx_runs_status ON agent_runs(task_status);
```

Required extensions: `pgcrypto`, `citext`, `pg_trgm`. Add `CREATE EXTENSION IF NOT EXISTS citext;` and `pg_trgm` in the migration preamble on a fresh database.

---

## 4. Access-Control Rule

Every read/write to a workspace-scoped table (`workspace_papers`, `documents` via paper, `evidence`, `claims`, `concepts`, `experiments`, `experiment_plans`, `research_notes`, `agent_runs`) must pass `workspace_members` membership:

```sql
-- pattern enforced in Go middleware, not RLS:
SELECT 1 FROM workspace_members WHERE workspace_id = $1 AND user_id = $2;
```

Owner gets implicit access; collaborators need a row. Supervisor role is resolved the same way in MVP (shared workspace = membership row with `supervisor`).

---

## 5. Index & Growth Notes

- Hottest paths: `workspace_papers(workspace_id)`, `document_chunks(document_id, chunk_index)`, `evidence(workspace_id)`, `agent_runs(workspace_id, created_at)`. Covered above.
- Full-text search over papers uses the trigram index for MVP; move to `tsvector` if collections exceed ~50k papers per instance.
- Vectors never touch Postgres — Qdrant owns them, keyed by `document_chunks.id` in payload.
- PDFs never touch Postgres — `documents.storage_key` points at MinIO; bytes flow Go → MinIO directly.

---

## 6. Migrations & Seeds

- `services/api/migrations/0001_init.sql` = §3 above. Later changes are additive files (`0002_*.sql`); never edit `0001` after first release.
- Seed for development (`infrastructure/postgres/seed.sql`): one demo user, one workspace ("CBCT denoising"), three canonical papers with sources, one processed document with chunks, two claims with evidence. Seeds are clearly marked demo data and never run in production.
- `schema_version` columns on `experiments` / `experiment_plans` gate which validator in `packages/schemas/` applies — old rows keep rendering with their original version.

---

## 7. Acceptance Checklist

- [ ] Migration applies cleanly on an empty Postgres 16 database.
- [ ] All FKs enforced; deleting a workspace cascades without orphans.
- [ ] Duplicate paper by DOI rejected; duplicate `(provider, external_id)` rejected.
- [ ] Workspace isolation test: non-member reads return zero rows at the API layer.
- [ ] Seed loads and the demo workspace opens end-to-end.
