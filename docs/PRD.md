# PAPER2LAB
## Product Requirements Document (PRD)
### AI-Powered Research Discovery, Knowledge Acquisition & Experiment Design Platform

**Document version:** 1.0  
**Product:** Paper2Lab  
**Product category:** AI Research Agent / Academic Research Platform  
**Primary audience:** University students, undergraduate researchers, research assistants, and academic researchers  
**Initial target environment:** MARC, University of Peradeniya, Sri Lanka  
**Document status:** Initial product specification for development

---

# 1. Product Overview

## 1.1 Vision

Paper2Lab is an AI-powered research platform designed to help individuals transition from having a basic understanding of a research topic to developing the technical knowledge required to contribute meaningfully to research.

The platform aims to connect the entire early-stage research workflow:

**Research Problem → Literature Discovery → Paper Understanding → Knowledge Mapping → Methodology Extraction → Experiment Design → Reproducibility Planning**

Traditional research workflows require students to independently search for papers, understand complex technical concepts, identify relationships between methodologies, and determine how previous experiments were conducted.

This creates a substantial barrier for undergraduate students and early-stage researchers who may lack the necessary mathematical, computational, or domain-specific foundations.

Paper2Lab addresses this problem through an integrated research agent that combines academic literature retrieval, evidence-backed AI reasoning, knowledge graphs, and structured experiment planning.

## 1.2 Core Product Philosophy

Paper2Lab must not become another conversational AI interface that accepts PDFs and generates summaries.

Its primary objective is to build a structured, traceable representation of research knowledge.

The platform must:

1. Retrieve actual academic publications.
2. Understand the relationships between publications.
3. Extract technical information from research papers.
4. Identify mathematical and methodological foundations.
5. Explain unfamiliar concepts using contextual information.
6. Represent research knowledge visually.
7. Identify missing experimental information.
8. Help researchers design reproducible experiments.

Every important extracted claim must be traceable to its original source.

## 1.3 Problem Statement

Early-stage researchers face several interconnected problems.

| Problem | Description |
|---|---|
| Literature discovery | Finding relevant publications across multiple academic databases is time-consuming. |
| Knowledge gaps | Researchers often lack the mathematical and technical foundations required to understand papers. |
| Fragmented knowledge | Relationships between papers, methodologies, algorithms, and concepts are difficult to track. |
| Methodology extraction | Extracting experimental configurations and implementation details requires extensive manual reading. |
| Reproducibility | Papers frequently omit implementation parameters, datasets, or other experimental details. |
| Research direction | Identifying meaningful extensions and research opportunities is difficult. |
| Information reliability | Generic AI tools can produce unsupported claims and fabricated references. |

Paper2Lab should address these problems through one connected workflow rather than independent AI utilities.

---

# 2. Product Objectives

## 2.1 Primary Objectives

- Reduce the time required to discover relevant academic literature.
- Make technically complex research papers more accessible.
- Help researchers understand unfamiliar mathematical and computational concepts.
- Build relationships between academic publications and their methodologies.
- Extract structured experimental information.
- Identify missing or ambiguous experimental parameters.
- Generate evidence-backed experiment plans.
- Maintain traceability between AI-generated information and original academic sources.

## 2.2 Secondary Objectives

- Support collaborative research projects.
- Maintain persistent research workspaces.
- Allow researchers to build reusable knowledge bases.
- Enable supervisor review of research progress.
- Support multiple research domains, including physics, computer science, engineering, and biomedical research.

## 2.3 Non-Goals

The initial product must NOT attempt to:

- Automatically publish research papers.
- Guarantee the novelty of a research idea.
- Guarantee that a proposed methodology is scientifically correct.
- Automatically reproduce every experiment.
- Replace academic supervisors.
- Generate fabricated citations.
- Present inferred information as experimentally verified facts.
- Replace established academic databases.

Paper2Lab assists research. It does not certify research validity.

---

# 3. Target Users and Personas

## 3.1 Primary Persona: Undergraduate Research Student

**Description:** An undergraduate student entering a research field without comprehensive domain knowledge.

**Needs:**
- Understand research papers.
- Learn unfamiliar concepts.
- Identify prerequisite knowledge.
- Understand mathematical formulations.
- Discover relevant research.
- Understand existing methodologies.

**Typical workflow:**

1. Enters a research topic.
2. Discovers relevant publications.
3. Selects important papers.
4. Understands the papers through contextual explanations.
5. Identifies prerequisite concepts.
6. Builds a knowledge map.
7. Explores experimental methodologies.

## 3.2 Secondary Persona: Research Assistant

**Description:** A student or research assistant already participating in a research project.

**Needs:**
- Organize literature.
- Compare methodologies.
- Extract implementation details.
- Identify experimental parameters.
- Build reproducibility plans.
- Track research findings.

## 3.3 Secondary Persona: Research Supervisor

**Description:** An academic responsible for guiding research students.

**Needs:**
- Review literature collections.
- Inspect extracted methodologies.
- Identify research gaps.
- Review experiment plans.
- Monitor student research progress.

Supervisor-specific permissions and dashboards can be introduced after the initial MVP.

---

# 4. Core Product Workflow

The entire product should revolve around a persistent Research Workspace.

A research workspace contains the research question, retrieved publications, extracted knowledge, relationships, notes, and experimental plans.

The primary workflow is:

```text
Create Research Workspace
          |
          v
Define Research Question
          |
          v
Research Query Planning
          |
          v
Academic Literature Discovery
          |
          v
Paper Selection and Ranking
          |
          v
Paper Understanding
          |
          v
Knowledge and Concept Extraction
          |
          v
Literature Relationship Mapping
          |
          v
Methodology Extraction
          |
          v
Interactive Experiment Graph
          |
          v
Missing Parameter Detection
          |
          v
Reproducibility Plan
```

Each stage must produce persistent, inspectable data.

Users should be able to revisit previous stages without losing their work.

---

# 5. Functional Requirements

## FR-01: Authentication and User Management

### Description

Users must be able to create accounts and manage their research workspaces.

### Requirements

- User registration.
- Email and password authentication.
- Login and logout.
- Password recovery.
- User profile management.
- Research workspace ownership.
- Workspace access permissions.

### User roles

| Role | Permissions |
|---|---|
| Student | Create and manage research workspaces. |
| Collaborator | Access shared workspaces according to permissions. |
| Supervisor | Review shared research materials and plans. |
| Administrator | Manage platform-level settings and users. |

For the MVP, implement Student and Collaborator permissions first.

---

## FR-02: Research Workspace Management

### Description

A workspace represents an individual research project.

Users should be able to create multiple independent workspaces.

### Workspace creation

Required information:

- Research title.
- Research area or domain.
- Research question.
- Optional research description.
- Optional keywords.
- Optional research objectives.

### Workspace dashboard

Each workspace should contain:

1. Overview.
2. Literature.
3. Papers.
4. Knowledge Base.
5. Concept Map.
6. Methodologies.
7. Experiment Graph.
8. Reproducibility Plan.
9. Notes and References.

### Requirements

- Create, update, archive, and delete workspaces.
- Maintain workspace-specific context.
- Store research progress.
- Allow users to return to unfinished workflows.
- Support multiple papers within a workspace.

---

## FR-03: Research Intent Understanding and Query Planning

### Description

Users should be able to describe their research problem in natural language.

The research agent must transform this description into structured academic search queries.

### Example

User input:

"Investigating lightweight deep learning approaches for reducing noise in cone-beam CT images."

The agent should identify:

- Research domain: Medical imaging.
- Primary topic: Image denoising.
- Imaging modality: CBCT.
- Potential methods: CNNs, self-supervised learning, noise-to-noise approaches.
- Optimization objective: Computational efficiency.
- Potential evaluation metrics: PSNR, SSIM.
- Relevant datasets and experimental considerations.

These are candidate search dimensions, not assumptions about the user's final research methodology.

### Query planning requirements

The agent should:

1. Extract key concepts.
2. Identify synonyms.
3. Identify related technical terminology.
4. Identify relevant methodologies.
5. Identify domain-specific terminology.
6. Generate multiple search queries.
7. Explain why each query was generated.
8. Allow users to edit queries before retrieval.

### Output structure

```json
{
  "research_topic": "CBCT image denoising",
  "domain": "Medical Imaging",
  "concepts": [
    "Image denoising",
    "Self-supervised learning",
    "Deep learning"
  ],
  "methods": [
    "Noise2Noise",
    "Noise2Void",
    "Convolutional Neural Networks"
  ],
  "search_queries": [
    "CBCT image denoising deep learning",
    "Self-supervised medical image denoising",
    "Noise2Noise CT reconstruction"
  ],
  "objectives": [
    "Improve denoising quality",
    "Reduce computational requirements"
  ]
}
```

The actual output must use a validated structured schema.

### Important requirement

The user must retain control over the generated research direction.

The agent must not silently narrow or redefine the research question.

---

## FR-04: Academic Literature Discovery

### Description

Retrieve academic publications from external scholarly sources.

### Initial data sources

| Provider | Purpose |
|---|---|
| OpenAlex | Primary academic publication discovery. |
| Semantic Scholar | Academic paper metadata, citation relationships, and related-paper discovery. |
| Crossref | DOI and publication metadata. |
| arXiv | Preprints and downloadable research papers. |

Integrations must respect individual provider API policies, rate limits, and access restrictions.

### Search capabilities

- Search by title.
- Search by abstract.
- Search by author.
- Search by keyword.
- Search by DOI.
- Search by publication year.
- Search by research field.
- Search by methodology.

### Retrieval pipeline

```text
Research Question
       |
       v
Query Planner
       |
       v
Multiple Search Providers
       |
       v
Metadata Normalization
       |
       v
Duplicate Detection
       |
       v
Relevance Ranking
       |
       v
Citation Expansion
       |
       v
Ranked Literature Collection
```

### Duplicate detection

The system must detect duplicate publications using:

- DOI.
- Normalized title.
- Author combinations.
- Publication year.
- Provider identifiers.

A single paper retrieved from multiple providers should be represented by one canonical publication record with multiple external identifiers.

### Relevance ranking

Each publication should be evaluated using:

- Research topic similarity.
- Methodology similarity.
- Domain relevance.
- Research objective alignment.
- Publication metadata quality.
- Availability of abstract or full text.

The system must explain why a publication was ranked highly.

Do not use publication citation counts as the sole indicator of research quality.

### Literature interface

Each result should display:

- Title.
- Authors.
- Publication year.
- Abstract.
- DOI.
- Source.
- Publication venue, when available.
- Citation information, when available.
- Full-text availability.
- Relevance explanation.

### User actions

- Add to workspace.
- Remove from workspace.
- Open publication.
- View abstract.
- View citation information.
- Download or upload a legally accessible PDF.
- Mark as important.
- Add personal notes.

### Acceptance criteria

- Search results must be deduplicated.
- Provider metadata must retain its original source.
- The user must be able to inspect why a paper was retrieved.
- Missing metadata must not be fabricated.

---

## FR-05: Paper Ingestion and Document Processing

### Description

The system must process academic PDFs and extract structured document content.

### Input methods

1. Upload PDF.
2. Import a publication through an accessible full-text URL.
3. Retrieve an openly accessible full-text publication from an academic provider.

Do not assume every publication has an accessible PDF.

### Processing pipeline

```text
PDF Upload / Retrieval
        |
        v
Document Validation
        |
        v
Text and Layout Extraction
        |
        v
Section Detection
        |
        v
Page Mapping
        |
        v
Paragraph Segmentation
        |
        v
Table and Figure Extraction
        |
        v
Document Chunking
        |
        v
Embedding Generation
        |
        v
Indexed Research Document
```

### Extraction requirements

Extract:

- Title.
- Authors.
- Abstract.
- Introduction.
- Related work.
- Methodology.
- Mathematical equations.
- Experimental setup.
- Datasets.
- Evaluation metrics.
- Results.
- Discussion.
- Limitations.
- Conclusion.
- References.

### Technical requirements

The document processor should preserve:

- Page numbers.
- Section names.
- Paragraph boundaries.
- Table identifiers.
- Figure identifiers.
- Document coordinates where available.
- Original extracted text.

For mathematical expressions, preserve the original representation where possible. Store normalized LaTeX separately when successfully extracted.

OCR should be used as a fallback for scanned documents.

### Important requirement

The extraction pipeline must not silently discard document structure.

A paragraph from the methodology section must remain identifiable as belonging to that section.

---

## FR-06: AI-Powered Paper Understanding

### Description

Users should be able to understand complex academic publications through a context-aware research tutor.

This is not a generic chatbot.

The tutor must understand:

- The current research workspace.
- The selected publication.
- The publication's extracted content.
- The user's previous questions.
- Relevant concepts from other papers.
- Existing knowledge relationships.

### Explanation modes

Implement the following modes:

**1. Overview Mode**

Provides a concise explanation of:

- Research problem.
- Motivation.
- Main contribution.
- Proposed methodology.
- Findings.
- Limitations.

**2. Technical Mode**

Explains:

- Algorithms.
- Mathematical formulations.
- Model architectures.
- Assumptions.
- Technical implementation details.

**3. Beginner Mode**

Explains difficult technical concepts using:

- Prerequisite explanations.
- Step-by-step reasoning.
- Intuitive examples.
- Mathematical foundations where necessary.

**4. Critical Analysis Mode**

Identifies:

- Methodological weaknesses.
- Experimental limitations.
- Unsupported assumptions.
- Potential threats to validity.
- Missing information.

**5. Methodology Mode**

Focuses specifically on the methodology and experimental procedure.

### Context-aware questions

Users should be able to ask:

- Why did the authors choose this algorithm?
- What assumptions does this mathematical formulation make?
- What is the difference between these two methodologies?
- What prior concepts should I understand?
- How was the experiment conducted?
- Which parameters were not specified?
- How does this paper relate to another paper in my workspace?

### Evidence requirements

Every factual response about a paper must provide supporting evidence when the relevant source material is available.

Evidence should include:

- Publication identifier.
- Page number.
- Section.
- Supporting quotation or text passage.
- Source document location.

If evidence cannot be found, the system must explicitly communicate that limitation.

### Claim classification

The system must distinguish:

| Classification | Meaning |
|---|---|
| Explicit | Directly stated in the publication. |
| Inferred | Reasonably derived from published information. |
| Missing | Not found in the available document. |
| Contradictory | Different sections or sources provide conflicting information. |

The AI must never present inferred information as an explicit statement.

---

## FR-07: Knowledge Acquisition and Prerequisite Mapping

### Description

One of Paper2Lab's primary differentiators is helping users understand what they need to learn before they can understand or contribute to a research field.

### Example

A user is studying Physics-Informed Neural Networks.

The system might identify the following prerequisite concepts:

- Differential equations.
- Partial differential equations.
- Numerical methods.
- Linear algebra.
- Automatic differentiation.
- Neural networks.
- Optimization.

The system should establish relationships between these concepts.

### Required capabilities

- Extract technical concepts from papers.
- Identify mathematical terminology.
- Identify algorithms and computational methods.
- Identify prerequisite relationships.
- Identify concepts that appear across multiple papers.
- Explain relationships.
- Generate a structured learning pathway.

### Concept relationship types

- Requires prerequisite.
- Is an application of.
- Extends.
- Is a variation of.
- Is mathematically related to.
- Is evaluated using.

### Knowledge graph example

```text
Partial Differential Equations
          |
          v
Numerical Methods
          |
          v
Physics-Informed Neural Networks
          |
          v
Scientific Machine Learning
          |
          v
Computational Physics
```

The graph must be editable.

The system should distinguish AI-suggested relationships from relationships explicitly supported by publications.

### Learning pathway

For each important concept, provide:

- Definition.
- Why it matters.
- Related research papers.
- Prerequisites.
- Relevant equations.
- Suggested learning order.
- Evidence references.

---

## FR-08: Literature Relationship Mapping

### Description

The platform must identify relationships between publications rather than treating papers as isolated documents.

### Relationship types

- Cites.
- Extends.
- Improves upon.
- Challenges.
- Uses the same methodology.
- Uses the same dataset.
- Addresses the same problem.
- Provides foundational theory for.

### Literature graph

The interface should represent publications as nodes and their relationships as edges.

Users should be able to:

- Explore related papers.
- Expand citation relationships.
- Filter by year.
- Filter by methodology.
- Filter by research domain.
- Inspect relationship explanations.
- Open the original publication.

### Critical requirement

A citation relationship does not automatically mean one paper extends or improves another.

Semantic relationships must be supported by evidence and classified as explicit or inferred.

---

## FR-09: Methodology and Experiment Extraction

### Description

This module extracts structured experimental information from selected publications.

It is one of the most important modules in Paper2Lab.

### Extraction targets

**A. Research objective**
- What problem is being investigated?
- What hypothesis is being tested?
- What are the research objectives?

**B. Methodology**
- Proposed method.
- Algorithms.
- Model architecture.
- Mathematical formulation.
- Theoretical assumptions.
- Computational approach.

**C. Experimental setup**
- Dataset.
- Data preprocessing.
- Hardware.
- Software.
- Frameworks.
- Training configuration.
- Hyperparameters.

**D. Evaluation**
- Evaluation metrics.
- Baseline methods.
- Validation strategy.
- Experimental comparisons.
- Reported results.

**E. Limitations**
- Identified limitations.
- Computational constraints.
- Dataset limitations.
- Unspecified parameters.
- Potential threats to reproducibility.

### Structured extraction schema

Each experiment should be represented using a consistent data structure.

```json
{
  "experiment_id": "exp_001",
  "source_paper_id": "paper_001",
  "objective": {
    "value": "Evaluate image denoising performance",
    "classification": "explicit",
    "evidence_ids": ["ev_001"]
  },
  "methodology": {
    "value": "Self-supervised denoising",
    "classification": "explicit",
    "evidence_ids": ["ev_002"]
  },
  "dataset": {
    "value": null,
    "classification": "missing",
    "evidence_ids": []
  },
  "evaluation_metrics": [
    {
      "name": "PSNR",
      "classification": "explicit",
      "evidence_ids": ["ev_003"]
    }
  ],
  "hardware": {
    "value": null,
    "classification": "missing",
    "evidence_ids": []
  },
  "limitations": []
}
```

The schema is illustrative. The final implementation should use a versioned schema with strict validation.

### Missing parameter detection

The system should identify information required to understand or reproduce an experiment.

For example:

| Parameter | Status |
|---|---|
| Dataset | Missing |
| Model architecture | Explicit |
| Learning rate | Missing |
| Optimizer | Explicit |
| Batch size | Missing |
| Evaluation metrics | Explicit |
| Hardware | Missing |

The user should be able to inspect the evidence supporting each status.

### Cross-paper comparison

Users must be able to compare methodologies across multiple publications.

Comparison dimensions:

- Research objective.
- Algorithms.
- Mathematical approaches.
- Datasets.
- Preprocessing.
- Hyperparameters.
- Evaluation metrics.
- Computational requirements.
- Reported performance.
- Limitations.

The platform must not compare numerical results as directly equivalent when experimental conditions differ.

---

## FR-10: Interactive Experiment Graph

### Description

Users should be able to visually construct and explore an experiment's structure.

Use React Flow or an equivalent graph visualization library.

### Node types

1. Research Objective.
2. Input Dataset.
3. Data Preprocessing.
4. Algorithm.
5. Mathematical Model.
6. Model Configuration.
7. Training Process.
8. Evaluation.
9. Output.
10. Baseline.
11. Hardware/Compute Environment.
12. Limitation.

### Edge types

- Input to.
- Processes.
- Depends on.
- Produces.
- Evaluated by.
- Compared against.
- Requires.
- Derived from.

### Example

```text
Input Dataset
      |
      v
Preprocessing
      |
      v
Model Architecture
      |
      v
Training Configuration
      |
      v
Training Process
      |
      v
Evaluation Metrics
      |
      v
Results
```

### User interaction

Users must be able to:

- Add nodes.
- Remove nodes.
- Edit node properties.
- Connect nodes.
- Disconnect nodes.
- Rearrange nodes.
- Add descriptions.
- Attach evidence.
- Add personal notes.
- Save graph versions.
- Export the graph.

### Evidence integration

Each node should support links to the source evidence from which it was derived.

A node should visually indicate whether its contents are:

- Explicitly extracted.
- Inferred.
- Manually added.
- Unverified.

### Graph validation

The system should identify:

- Disconnected nodes.
- Missing required inputs.
- Missing evaluation stages.
- Unspecified parameters.
- Invalid dependencies.
- Incomplete experiment sequences.

The system should not automatically classify every incomplete graph as scientifically invalid.

---

## FR-11: Reproducibility Planning

### Description

Generate a structured experiment plan using information extracted from academic publications and decisions made by the user.

### Reproducibility plan components

1. Research objective.
2. Hypothesis.
3. Required datasets.
4. Data preprocessing.
5. Proposed methodology.
6. Model architecture.
7. Mathematical formulation.
8. Experimental parameters.
9. Hardware requirements.
10. Software dependencies.
11. Evaluation metrics.
12. Baseline comparisons.
13. Expected outputs.
14. Unresolved questions.
15. Potential limitations.

### Parameter status

Each parameter must have one of the following statuses:

- Source verified.
- User specified.
- Inferred.
- Missing.
- Needs verification.

### Export formats

- Markdown.
- JSON.
- YAML.

### Important limitation

A reproducibility plan is not proof that an experiment has been reproduced.

Paper2Lab must never claim that a methodology is reproducible merely because an AI agent generated a plan.

Actual experiment execution and verification are outside the initial MVP.

---

## FR-12: Research Notes and Knowledge Persistence

Users should be able to maintain a persistent research notebook.

### Features

- Create notes.
- Link notes to publications.
- Link notes to concepts.
- Link notes to experiment nodes.
- Attach evidence references.
- Organize notes by workspace.
- Search notes.
- Edit and delete notes.

Notes should remain available when users revisit their workspace.

---

## FR-13: Export and Reporting

Users should be able to export research artifacts.

### Initial export formats

| Artifact | Formats |
|---|---|
| Literature collection | CSV, JSON |
| Paper analysis | Markdown |
| Concept map | JSON, SVG |
| Experiment graph | JSON, SVG |
| Reproducibility plan | Markdown, JSON, YAML |
| Research notes | Markdown |

Exports should retain relevant source identifiers and evidence references.

---

# 6. AI Agent Architecture

## 6.1 Architectural Philosophy

Paper2Lab should use a modular agent architecture.

Avoid implementing one enormous autonomous agent responsible for the entire research workflow.

Use specialized components with well-defined responsibilities.

### Proposed logical agents

**1. Research Planning Agent**

Responsibilities:
- Understand research questions.
- Extract research concepts.
- Generate search queries.
- Identify relevant research dimensions.

**2. Literature Discovery Agent**

Responsibilities:
- Plan literature searches.
- Request relevant publications.
- Expand citation relationships.
- Evaluate relevance.

External API retrieval itself should be deterministic and controlled by backend services.

**3. Paper Understanding Agent**

Responsibilities:
- Analyze extracted documents.
- Explain concepts.
- Answer paper-specific questions.
- Produce evidence-backed explanations.

**4. Knowledge Extraction Agent**

Responsibilities:
- Extract technical concepts.
- Identify prerequisite relationships.
- Extract mathematical terminology.
- Build structured knowledge entities.

**5. Methodology Extraction Agent**

Responsibilities:
- Extract algorithms.
- Extract experimental configurations.
- Identify missing parameters.
- Compare methodologies.

**6. Experiment Planning Agent**

Responsibilities:
- Construct experiment plans.
- Identify dependencies.
- Validate required parameters.
- Generate structured reproducibility artifacts.

### Important architectural decision

These are logical capabilities, not necessarily six independent LLM instances.

The implementation should reuse model infrastructure and invoke specialized prompts and structured pipelines.

Do not introduce multi-agent complexity without a measurable benefit.

## 6.2 Agent Execution Model

Each agent operation should follow:

```text
Input
  |
  v
Context Assembly
  |
  v
Task Planning
  |
  v
Tool Execution
  |
  v
Evidence Retrieval
  |
  v
LLM Reasoning
  |
  v
Structured Output Validation
  |
  v
Evidence Validation
  |
  v
Persistence
  |
  v
User Presentation
```

LLM outputs must be validated before being persisted as structured research data.

## 6.3 Model Abstraction

The system must be model-agnostic.

Do not hardcode one model provider throughout the codebase.

Implement a provider interface supporting:

- Model selection.
- Chat completion.
- Structured JSON generation.
- Embedding generation.
- Token usage tracking.
- Error handling.
- Timeout handling.
- Retry policies.

Specific model providers can be configured through environment variables.

## 6.4 Context Management

The agent must not send entire research libraries to an LLM.

Use retrieval-augmented generation.

Context assembly should prioritize:

1. User's current question.
2. Selected publication.
3. Relevant document sections.
4. Supporting evidence.
5. Relevant workspace concepts.
6. Related publications.
7. Previous conversation context.

The system must track which sources were included in each agent execution.

---

# 7. Evidence and Provenance Architecture

This is a mandatory architectural requirement, not an optional enhancement.

## 7.1 Evidence-First Design

Every extracted scientific claim should have an evidence record.

Example:

```json
{
  "claim_id": "claim_001",
  "content": "The model uses a residual learning architecture.",
  "classification": "explicit",
  "source_paper_id": "paper_001",
  "evidence": [
    {
      "document_id": "doc_001",
      "page": 4,
      "section": "Methodology",
      "quote": "The proposed architecture incorporates residual connections...",
      "chunk_id": "chunk_045"
    }
  ]
}
```

## 7.2 Provenance Requirements

Store:

- Original publication identifier.
- Document version.
- Page number.
- Section.
- Evidence text.
- Extraction timestamp.
- Extraction model.
- Prompt or prompt version.
- Processing pipeline version.
- Classification.
- Validation status.

## 7.3 Contradiction Detection

When two publications or sections provide conflicting information:

- Preserve both claims.
- Link both to their sources.
- Identify the disagreement.
- Avoid silently selecting one.
- Allow user inspection.

## 7.4 Evidence Confidence

Do not treat an LLM-generated confidence score as a calibrated scientific probability.

Use transparent verification states:

- Evidence found.
- Evidence partially supports claim.
- Evidence insufficient.
- Conflicting evidence.
- Not verified.

---

# 8. Technical Architecture

## 8.1 Proposed Technology Stack

The following is the recommended implementation baseline.

| Layer | Technology |
|---|---|
| Frontend | Next.js, TypeScript |
| UI | React |
| Styling | Tailwind CSS |
| Component library | shadcn/ui |
| Interactive graphs | React Flow |
| Backend API | Go |
| AI orchestration | Python, FastAPI |
| Primary database | PostgreSQL |
| Vector search | Qdrant |
| Background jobs | Redis |
| Document storage | S3-compatible object storage |
| PDF processing | Python document-processing libraries |
| Embeddings | Provider-agnostic embedding interface |
| Authentication | Secure session-based authentication |
| Deployment | Docker and Docker Compose |

### Architectural rationale

Go handles:

- API requests.
- Authentication.
- Workspace management.
- Business logic.
- External provider coordination.
- Persistence.
- Background job coordination.

Python handles:

- LLM orchestration.
- PDF and document processing.
- Embeddings.
- Semantic retrieval.
- Structured information extraction.
- Scientific document analysis.

PostgreSQL remains the source of truth for application data.

Qdrant stores vector representations and retrieval metadata.

Redis handles asynchronous processing and task coordination.

React Flow provides the interactive graph interface.

## 8.2 High-Level Architecture

```text
                 USER
                  |
                  v
          NEXT.JS FRONTEND
                  |
                  v
             GO API
                  |
        +---------+---------+
        |         |         |
        v         v         v
   PostgreSQL   Redis   Object Storage
        |         |
        |         v
        |    Background Workers
        |         |
        |         v
        |    PYTHON AI SERVICE
        |         |
        |    +----+----+
        |    |    |    |
        |    v    v    v
        |   LLM  QDRANT PDF Processing
        |         |
        |         v
        |    Vector Retrieval
        |
        v
   Persistent Research Data

External Academic Providers:
OpenAlex / Semantic Scholar / Crossref / arXiv
```

## 8.3 Service Boundaries

### Frontend

Responsible for:
- User interactions.
- Workspace navigation.
- Literature visualization.
- Paper reading.
- Chat interfaces.
- Knowledge graphs.
- Experiment graph editing.
- Export interfaces.

### Go Backend

Responsible for:
- Authentication.
- Authorization.
- Workspace lifecycle.
- Paper metadata.
- API integration.
- Job creation.
- Agent task coordination.
- Data persistence.
- Export management.

### Python AI Service

Responsible for:
- Document processing.
- Retrieval-augmented generation.
- Embedding generation.
- LLM execution.
- Structured extraction.
- Knowledge relationship generation.
- Methodology extraction.
- Reproducibility plan generation.

### PostgreSQL

Responsible for:
- Users.
- Workspaces.
- Publications.
- Documents.
- Evidence.
- Extracted claims.
- Concepts.
- Relationships.
- Experiments.
- Notes.
- Agent execution records.

### Qdrant

Responsible for:
- Document chunk embeddings.
- Semantic search.
- Context retrieval.
- Workspace-scoped vector collections or payload filtering.

### Redis

Responsible for:
- Asynchronous task queues.
- Processing status.
- Job coordination.
- Retry scheduling.
- Temporary caching.

Do not use Redis as the primary persistent database.

---

# 9. Database Design

The following entities should form the initial relational data model.

## 9.1 Core Entities

### users

- id
- email
- password_hash
- display_name
- created_at
- updated_at

### workspaces

- id
- owner_id
- title
- research_domain
- research_question
- description
- status
- created_at
- updated_at

### workspace_members

- id
- workspace_id
- user_id
- role
- created_at

### papers

Canonical publication records.

- id
- title
- abstract
- doi
- publication_year
- venue
- publication_type
- canonical_url
- metadata
- created_at

### paper_sources

Tracks external provider identifiers.

- id
- paper_id
- provider
- external_id
- source_url
- retrieved_at

### workspace_papers

- id
- workspace_id
- paper_id
- relevance_score
- relevance_explanation
- user_status
- added_at

### documents

- id
- paper_id
- storage_key
- document_type
- processing_status
- extraction_version
- created_at

### document_chunks

- id
- document_id
- chunk_index
- page_number
- section_name
- content
- metadata

### evidence

- id
- workspace_id
- document_id
- chunk_id
- page_number
- section_name
- quoted_text
- evidence_type
- created_at

### claims

- id
- workspace_id
- paper_id
- content
- classification
- verification_status
- created_at

### claim_evidence

- claim_id
- evidence_id
- relationship_type

### concepts

- id
- workspace_id
- name
- description
- category
- classification
- created_at

### concept_relationships

- id
- source_concept_id
- target_concept_id
- relationship_type
- evidence_status
- created_at

### paper_relationships

- id
- source_paper_id
- target_paper_id
- relationship_type
- classification
- evidence_status

### experiments

- id
- workspace_id
- source_paper_id
- title
- objective
- description
- schema_version
- created_at
- updated_at

### experiment_nodes

- id
- experiment_id
- node_type
- title
- description
- position_x
- position_y
- properties
- created_at

### experiment_edges

- id
- experiment_id
- source_node_id
- target_node_id
- relationship_type

### experiment_plans

- id
- workspace_id
- experiment_id
- title
- content
- status
- schema_version
- created_at
- updated_at

### research_notes

- id
- workspace_id
- user_id
- title
- content
- created_at
- updated_at

### agent_runs

- id
- workspace_id
- user_id
- agent_type
- task_status
- model_provider
- model_name
- prompt_version
- input_reference
- output_reference
- error_details
- token_usage
- created_at
- completed_at

## 9.2 Database Design Requirements

- Use UUID primary keys.
- Add appropriate foreign key constraints.
- Index frequently queried fields.
- Use JSONB for flexible structured metadata.
- Preserve source relationships.
- Maintain timestamps.
- Implement workspace-level access control.
- Avoid storing large PDFs directly in PostgreSQL.
- Maintain schema versions for AI-generated artifacts.
- Use transactions for multi-entity updates.

The database schema should be normalized where practical.

The agent must not introduce a graph database merely because the application contains graphs. PostgreSQL is sufficient for the initial relationship model.

---

# 10. API Design

The backend should expose versioned REST APIs.

Base path:

`/api/v1`

## 10.1 Authentication

| Method | Endpoint | Purpose |
|---|---|---|
| POST | /auth/register | Register user |
| POST | /auth/login | Authenticate |
| POST | /auth/logout | Logout |
| GET | /auth/me | Current user |

## 10.2 Workspace

| Method | Endpoint | Purpose |
|---|---|---|
| GET | /workspaces | List workspaces |
| POST | /workspaces | Create workspace |
| GET | /workspaces/:id | Workspace details |
| PATCH | /workspaces/:id | Update workspace |
| DELETE | /workspaces/:id | Delete workspace |

## 10.3 Research Planning

| Method | Endpoint | Purpose |
|---|---|---|
| POST | /workspaces/:id/research-plan | Generate research plan |
| GET | /workspaces/:id/research-plan | Retrieve research plan |
| PATCH | /workspaces/:id/research-plan | Update research plan |

## 10.4 Literature Discovery

| Method | Endpoint | Purpose |
|---|---|---|
| POST | /workspaces/:id/literature/search | Search academic literature |
| GET | /workspaces/:id/literature | Retrieve literature collection |
| POST | /workspaces/:id/literature/add | Add paper |
| DELETE | /workspaces/:id/literature/:paperId | Remove paper |
| POST | /workspaces/:id/literature/expand | Expand citation relationships |

## 10.5 Documents

| Method | Endpoint | Purpose |
|---|---|---|
| POST | /workspaces/:id/documents | Upload document |
| GET | /documents/:id | Document details |
| GET | /documents/:id/status | Processing status |
| GET | /documents/:id/content | Extracted content |

Document processing should be asynchronous.

## 10.6 AI Paper Analysis

| Method | Endpoint | Purpose |
|---|---|---|
| POST | /papers/:id/analyze | Analyze paper |
| POST | /papers/:id/explain | Explain selected content |
| POST | /papers/:id/questions | Ask paper-specific question |
| GET | /papers/:id/analysis | Retrieve analysis |

## 10.7 Knowledge Base

| Method | Endpoint | Purpose |
|---|---|---|
| GET | /workspaces/:id/concepts | Retrieve concepts |
| POST | /workspaces/:id/concepts | Create concept |
| PATCH | /concepts/:id | Update concept |
| GET | /workspaces/:id/knowledge-graph | Retrieve graph |
| POST | /workspaces/:id/knowledge-graph/relationships | Create relationship |

## 10.8 Experiments

| Method | Endpoint | Purpose |
|---|---|---|
| POST | /workspaces/:id/experiments/extract | Extract methodology |
| GET | /workspaces/:id/experiments | List experiments |
| GET | /experiments/:id | Experiment details |
| PATCH | /experiments/:id | Update experiment |
| GET | /experiments/:id/graph | Retrieve graph |
| PUT | /experiments/:id/graph | Save graph |

## 10.9 Reproducibility

| Method | Endpoint | Purpose |
|---|---|---|
| POST | /experiments/:id/reproducibility-plan | Generate plan |
| GET | /experiments/:id/reproducibility-plan | Retrieve plan |
| PATCH | /experiments/:id/reproducibility-plan | Update plan |
| GET | /experiments/:id/export | Export plan |

## 10.10 API Standards

All endpoints should implement:

- Request validation.
- Consistent response structures.
- Authentication.
- Workspace authorization.
- Pagination.
- Appropriate HTTP status codes.
- Structured error responses.
- Request logging.
- Rate limiting where appropriate.

Long-running tasks must return a job identifier.

Example:

```json
{
  "job_id": "job_001",
  "status": "queued",
  "message": "Document processing has started."
}
```

Job status should be accessible through a separate endpoint.

---

# 11. Frontend Requirements and Pages

## 11.1 Application Layout

The application should use a professional academic research interface.

Avoid making the interface resemble a generic AI chatbot.

Use a persistent sidebar, workspace navigation, and a main content area.

### Primary navigation

- Dashboard.
- Research Workspaces.
- Literature.
- Knowledge Base.
- Settings.

Workspace-specific navigation:

- Overview.
- Research Plan.
- Papers.
- Paper Tutor.
- Knowledge Map.
- Methodologies.
- Experiment Designer.
- Reproducibility.

## 11.2 Dashboard

Display:

- Active workspaces.
- Recently accessed research projects.
- Recent papers.
- Pending document processing jobs.
- Recent research activities.

## 11.3 Workspace Overview

Display:

- Research title.
- Research question.
- Research objectives.
- Research progress.
- Number of collected papers.
- Number of analyzed papers.
- Extracted concepts.
- Methodologies.
- Experiment plans.

Provide access to each workflow stage.

## 11.4 Literature Discovery Page

Provide:

- Research search input.
- Generated search queries.
- Editable search filters.
- Search provider information.
- Ranked publication results.
- Publication details.
- Add-to-workspace functionality.

## 11.5 Paper Reader

Use a two-panel layout.

Left panel:
- PDF/document viewer.
- Page navigation.
- Text selection.

Right panel:
- Paper overview.
- AI explanations.
- Context-aware questions.
- Evidence citations.
- Extracted concepts.
- Methodology information.

Clicking an evidence citation should navigate to the relevant page or section when supported by the document viewer.

## 11.6 Knowledge Map

Display an interactive graph of:

- Concepts.
- Prerequisites.
- Algorithms.
- Mathematical methods.
- Publications.

Selecting a node should open a details panel with definitions, relationships, and evidence.

## 11.7 Experiment Designer

Display:

- Graph canvas.
- Node palette.
- Node properties panel.
- Evidence panel.
- Validation results.
- Save and export actions.

## 11.8 Reproducibility Workspace

Display:

- Structured experiment plan.
- Parameter status.
- Source references.
- Missing information.
- User-editable fields.
- Export actions.

---

# 12. Background Processing and Reliability

Academic document processing and AI extraction can take considerable time.

The application must not rely on synchronous HTTP requests for long-running workflows.

## 12.1 Asynchronous Tasks

The following should run asynchronously:

- Literature retrieval.
- Citation expansion.
- PDF extraction.
- OCR.
- Embedding generation.
- Paper analysis.
- Concept extraction.
- Methodology extraction.
- Graph generation.
- Reproducibility plan generation.

## 12.2 Job States

Use a consistent state machine:

```text
QUEUED
  |
  v
PROCESSING
  |
  +------> COMPLETED
  |
  +------> FAILED
  |
  +------> RETRYING
  |
  +------> CANCELLED
```

Additional states may be introduced for individual processing stages.

## 12.3 Reliability Requirements

- Retry transient provider failures.
- Use exponential backoff.
- Prevent duplicate job execution where possible.
- Make operations idempotent where practical.
- Store processing errors.
- Preserve partially completed results.
- Support cancellation where practical.
- Track execution duration.
- Track LLM token usage.

A failed extraction must not destroy the original document or previously extracted evidence.

---

# 13. Security and Privacy

Research workspaces may contain unpublished research and sensitive intellectual property.

Security must be considered from the beginning.

## Requirements

- Secure authentication.
- Password hashing using an established password-hashing algorithm.
- Secure session management.
- Workspace-level authorization.
- Input validation.
- File upload validation.
- File size restrictions.
- Protection against malicious PDF uploads.
- API rate limiting.
- Secrets stored in environment variables or a secrets manager.
- HTTPS in deployed environments.
- Database backups.
- Audit logs for important workspace operations.

### Data isolation

Users must not be able to access another user's private workspace.

All workspace-specific resources must be authorized against workspace membership.

### External AI providers

- Do not send documents to external AI providers without an explicit configured processing policy.
- Never expose provider API keys to the frontend.
- Document which AI provider processes user data.
- Avoid logging complete unpublished documents or sensitive prompts unnecessarily.

### Academic copyright

- Respect publisher licensing and provider access restrictions.
- Do not bypass paywalls.
- Do not assume that a publicly discoverable paper is freely downloadable.
- Support user-uploaded PDFs.
- Preserve source attribution.

---

# 14. Non-Functional Requirements

| Category | Requirement |
|---|---|
| Maintainability | Modular architecture with clearly separated services. |
| Scalability | Asynchronous processing for expensive tasks. |
| Reliability | Persistent task status and retry handling. |
| Security | Workspace-level data isolation. |
| Traceability | Every extracted claim should retain provenance. |
| Extensibility | New academic providers and LLM providers should be pluggable. |
| Performance | Paginated retrieval and efficient database queries. |
| Usability | Research workflows should be understandable to undergraduate students. |
| Observability | Structured logs, task metrics, and error tracking. |
| Portability | Docker-based local development and deployment. |

### Performance targets

These are initial engineering targets, not guarantees:

- Normal application API requests: P95 below 500 ms, excluding external integrations.
- Workspace dashboard loading: below 2 seconds under normal test conditions.
- Search requests: show initial results progressively where supported.
- Document processing: execute asynchronously with visible progress.
- AI responses: stream where supported by the provider.
- Graph interactions: remain responsive with approximately 200 visible nodes in the initial supported test scenario.

Performance should be measured under documented hardware and test conditions.

---

# 15. MVP Scope and Development Priorities

The project should be developed incrementally.

Do not attempt to implement every capability simultaneously.

## Phase 1: Core Platform

**Objective:** Establish the research workspace and literature discovery foundation.

Implement:

- Authentication.
- Workspace creation.
- Workspace dashboard.
- Research question input.
- Research query generation.
- OpenAlex integration.
- Semantic Scholar integration.
- Crossref integration.
- Metadata normalization.
- Duplicate detection.
- Literature collection management.

**Deliverable:** A functional research workspace with academic literature discovery.

## Phase 2: Paper Understanding

**Objective:** Make academic publications understandable.

Implement:

- PDF uploads.
- Document processing.
- Section detection.
- Page-level evidence extraction.
- Document chunking.
- Embeddings.
- Qdrant integration.
- RAG-based paper tutor.
- Explanation modes.
- Evidence-backed answers.
- Explicit/inferred/missing classification.

**Deliverable:** Users can upload and understand academic publications with traceable evidence.

## Phase 3: Knowledge Acquisition

**Objective:** Build relationships between technical concepts and publications.

Implement:

- Concept extraction.
- Prerequisite identification.
- Concept relationship extraction.
- Literature relationship mapping.
- Interactive knowledge graph.
- Learning pathways.
- Evidence-linked graph nodes.

**Deliverable:** Users can explore the knowledge structure of a research field.

## Phase 4: Methodology Extraction

**Objective:** Extract structured experimental knowledge.

Implement:

- Methodology extraction.
- Experiment schema.
- Dataset extraction.
- Algorithm extraction.
- Parameter extraction.
- Evaluation metric extraction.
- Missing parameter detection.
- Cross-paper methodology comparison.

**Deliverable:** Users can inspect and compare experimental methodologies.

## Phase 5: Experiment Design

**Objective:** Connect extracted methodologies to reproducibility planning.

Implement:

- Interactive experiment graph.
- Editable experiment nodes.
- Evidence-linked nodes.
- Graph validation.
- Reproducibility plan generation.
- Markdown/JSON/YAML exports.

**Deliverable:** A complete research workflow from literature discovery to a structured experiment plan.

---

# 16. MVP Acceptance Criteria

The MVP should not be considered complete merely because all pages exist.

The following end-to-end scenario must work.

### Scenario: A student enters a research problem

**Input:**

"Explore computationally efficient deep learning approaches for CBCT image denoising."

Expected system behavior:

1. Create a research workspace.
2. Understand the research question.
3. Generate multiple relevant search queries.
4. Retrieve publications from supported scholarly providers.
5. Normalize and deduplicate the publications.
6. Display relevance explanations.
7. Allow the user to select publications.
8. Allow PDF uploads or accessible full-text retrieval.
9. Extract document structure.
10. Generate a paper overview.
11. Explain technical concepts.
12. Answer questions using source evidence.
13. Identify relevant mathematical and technical prerequisites.
14. Construct an interactive concept graph.
15. Extract methodologies from selected publications.
16. Identify missing experimental parameters.
17. Construct an editable experiment graph.
18. Generate a structured reproducibility plan.
19. Export the plan.

### Critical acceptance conditions

- No fabricated academic publications.
- No fabricated DOI values.
- No unsupported source claims presented as facts.
- Evidence must link to the correct publication.
- Page references must correspond to the processed document.
- Missing experimental information must be represented as missing.
- Graphs must be editable and persistent.
- Users must be able to return to their workspace.
- Failed background jobs must not corrupt saved research data.

---

# 17. Testing and Evaluation

## 17.1 Unit Testing

Test:

- Query parsing.
- Metadata normalization.
- Duplicate detection.
- Document chunking.
- Schema validation.
- Evidence linking.
- Relationship validation.
- Workspace authorization.
- Experiment graph operations.

## 17.2 Integration Testing

Test:

- Scholarly provider integrations.
- Go backend to Python AI service communication.
- PostgreSQL persistence.
- Qdrant retrieval.
- Redis job processing.
- PDF processing.
- LLM structured outputs.
- Export generation.

## 17.3 AI Evaluation

AI-generated research outputs require dedicated evaluation.

### Retrieval evaluation

Measure:

- Precision@K.
- Recall@K.
- Mean Reciprocal Rank.
- Duplicate retrieval rate.
- Relevant paper coverage.

### Evidence evaluation

Measure:

- Citation correctness.
- Page-reference correctness.
- Claim-to-evidence support.
- Unsupported claim rate.
- Explicit/inferred classification accuracy.
- Missing parameter detection accuracy.

### Explanation evaluation

Measure:

- Technical correctness.
- Conceptual clarity.
- Mathematical accuracy.
- Completeness.
- Consistency with original publications.

### Methodology extraction evaluation

Create a manually reviewed benchmark containing academic papers with known experimental configurations.

Compare extracted information against human-annotated ground truth.

Do not rely exclusively on another LLM to judge correctness.

## 17.4 User Evaluation

The initial target evaluation group should include undergraduate research students.

Measure:

- Time required to locate relevant papers.
- Time required to understand selected papers.
- Accuracy of extracted experimental information.
- Ability to identify prerequisite knowledge.
- User ability to construct an experiment plan.
- User-reported usefulness.

---

# 18. Development Standards

The coding agent must follow these standards.

## Architecture

- Maintain clear separation between frontend, backend, AI services, and data storage.
- Avoid monolithic components.
- Use explicit interfaces between services.
- Keep business logic out of frontend components.
- Keep provider-specific code behind adapters.
- Avoid unnecessary microservices.

## Code Quality

- Use TypeScript strict mode.
- Use Go idiomatic conventions.
- Use Python type annotations.
- Validate external data.
- Use structured logging.
- Centralize error handling.
- Document non-obvious architectural decisions.
- Avoid duplicated business logic.

## AI Engineering

- Use structured outputs.
- Version prompts.
- Validate every generated schema.
- Preserve source references.
- Store agent execution metadata.
- Make agent operations observable.
- Handle hallucinations through evidence validation.
- Never trust raw LLM output as database-ready scientific information.

## Database

- Use migrations.
- Define explicit foreign keys.
- Add appropriate indexes.
- Preserve referential integrity.
- Avoid uncontrolled JSON blobs.
- Maintain schema versions.

## Frontend

- Use reusable components.
- Implement loading, error, and empty states.
- Ensure responsive layouts.
- Use accessible controls.
- Provide clear processing status.
- Make evidence citations interactive.
- Ensure graph editing is persistent.

---

# 19. Repository Structure

Use a monorepo for the initial development.

Suggested structure:

```text
paper2lab/
│
├── apps/
│   └── web/
│       ├── app/
│       ├── components/
│       ├── features/
│       │   ├── workspaces/
│       │   ├── literature/
│       │   ├── paper-reader/
│       │   ├── knowledge-map/
│       │   ├── methodology/
│       │   ├── experiment-designer/
│       │   └── reproducibility/
│       ├── hooks/
│       ├── lib/
│       └── types/
│
├── services/
│   ├── api/
│   │   ├── cmd/
│   │   ├── internal/
│   │   │   ├── auth/
│   │   │   ├── workspace/
│   │   │   ├── literature/
│   │   │   ├── documents/
│   │   │   ├── experiments/
│   │   │   ├── agents/
│   │   │   ├── storage/
│   │   │   └── database/
│   │   └── migrations/
│   │
│   └── ai/
│       ├── app/
│       ├── agents/
│       ├── ingestion/
│       ├── extraction/
│       ├── retrieval/
│       ├── embeddings/
│       ├── evidence/
│       ├── schemas/
│       ├── providers/
│       └── tests/
│
├── packages/
│   ├── schemas/
│   ├── api-contracts/
│   └── shared-types/
│
├── infrastructure/
│   ├── docker/
│   ├── postgres/
│   ├── qdrant/
│   └── redis/
│
├── docs/
│   ├── PRD.md
│   ├── ARCHITECTURE.md
│   ├── DATABASE.md
│   ├── API.md
│   ├── AGENT_DESIGN.md
│   ├── EVIDENCE_SCHEMA.md
│   └── IMPLEMENTATION_PLAN.md
│
├── docker-compose.yml
├── .env.example
└── README.md
```

The coding agent may refine this structure, but should preserve the separation of responsibilities.

---

# 20. Required Development Deliverables

The coding agent must produce:

1. Complete application source code.
2. Database migrations.
3. Backend API documentation.
4. Python AI service documentation.
5. Frontend documentation.
6. Docker Compose development environment.
7. Environment variable documentation.
8. Automated tests.
9. Seed data for development.
10. README with setup instructions.
11. Architecture documentation.
12. API integration documentation.
13. Agent prompt and schema documentation.

All external service dependencies must be documented.

---

# 21. Implementation Instructions for the Coding Agent

This section is particularly important.

The coding agent must treat this PRD as the product specification, not as permission to generate an entire application in one uncontrolled pass.

## 21.1 Initial Tasks

Before writing substantial application code:

1. Analyze the entire PRD.
2. Identify architectural dependencies.
3. Define the final database schema.
4. Define shared data contracts.
5. Define service boundaries.
6. Identify external API requirements.
7. Create an implementation roadmap.
8. Document architectural decisions.
9. Identify technical risks.
10. Define testing strategy.

Produce the following documents first:

- `ARCHITECTURE.md`
- `DATABASE.md`
- `API.md`
- `AGENT_DESIGN.md`
- `IMPLEMENTATION_PLAN.md`

## 21.2 Implementation Strategy

Develop one functional vertical slice at a time.

Recommended order:

1. Authentication and workspace management.
2. Literature discovery.
3. Publication storage and deduplication.
4. PDF ingestion.
5. Evidence extraction.
6. Paper tutor.
7. Concept extraction.
8. Knowledge graph.
9. Methodology extraction.
10. Experiment graph.
11. Reproducibility planning.

Each stage must be integrated, tested, and documented before proceeding.

## 21.3 Restrictions

- Do not implement placeholder features that appear functional but do not persist data.
- Do not hardcode fake academic papers into production functionality.
- Do not generate fabricated citations.
- Do not skip evidence provenance.
- Do not put all agent functionality into a single Python file.
- Do not couple the application to one LLM provider.
- Do not create unnecessary microservices.
- Do not introduce technologies without a clear architectural justification.
- Do not implement automatic experiment execution in the MVP.
- Do not sacrifice data integrity for rapid prototyping.

## 21.4 Development Progress Tracking

Maintain a `PROGRESS.md` file.

For each feature, record:

- Status.
- Implementation details.
- Files modified.
- Tests completed.
- Known limitations.
- Remaining work.

Use these statuses:

- Not Started.
- In Progress.
- Implemented.
- Tested.
- Blocked.

A feature is not complete simply because its frontend has been implemented.

## 21.5 Definition of Done

A feature is complete only when:

1. Its backend functionality works.
2. Its frontend integration works.
3. Data is persisted correctly.
4. Authorization is enforced.
5. Error handling exists.
6. Relevant tests pass.
7. Documentation is updated.
8. No critical integration failures remain.

---

# 22. Future Roadmap (Outside MVP)

The following features should remain outside the initial implementation.

### A. Advanced Research Collaboration

- Shared research workspaces.
- Supervisor dashboards.
- Research group management.
- Collaborative annotations.
- Review and approval workflows.

### B. Advanced Research Gap Analysis

- Cross-publication contradiction analysis.
- Longitudinal methodology comparisons.
- Research trend analysis.
- Emerging topic detection.
- Research opportunity identification.

Research gaps must be presented as hypotheses supported by reviewed literature, not guaranteed discoveries.

### C. Advanced Mathematical Tutor

- Equation parsing.
- Symbolic mathematical explanations.
- Step-by-step derivations.
- Equation dependency mapping.
- Links between mathematical concepts and publications.

### D. Research Code Intelligence

A future extension could connect extracted methodologies to actual research implementations.

Potential capabilities:

- Search associated GitHub repositories.
- Map algorithms to implementation code.
- Compare published methodology with available implementations.
- Identify missing implementation details.
- Generate starter experiment repositories.

### E. Experiment Execution

A later product phase could support:

- Controlled experiment execution.
- Dataset management.
- Environment configuration.
- Experiment tracking.
- Result collection.
- Reproducibility verification.

This must be a separate engineering phase with sandboxing, resource controls, and security requirements.

---

# 23. Product Success Definition

Paper2Lab will be successful when a student can enter an unfamiliar research topic and use the platform to:

1. Discover a meaningful collection of relevant academic papers.
2. Understand the main technical contributions.
3. Identify the mathematical and computational prerequisites.
4. Understand relationships between existing research.
5. Extract experimental methodologies.
6. Identify missing experimental parameters.
7. Build an evidence-backed experiment graph.
8. Produce a structured experiment plan.

The resulting research artifacts must remain inspectable, editable, and traceable to original publications.

## Final Product Principle

**Paper2Lab should transform academic literature from disconnected documents into a structured, evidence-backed, navigable research knowledge system.**

The objective is not merely to make AI read research papers.

The objective is to help people acquire the knowledge, understand the methodologies, and develop the technical foundation required to conduct research themselves.
