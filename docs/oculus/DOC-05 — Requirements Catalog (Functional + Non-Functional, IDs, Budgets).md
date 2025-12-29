DoC++: Requirements Catalog — Oculus (Correctness-First CLI/TUI Agent)

doc_id: DOC-05

version: v0.1

status: Draft

owner: Engineering Lead (with PO + Security + QA co-ownership)

audience: Engineering, Product, Security, QA/Verification, SRE/Operations, Delivery

last_updated_utc: 2025-12-18T00:00:00Z

1) Purpose
Provide an implementation-grade, audit-ready catalog of Oculus requirements with stable IDs:
- Functional requirements (REQ-F-###): “what the system must do”
- Non-functional requirements (REQ-NFR-###): measurable quality attributes
This catalog is the authoritative source for build scope and verification obligations.

2) Scope
2.1 In-Scope
- CLI/TUI behaviors, Knowledge Graph, archaeology, diagram authority, blast radius, verification/PBT, optional formal methods, gatekeeper, privacy controls, connectors, plugins, evidence capture, packaging, and operational considerations required for MVP→v1.

2.2 Out-of-Scope
- Proprietary model training.
- IDE-first autocomplete product parity with Cursor/Windsurf.
- Full formal verification of entire codebases across all languages.

3) Context & Background
Oculus targets “Correctness-First Development” and “Software Archaeology”:
- It must help engineers understand “why” code exists, predict impacts, and require evidence before changes are merged.
- It must remain local-first (offline capable) and enterprise-friendly (privacy and auditability).

4) Requirements

4.1 Functional Requirements (REQ-F-###)

A. Project Initialization & Configuration
REQ-F-001 — Project Init
- Oculus SHALL provide `oculus init` that creates:
  - a local workspace directory (default: `.oculus/`),
  - a config file (default: `oculus.yml`),
  - initial schema version metadata for the Knowledge Graph.

REQ-F-002 — Config Schema
- Oculus SHALL define a validated configuration schema supporting:
  - policy profile selection,
  - critical surfaces definition,
  - evidence storage settings,
  - connectors enablement,
  - LLM egress controls,
  - plugin enablement.

REQ-F-003 — Config Validation
- Oculus SHALL fail fast with actionable errors if configuration is invalid, including:
  - unknown keys,
  - schema version mismatch,
  - incompatible options (e.g., gate mode enabled while required verifier missing).

B. Repository Indexing & Knowledge Graph (KG)
REQ-F-010 — Local Index Build
- Oculus SHALL build a persistent Knowledge Graph from a local repository without requiring network access.

REQ-F-011 — Incremental Indexing
- Oculus SHALL support incremental updates based on file diffs and Git state changes.

REQ-F-012 — KG Entity Types (Minimum)
- Oculus SHALL represent at minimum:
  - Code entities (modules/packages, files, classes/types, functions/methods),
  - Relationships (imports/includes, calls, inherits/implements, overrides),
  - Commits (hash, timestamp, author, message),
  - Tests (test files and discovered test cases where feasible),
  - Docs (README/API docs references where feasible).

REQ-F-013 — KG Provenance
- Each KG node/edge SHALL include provenance fields:
  - source (parser, git, connector),
  - repo revision (commit hash),
  - ingestion timestamp.

REQ-F-014 — KG Schema Versioning
- Oculus SHALL version the KG schema and provide migration tooling for upgrades.

REQ-F-015 — KG Query Interface (CLI)
- Oculus SHALL provide a CLI query interface for:
  - dependency traversal,
  - reverse dependencies,
  - ownership/churn/hotspots,
  - test association discovery,
  - doc association discovery.

C. Blast Radius & Impact Planning
REQ-F-020 — Blast Radius Computation
- Oculus SHALL compute blast radius for a proposed change defined as:
  - a diff, OR
  - a set of files, OR
  - a set of symbols.

REQ-F-021 — Blast Radius Contents
- Blast radius output SHALL include:
  - direct dependents,
  - transitive dependents (configurable depth, default full),
  - likely impacted tests,
  - likely impacted docs,
  - diagram constraint impacts (if authoritative diagrams enabled).

REQ-F-022 — Blast Radius Report Format
- Oculus SHALL output blast radius in:
  - human-readable format,
  - machine-readable format (JSON) with a stable schema version.

REQ-F-023 — Risk Scoring (Policy-Driven)
- Oculus SHALL compute a policy-driven risk level for a change using at minimum:
  - blast radius size,
  - churn/hotspot signals,
  - critical surface involvement,
  - verification readiness (invariants/tests present).

REQ-F-024 — Change Plan Generation
- Oculus SHALL generate a structured change plan including:
  - ordered steps,
  - impacted artifacts,
  - required migrations,
  - required verification steps,
  - rollback guidance,
  - required SSOT updates (ADR/CR triggers).

D. Archaeology (“Why”) & Institutional Memory
REQ-F-030 — Archaeology Report
- Oculus SHALL generate an archaeology report for a selected entity that includes:
  - summary of current behavior,
  - key historical changes (top N commits by significance policy),
  - inferred rationale (from commit messages and linked artifacts where present),
  - fragility indicators (churn, revert frequency, bug-fix clustering).

REQ-F-031 — Context Note Export
- Oculus SHALL export archaeology output to SSOT as `CTX-###` with links to:
  - commits/PRs/issues referenced,
  - related ADR/CR if applicable.

REQ-F-032 — External Context Linking (Opt-in)
- Oculus SHALL support opt-in linking to external systems (e.g., issue trackers) and store:
  - external artifact identifiers,
  - retrieval timestamps,
  - minimal cached metadata per privacy policy.

E. Architecture as Code (Diagrams)
REQ-F-040 — Authoritative Diagram Sources
- Oculus SHALL support text-based diagrams (minimum: Mermaid) stored under SSOT paths.

REQ-F-041 — Diagram Parsing & Validation
- Oculus SHALL validate diagram syntax and fail CI checks if authoritative diagrams are invalid.

REQ-F-042 — Diagram-to-Code Mapping
- Oculus SHALL support explicit mapping rules that bind diagram nodes to code entities via:
  - path globs,
  - module/package patterns,
  - tags/annotations (if supported per language).

REQ-F-043 — Divergence Detection
- When authoritative diagrams are enabled, Oculus SHALL detect and report:
  - code dependencies not allowed by the diagram,
  - diagram-declared dependencies missing in code (if declared as required).

F. Invariants, Verification, and Evidence
REQ-F-050 — Invariant Registry
- Oculus SHALL maintain an invariant registry with:
  - invariant_id,
  - scope (module/service/API),
  - status (draft/active/deprecated),
  - verification backend (PBT/spec check),
  - links to evidence and SSOT artifacts.

REQ-F-051 — Property-Based Testing (PBT) Generation
- Oculus SHALL generate PBT scaffolding for supported language ecosystem(s), including:
  - generators/strategies,
  - property definitions templates,
  - harness integration with existing test runners.

REQ-F-052 — PBT Execution
- Oculus SHALL run PBT suites with configurable parameters:
  - iterations,
  - timeouts,
  - seeds,
  - parallelism (if supported).

REQ-F-053 — Counterexample Capture
- On PBT failure, Oculus SHALL capture:
  - failing seed(s),
  - minimal counterexample input(s),
  - reproduction instructions.

REQ-F-054 — Specification Mining (Optional)
- When enabled, Oculus SHALL generate a formal/spec artifact from:
  - natural language intent, OR
  - code patterns,
  in a configured format (TBD in ADR), and store it in SSOT.

REQ-F-055 — Formal Check Execution (Optional)
- When a formal checker is configured, Oculus SHALL execute it and store results as evidence.

REQ-F-056 — Evidence Storage (SSOT-Compliant)
- Oculus SHALL store verification evidence under SSOT evidence rules, including:
  - repo revision identifier,
  - tool versions,
  - configuration snapshot,
  - checksums/integrity markers.

G. Gatekeeper Policy & Enforcement
REQ-F-060 — Policy Profiles
- Oculus SHALL support policy profiles defining:
  - critical surfaces,
  - required checks by change type,
  - warn vs block thresholds,
  - override permissions and logging requirements.

REQ-F-061 — Gatekeeper Reports
- Gatekeeper outcomes SHALL produce structured reports containing:
  - decision (PASS/WARN/BLOCK),
  - failed checks and reasons,
  - remediation steps,
  - links to evidence paths.

REQ-F-062 — Enforcement Boundary (MVP Minimum)
- Oculus SHALL enforce gatekeeper decisions at minimum in one boundary:
  - CI gate OR pre-commit hook.

REQ-F-063 — Controlled Overrides (Audited)
- Oculus SHALL support controlled overrides only when policy allows, requiring:
  - an explicit reason,
  - user identity (from environment/SCM),
  - a recorded audit entry referencing a CR/incident identifier.

H. Privacy, Security, and External Egress
REQ-F-070 — Offline-First Default
- Oculus SHALL have all network interactions disabled by default.

REQ-F-071 — Egress Allowlisting
- When network interactions are enabled, Oculus SHALL enforce allowlists for:
  - paths,
  - symbols,
  - maximum snippet size,
  - permitted destinations.

REQ-F-072 — Redaction & Minimization
- Oculus SHALL support redaction/minimization modes:
  - anonymize identifiers,
  - strip comments,
  - AST-only export (if supported),
  - “summary-only” export.

REQ-F-073 — Secret Scanning Preflight
- Prior to any external transmission, Oculus SHALL perform secret scanning and block transmission on detection per policy.

REQ-F-074 — Egress Audit Log
- Oculus SHALL log each external egress event with:
  - destination,
  - policy rule permitting it,
  - payload class (summary/snippet/AST),
  - timestamp and repo revision.

I. Connectors & Integrations (Opt-in)
REQ-F-080 — Git Integration (Local)
- Oculus SHALL integrate with local Git history as a first-class source.

REQ-F-081 — Connector Abstraction
- Oculus SHALL provide a connector interface for external systems (issues/PRs/chat) with:
  - standardized artifact model,
  - rate limiting,
  - caching rules,
  - privacy policy enforcement hooks.

REQ-F-082 — Minimal Connector Set (MVP Candidate)
- Oculus SHOULD provide at least one issue tracker connector and one PR/hosting connector in MVP (exact selection by ADR).

J. CLI/TUI UX Requirements
REQ-F-090 — CLI Command Set (Minimum)
- Oculus SHALL provide minimum CLI commands:
  - `init`, `index`, `query`, `archaeology`, `blast-radius`, `verify`, `gate`, `view`.

REQ-F-091 — Stable Exit Codes
- CLI commands SHALL use documented exit codes for automation:
  - 0 success,
  - non-zero for validation errors, policy blocks, runtime failures (enumerated in DOC-06).

REQ-F-092 — Machine-Readable Reports
- Reports (blast radius, gate, verify) SHALL support JSON output with schema versioning.

REQ-F-093 — TUI Panels (Minimum)
- Oculus TUI SHALL provide:
  - Architecture/graph view,
  - Invariants/spec panel,
  - Chronoscope/history panel.

REQ-F-094 — Keyboard-First Navigation
- TUI SHALL be fully operable via keyboard with documented keybindings.

K. Extensibility & Plugin Model
REQ-F-100 — Plugin Registration
- Oculus SHALL support enabling/disabling plugins via config with explicit version compatibility.

REQ-F-101 — Plugin Types
- Plugins SHALL support at minimum:
  - language analyzers,
  - verification backends,
  - connectors.

REQ-F-102 — Plugin Isolation
- Oculus SHALL ensure plugin failures do not corrupt KG storage:
  - plugin errors must be contained with clear error reporting.

L. SSOT Traceability Support
REQ-F-110 — SSOT Artifact Linking
- Oculus SHALL help generate and link SSOT artifacts by:
  - emitting required ADR/CR triggers in reports,
  - generating evidence references,
  - supporting export of CTX notes.

REQ-F-111 — CI Check Support
- Oculus SHALL provide scripts/commands suitable for CI that validate:
  - SSOT linkage requirements,
  - artifact existence and format,
  - evidence presence for gated change types.

4.2 Non-Functional Requirements (REQ-NFR-###; measurable)

Performance
REQ-NFR-001 — Incremental Index Latency
- On a reference machine class (defined in ADR), incremental indexing for ≤10 changed files SHALL complete in ≤ 60 seconds.

REQ-NFR-002 — Blast Radius Latency
- Blast radius for a single-symbol change in the same reference environment SHALL complete in ≤ 10 seconds.

REQ-NFR-003 — TUI Responsiveness
- TUI interactions (navigation, selection changes) SHALL render updates within ≤ 200 ms for typical graphs (baseline defined in fixtures).

Reliability & Data Integrity
REQ-NFR-010 — KG Durability
- KG storage SHALL be crash-resilient with no silent corruption; on corruption detection, Oculus SHALL fail with recovery instructions.

REQ-NFR-011 — Backup & Restore
- Oculus SHALL support KG backup and restore procedures documented in runbooks.

REQ-NFR-012 — Deterministic Rebuild
- A full re-index on the same repo revision SHALL produce equivalent KG outputs (allowing for timestamps) and consistent query results.

Reproducibility
REQ-NFR-020 — PBT Reproducibility
- PBT runs SHALL store seeds and configuration sufficient to reproduce failures within one command.

REQ-NFR-021 — Evidence Traceability
- Evidence artifacts SHALL include immutable linkage to:
  - repo commit hash,
  - tool version(s),
  - config snapshot.

Security & Privacy
REQ-NFR-030 — No Silent Egress
- With external interactions disabled, Oculus SHALL perform zero network requests (validated by automated tests).

REQ-NFR-031 — Least Disclosure
- When enabled, external payloads SHALL be minimized per configured mode; default mode SHALL be “summary-only” unless explicitly changed.

REQ-NFR-032 — Audit Logging
- Egress logs SHALL be append-only (or functionally append-only) and tamper-evident to the extent feasible (mechanism defined by ADR).

Usability & Accessibility
REQ-NFR-040 — CLI Help Consistency
- All commands SHALL provide `--help` and consistent synopsis, options, examples, and exit code documentation.

REQ-NFR-041 — Machine-Readable Stability
- JSON schemas for reports SHALL be versioned; breaking changes SHALL require a major schema bump and CR.

REQ-NFR-042 — Terminal Compatibility
- TUI SHALL function on common terminal emulators and degrade gracefully on small terminal sizes (minimum size defined in DOC-06).

Portability & Deployment
REQ-NFR-050 — OS Support (MVP)
- MVP SHALL support at least one OS family end-to-end (Linux or macOS) with documented installation.

REQ-NFR-051 — OS Support (v1 Target)
- v1 SHOULD support Linux + macOS + Windows (packaging strategy defined in DOC-13).

REQ-NFR-052 — Offline Install Option
- Oculus SHALL provide an installation method that works in restricted environments (e.g., offline package distribution).

Maintainability
REQ-NFR-060 — Extensibility Without Core Changes
- Adding a new connector or analyzer SHOULD NOT require modifying core modules beyond registering a plugin entry (as defined by plugin architecture ADR).

REQ-NFR-061 — Backward Compatibility
- KG schema migrations SHALL provide forward migration and documented rollback/restore procedures.

Auditability & Governance
REQ-NFR-070 — SSOT Link Coverage
- ≥ 95% of merged PRs per release SHALL reference SSOT artifacts (REQ/ADR/CR), excluding TRIVIAL changes by policy.

REQ-NFR-071 — Policy Transparency
- Every gate decision SHALL be explainable via a structured report referencing:
  - the policy rule,
  - the evidence, and
  - the impacted surfaces.

5) Deliverables
- Requirements Catalog (this document) approved for MVP scope.
- A “Requirements-to-Tests” mapping table (to be produced in DOC-06/14) linking REQ → AC → test suite location.
- Fixtures repos / golden datasets for performance and determinism validation (defined in DOC-14).

6) Acceptance Criteria & Verification (AC-###; testable)

AC-001 — Requirements Traceability
- Each REQ-F/REQ-NFR has at least one verification approach documented in DOC-14 (unit/integration/e2e/perf/security test).

AC-002 — Performance Baselines
- Automated benchmarks demonstrate REQ-NFR-001..003 within thresholds on the defined reference environment.

AC-003 — Offline Guarantee
- Automated tests confirm REQ-F-070 / REQ-NFR-030: no network egress in default mode.

AC-004 — Reproducible PBT Failures
- A seeded PBT failure can be reproduced using stored evidence artifacts (REQ-NFR-020).

AC-005 — Gatekeeper Explainability
- Gatekeeper block output includes policy rule, failing checks, remediation, and evidence links (REQ-F-061, REQ-NFR-071).

7) Governance (SSOT)
7.1 SSOT definition + update rules
- This catalog is SSOT for requirement identifiers and measurable targets.
- Any change to requirement semantics or thresholds requires a CR-### and appropriate approvals.

7.2 ADR process
- ADRs MUST be created for foundational design choices affecting requirements feasibility, including:
  - KG storage engine,
  - diagram authority mechanism,
  - plugin isolation strategy,
  - policy engine design,
  - evidence integrity approach.

7.3 Change control
- Breaking changes to:
  - CLI surface,
  - JSON schemas,
  - KG schema,
  - privacy/egress policy,
  require CR-### and versioning updates.

7.4 Roles & responsibilities (RACI if relevant)
- Accountable: Product Owner (scope) + Architect (technical integrity).
- Responsible: Engineering Lead (implementation), QA Lead (verification strategy), Security Lead (privacy posture).
- Consulted: SRE/Operations (operability, packaging), Documentation Owner (SSOT integrity).
- Informed: Delivery Lead and stakeholders.

8) Risks & mitigations (RISK-###)

RISK-001 — Requirement Overload (too much for MVP)
- Mitigation: Tag each REQ with MVP/v1 status in SSOT_INDEX; enforce scope cuts via CR.

RISK-002 — Unclear “critical surface” definition
- Mitigation: Define policy configuration format early; ship default profiles; document in DOC-06.

RISK-003 — False confidence from partial evidence
- Mitigation: Evidence reports must clearly state coverage limits and configured checks; prohibit absolute correctness claims.

RISK-004 — Performance regressions on large repos
- Mitigation: Golden benchmarks and regression gates; incremental indexing; bounded queries.

RISK-005 — Privacy regressions from connectors/LLM usage
- Mitigation: Secure defaults; allowlists; secret scanning; audit logs; security testing.

9) Open questions (OQ-###)

OQ-001 — MVP language ecosystem(s)
- Which language(s) are mandatory for first-class PBT and entity extraction?

OQ-002 — Reference machine class
- What is the baseline hardware/OS to bind performance requirements?

OQ-003 — Evidence storage strategy
- Git-committed evidence vs CI artifacts vs hybrid for enterprise scale?

OQ-004 — Diagram authority scope
- Are diagrams enforcement-only for module dependencies, or also data flows and service calls?

OQ-005 — Connector set for MVP
- Which issue tracker and SCM host must be supported first?

10) Appendix

A) MVP Tagging Convention (recommended)
- Each requirement SHOULD be tagged in SSOT_INDEX as:
  - MVP-MUST, MVP-SHOULD, v1-SHOULD, v2-MAY
  (tagging mechanics implemented in SSOT_INDEX metadata).

B) Requirement ID Stability Rule
- IDs are immutable. If a requirement is removed, mark as “Deprecated” and keep the ID reserved.

C) Definition: “Evidence Artifact”
- A stored output that proves a check was executed for a specific repo revision, including configuration, tool versions, and reproducibility hooks.

