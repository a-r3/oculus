DoC++: Knowledge Graph Design — Oculus (Schema, Storage, Queries, Blast Radius)

doc_id: DOC-08

version: v0.1

status: Draft

owner: Data/Platform Architect

audience: Engineering, QA/Verification, Security, SRE/Operations

last_updated_utc: 2025-12-18T00:00:00Z

1) Purpose
Specify the implementation-grade design for the Oculus Semantic Knowledge Graph (KG), including:
- canonical schema (nodes, edges, properties),
- storage and versioning requirements,
- ingestion pipelines,
- query contracts,
- the “blast radius” algorithm and its determinism guarantees,
- security/privacy considerations for provenance and external context.

2) Scope
2.1 In-Scope
- Property graph schema (logical model).
- Physical storage model requirements (engine-agnostic; engine selected via ADR-001).
- Indexing/ingestion rules for code, git history, tests, docs, diagrams, and external artifacts.
- Determinism rules for KG builds and queries.
- Blast radius computation (core algorithm + outputs).
- KG schema versioning and migration requirements.

2.2 Out-of-Scope
- Full system architecture decomposition (DOC-07).
- Vendor-specific connector details (DOC-11).
- Formal verification subsystem details (DOC-10).
- Security/compliance controls in depth (DOC-12).

3) Context & Background
Oculus uses a KG rather than pure vector search to answer causal/structural questions:
- “What breaks if I change this type/API?”
- “Which systems and tests depend on this behavior?”
- “Why does this weird logic exist?” (history/provenance linkage)
The KG must be:
- local-first and persistent,
- deterministic and auditable,
- capable of temporal analysis,
- extensible via plugins/connectors without corrupting core invariants.

4) Requirements

4.1 Functional Requirements (REQ-F-###)

A. Core Schema Requirements
REQ-F-001 — Node Identity & Stability
- Each node SHALL have:
  - `node_id` (stable within a repo + revision space),
  - `node_type`,
  - `name`,
  - `repo_id`,
  - `created_at_ingest_utc`.
- Code entity nodes SHALL additionally have a stable `symbol_id` derived deterministically from:
  - language + canonical file path + canonical qualified name + signature hash (where applicable).

REQ-F-002 — Edge Identity & Stability
- Each edge SHALL have:
  - `edge_id` (deterministic hash of source node_id + relation + target node_id + optional qualifier),
  - `edge_type`,
  - `source_node_id`,
  - `target_node_id`,
  - provenance fields.

REQ-F-003 — Provenance Model
- Every node and edge SHALL include provenance:
  - `source_kind`: {parser, git, connector, manual, derived}
  - `source_ref`: e.g., parser version, commit hash, connector artifact ID
  - `ingested_from_commit`: git commit hash used during ingestion
  - `confidence`: numeric [0..1] for derived/heuristic edges; 1.0 for exact parser edges.

REQ-F-004 — Temporal Modeling
- The KG SHALL represent change-over-time via commit nodes and change edges:
  - commit introduces/modifies/deletes entity/relationship.

REQ-F-005 — External Artifact Modeling (Opt-in)
- When connectors are enabled, KG SHALL represent:
  - Issues/tickets, PRs, discussions/threads
  and link them to code entities and commits with explicit source attribution.

B. Minimum Node Types (node_type)
REQ-F-010 — Code Nodes
- `Repo` (repo metadata)
- `File` (path, language, size metrics)
- `Module` (package/module namespace)
- `Type` (class/struct/interface)
- `Function` (function/method)
- `Variable` (optional MVP; v1)
- `Test` (test file, test case where discoverable)
- `Doc` (README, API docs, architecture docs)
- `Diagram` (authoritative diagram source)
- `Invariant` (contract/spec item)
- `PolicySurface` (critical surface boundary definition)

REQ-F-011 — History/Context Nodes
- `Commit`
- `Author` (or `Identity`)
- `Tag` (release tag, optional)
- `ExternalArtifact` (Issue/PR/Discussion)
- `ContextNote` (CTX-### SSOT artifact pointer)

C. Minimum Edge Types (edge_type)
REQ-F-020 — Code Relationship Edges
- `CONTAINS` (Repo→File, File→Type/Function, Module→Type/Function)
- `IMPORTS` (Module/File→Module)
- `CALLS` (Function→Function)
- `READS` / `WRITES` (optional v1; when feasible)
- `INHERITS` / `IMPLEMENTS` (Type→Type)
- `OVERRIDES` (Function→Function)
- `EXPOSES_API` (Module/File→Function/Type) (optional v1)
- `TESTS` (Test→Function/Type/Module) (heuristic allowed; confidence < 1)
- `DOCS` (Doc→Function/Type/Module) (heuristic allowed)

REQ-F-021 — Temporal/Provenance Edges
- `AUTHORED_BY` (Commit→Author)
- `PARENT_OF` (Commit→Commit)
- `INTRODUCED` / `MODIFIED` / `DELETED` (Commit→CodeEntity)
- `TOUCHES` (Commit→File)
- `REFERENCES` (Commit→ExternalArtifact) (from commit message parsing and connector data)

REQ-F-022 — Architecture/Invariant Edges
- `DIAGRAM_MAPS_TO` (DiagramNode→Module/File/Type) (implemented via mapping table)
- `ALLOWS_DEP` / `DISALLOWS_DEP` (DiagramNode→DiagramNode) (derived from diagram semantics)
- `CONSTRAINS` (Invariant→PolicySurface/Module/Type/Function)
- `VIOLATES` (ChangePlan/CommitCandidate→Invariant) (derived; stored as evidence, not necessarily persisted)

REQ-F-023 — External Context Edges (Opt-in)
- `MENTIONS` (ExternalArtifact→CodeEntity)
- `LINKED_TO` (ExternalArtifact→ExternalArtifact)
- `ASSOCIATED_WITH` (ExternalArtifact→Commit)

D. Ingestion & Update Rules
REQ-F-030 — Ingestion Snapshot Definition
- A KG build SHALL be associated with a single `repo_commit` (git hash).
- All derived outputs (blast radius, archaeology) SHALL reference the KG snapshot’s `repo_commit`.

REQ-F-031 — Deterministic Canonicalization
- Oculus SHALL canonicalize:
  - paths (case normalization rules per OS),
  - qualified names,
  - signature hashing rules,
  - ordering of discovered entities and edges,
  to ensure repeatable IDs.

REQ-F-032 — Incremental Update Strategy
- Incremental indexing SHALL:
  - detect changed files,
  - re-parse impacted files,
  - recompute impacted edges,
  - update commit/churn metadata for new commits,
  without requiring a full rebuild.

REQ-F-033 — Heuristic Edge Policy
- Heuristic edges (TESTS, DOCS, some CALLS when static resolution partial) SHALL:
  - carry confidence < 1,
  - be explicitly labeled as heuristic,
  - be optionally excluded from blast radius by policy (default: include with reduced weight).

REQ-F-034 — Schema Migration
- Schema version changes SHALL be accompanied by migration scripts and tests (DOC-06 AC-013).

E. Query Contracts
REQ-F-040 — Dependency Query Contract
- `deps(symbol_id, depth, edge_types_filter)` SHALL return:
  - ordered list of (target_symbol_id, path_length, relationship_path_summary, confidence_aggregate).

REQ-F-041 — Reverse Dependency Query Contract
- `rdeps(symbol_id, depth, edge_types_filter)` with similar output.

REQ-F-042 — Hotspot Query Contract
- `hotspots(scope, window)` SHALL return ranked entities by churn and/or revert frequency.

REQ-F-043 — Archaeology Query Contract
- `history(symbol_id, top_n)` SHALL return key commits with:
  - timestamps, author, commit message, linked artifacts, and touched files.

REQ-F-044 — Diagram Divergence Query Contract
- `diagram_diff(diagram_id)` SHALL return:
  - forbidden edges found in code,
  - required edges missing,
  - mapping coverage gaps.

F. Blast Radius Algorithm (Core)
REQ-F-050 — Blast Radius Definition
- Blast radius for a proposed change set SHALL include:
  - impacted code entities (direct + transitive dependents),
  - impacted tests (exact + heuristic),
  - impacted docs (exact + heuristic),
  - impacted diagram constraints (if enabled),
  and SHALL be reproducible for the KG snapshot.

REQ-F-051 — Blast Radius Traversal Rules
- The traversal SHALL:
  - start from changed symbols/files,
  - traverse reverse dependency edges (e.g., rdeps via IMPORTS/CALLS/INHERITS/OVERRIDES),
  - include transitive closure unless depth limited by policy,
  - record shortest paths for explainability.

REQ-F-052 — Blast Radius Explainability
- Output SHALL include:
  - why each item is included (edge path),
  - confidence score (aggregate of heuristic edges),
  - classification: {code, test, doc, diagram, external_context}.

REQ-F-053 — Blast Radius Output Formats
- Output SHALL be available as:
  - human-readable report,
  - JSON report with schema versioning (public contract).

4.2 Non-Functional Requirements (REQ-NFR-###; measurable)

Determinism & Reproducibility
REQ-NFR-001 — Deterministic IDs
- For a fixed repo revision and config, node_id and edge_id generation SHALL be deterministic.

REQ-NFR-002 — Deterministic Queries
- KG queries SHALL be deterministic:
  - stable ordering rules,
  - stable tie-breakers (e.g., node_id lexical).

REQ-NFR-003 — Reproducible Blast Radius
- Blast radius results for a given change set and KG snapshot SHALL be reproducible across runs.

Performance & Scale
REQ-NFR-010 — Incremental Indexing
- Incremental indexing for ≤10 changed files SHALL complete within the DOC-05 budget on the reference machine.

REQ-NFR-011 — Blast Radius Latency
- Blast radius for a single-symbol change SHALL complete within the DOC-05 budget.

REQ-NFR-012 — Storage Footprint
- KG storage SHALL remain within a defined footprint budget per LOC or per file count (thresholds set by ADR after benchmarks).

Reliability
REQ-NFR-020 — Crash Safety
- KG storage SHALL be crash-resilient; corruption must be detectable and trigger safe failure modes.

Security & Privacy
REQ-NFR-030 — Local Data Minimization
- Cached connector payloads SHALL store only minimal required fields, respecting policy.

REQ-NFR-031 — Provenance Integrity
- Provenance fields SHALL be immutable per KG snapshot and traceable to their sources.

5) Deliverables
- KG logical schema definition (this document) approved.
- Physical schema implementation artifacts (engine-specific) produced after ADR-001:
  - table/collection definitions,
  - index definitions,
  - migration scripts.
- JSON schemas for KG-backed reports:
  - blast radius report,
  - archaeology report,
  - diagram divergence report.
- A “KG Contract Test Suite” validating determinism and query correctness on fixture repos (DOC-06).

6) Acceptance Criteria & Verification (AC-###; testable)
AC-001 — Deterministic Node/Edge IDs
- Running full index twice on the same fixture commit produces identical node_id/edge_id sets.

AC-002 — Query Determinism
- Repeating `deps` and `rdeps` on fixtures yields identical ordered outputs.

AC-003 — Blast Radius Reproducibility
- Same change set + same KG snapshot yields identical blast radius JSON.

AC-004 — Heuristic Labeling
- TESTS and DOCS heuristic edges are explicitly labeled with confidence < 1 and can be filtered by policy.

AC-005 — Diagram Divergence Detection
- Given a fixture with authoritative diagram constraints, code changes introducing forbidden dependencies are detected and reported.

AC-006 — Schema Migration Safety
- Migrating KG schema from version N to N+1 preserves query outputs on fixture repos.

7) Governance (SSOT)
7.1 SSOT definition + update rules
- DOC-08 is SSOT for KG logical schema and query contracts.
- Engine-specific implementation details become SSOT via ADRs and corresponding design artifacts.

7.2 ADR process
- ADR REQUIRED for:
  - KG storage engine selection (ADR-001),
  - node_id/symbol_id canonicalization rules (ADR-005),
  - heuristic edge inclusion policy defaults (ADR-006),
  - diagram mapping semantics (ADR-007).

7.3 Change control
- Any breaking change to:
  - node/edge type names,
  - report JSON schemas,
  - canonicalization rules,
  requires CR-### and schema version bump.

7.4 Roles & responsibilities (RACI if relevant)
- Accountable: Architect/Tech Lead.
- Responsible: Data/Platform Engineer for KG implementation.
- Consulted: QA Lead (determinism tests), Security Lead (provenance/privacy), SRE Lead (performance/footprint).
- Informed: Product Owner (scope impacts), Documentation Owner (SSOT compliance).

8) Risks & mitigations (RISK-###)
RISK-001 — Overly complex schema slows MVP
- Mitigation: tag optional edges (READS/WRITES) as v1; focus MVP on IMPORTS/CALLS/INHERITS + history + tests/docs heuristics.

RISK-002 — Nondeterminism from parser differences
- Mitigation: pin parser versions; define canonicalization ADR; normalize paths and ordering.

RISK-003 — Heuristic edges create false blast radius noise
- Mitigation: confidence scoring; policy-weighting; allow filtering; explainability paths for each inclusion.

RISK-004 — Storage engine limitations
- Mitigation: abstraction layer; benchmark-driven ADR-001; maintain migration tools; avoid engine-specific features in logical schema.

RISK-005 — Privacy issues from external artifact caching
- Mitigation: minimal caching; encryption at rest (DOC-12); policy allowlists; provenance tagging.

9) Open questions (OQ-###)
OQ-001 — Exact node_id canonicalization
- How are overloaded functions/methods represented across languages? What is the signature hash rule?

OQ-002 — Static call resolution limits
- How deep can CALLS edges be reliably resolved per language? What is the fallback for dynamic dispatch?

OQ-003 — Test mapping quality
- What heuristics and confidence rules will be used to map tests to code entities?

OQ-004 — Diagram authority semantics
- What diagram types are enforceable in MVP: module deps only, or also service/data flows?

OQ-005 — Footprint budgets
- What maximum KG DB size is acceptable per repo size for local laptops?

10) Appendix

A) Minimal Property Set (Recommended)
- CodeEntity: {symbol_id, kind, name, qualified_name, signature, file_path, loc, complexity_proxy, visibility, language}
- Commit: {hash, timestamp, message, author_id}
- ExternalArtifact: {source, external_id, title, state, created_at, updated_at}
- Invariant: {invariant_id, scope, status, backend, severity, text_ref}

B) Confidence Aggregation (Suggested)
- Aggregate confidence for a path = product of edge confidences along the shortest path.
- Default confidence:
  - parser-derived edges: 1.0
  - heuristic TESTS/DOCS edges: 0.6 (tunable)
  - partially-resolved CALLS edges: 0.8 (tunable)

C) Blast Radius JSON (Baseline Fields)
- schema_version
- repo_commit
- change_set (files/symbols/diff refs)
- findings[]:
  - id, kind, symbol_id/path, classification, confidence, rationale_paths[]
- summary:
  - counts by classification,
  - max_depth,
  - policy_profile,
  - risk_level + reasons

