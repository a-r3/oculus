DoC++: Statement of Work — Oculus (Correctness-First CLI Agent)

doc_id: DOC-02

version: v0.1

status: Draft

owner: Delivery Lead / Program Manager

audience: Sponsors, Product, Engineering, Security, QA, SRE/Operations

last_updated_utc: 2025-12-18T00:00:00Z

1) Purpose
Define the scope, deliverables, milestones, acceptance gates, and governance for building “Oculus”: a local-first CLI/TUI engineering agent optimized for correctness, system understanding, and institutional memory (software archaeology), rather than code generation speed.

2) Scope
2.1 In-Scope
- A cross-platform CLI/TUI tool (“Oculus”) that:
  - indexes a repository locally,
  - builds and maintains a Semantic Knowledge Graph (code + history + linked context),
  - performs “blast radius” analysis for proposed changes,
  - generates/maintains invariants and verification artifacts (Property-Based Testing; optional formal specs),
  - provides a terminal cockpit (TUI) with architecture and history views,
  - supports local-first privacy with optional external connectors and optional cloud LLM usage under explicit policy.
- CI/CD integration for SSOT traceability and verification gates.
- Minimum viable connector set for context (e.g., Git provider + issue tracker), with strict opt-in and redaction controls.
- Packaging and distribution for at least one major OS family (Linux/macOS) in MVP, plus a plan for Windows.
- Documentation set per DoC++ plan; SSOT governance per DOC-01.

2.2 Out-of-Scope
- Building or training proprietary foundation models.
- Delivering a full IDE plugin competing with Cursor/Windsurf UX (Oculus is CLI/TUI-first).
- Guaranteeing full formal verification for all codebases (formal methods are targeted and optional; PBT is baseline).
- Supporting every SCM/issue/chat tool in MVP (connector breadth deferred).
- Hosting a SaaS cloud indexing platform (local-first is the default posture).

3) Context & Background
The project targets a market gap created by “vibe coding”: rapid LLM-assisted code generation that degrades maintainability and correctness. Oculus introduces productive friction via:
- explicit invariants and contracts,
- verification evidence prior to merge/commit (“Gatekeeper”),
- archaeology (“why it became this way”) through commit/ticket linkage,
- architecture-as-code via diagram-driven, text-based authoritative diagrams.

Assumptions (to be validated; see Open Questions):
- Primary users are senior engineers and maintainers of legacy/critical systems.
- Default deployment is local developer machines (offline-capable), with optional enterprise self-hosted services (e.g., internal Jira/Git).
- Initial language support targets one or two ecosystems (e.g., Go/Rust/Python/TypeScript) for analysis and testing integrations.

4) Requirements
4.1 Functional Requirements (REQ-F-###)
REQ-F-001 — Local Indexing & Graph Build
- Oculus SHALL index a repository locally and produce a persistent Knowledge Graph stored under a project-local directory (e.g., `.oculus/`), without requiring internet access.

REQ-F-002 — Knowledge Graph Queries
- Oculus SHALL support queries for:
  - dependency traversal (imports/calls/overrides),
  - ownership and change frequency (temporal),
  - “blast radius” for candidate changes (impacted modules/tests/docs).

REQ-F-003 — Archaeology (“Why”) Mode
- Oculus SHALL provide a workflow to attach provenance/context to code entities:
  - commits, PRs, issue IDs, and optional chat references,
  producing a human-readable Context Note artifact (CTX-###) stored in SSOT.

REQ-F-004 — Verification Workflows
- Oculus SHALL support generating and running verification evidence:
  - baseline: Property-Based Testing scaffolding for supported languages,
  - optional: specification mining to a formal spec format (TLA+/Alloy/Dafny) when enabled.
- Outputs SHALL be stored as SSOT evidence per DOC-01.

REQ-F-005 — Gatekeeper Policy (Pre-Commit/Pre-Merge)
- Oculus SHALL provide a “gatekeeper” mode that blocks a commit/merge when required checks fail (configurable policy).
- Gatekeeper checks SHALL include at least:
  - invariant checks (if defined),
  - PBT suite execution (if defined),
  - blast radius report generation for changes touching defined “critical surfaces”.

REQ-F-006 — TUI Cockpit
- Oculus SHALL provide a TUI with at minimum:
  - an Architecture/Dependency view (graph/diagram),
  - an Invariants/Contracts view,
  - a History/Chronoscope view for selected entities.

REQ-F-007 — Privacy Controls for LLM Usage
- Oculus SHALL operate fully offline by default.
- If LLM calls are enabled, Oculus SHALL enforce explicit policies:
  - redaction/anonymization options,
  - allowlist of files/paths,
  - “no secrets” scanning prior to sending any context.

REQ-F-008 — Integration Baseline
- Oculus SHALL integrate with Git history locally.
- Oculus SHOULD integrate with at least one issue tracker and one Git hosting provider in MVP (exact selection TBD).

REQ-F-009 — SSOT Traceability Integration
- Oculus SHALL generate/link SSOT artifacts (ADR/CR/REQ references; evidence paths) and support CI checks that enforce traceability.

REQ-F-010 — Extensibility
- Oculus SHALL define a plugin or extension interface for:
  - additional language analyzers,
  - additional connectors,
  - additional verification backends.

4.2 Non-Functional Requirements (REQ-NFR-###; measurable)
REQ-NFR-001 — Offline-First
- Oculus SHALL perform core indexing, graph queries, and TUI usage without network connectivity.

REQ-NFR-002 — Performance (Indexing)
- For a reference repo size (to be defined), initial indexing SHALL complete within an agreed budget (e.g., ≤ 10 minutes) on a standard developer laptop class machine.
- Incremental re-indexing SHALL be supported and SHALL be faster than full indexing by an order-of-magnitude for small changes (target: ≤ 60 seconds for single-file edits; exact targets finalized in DOC-05).

REQ-NFR-003 — Determinism & Reproducibility
- Verification runs SHALL be reproducible via stored seeds/config snapshots.
- Blast radius results SHALL be reproducible for a given repo state (commit hash) and configuration.

REQ-NFR-004 — Security Posture
- Secrets MUST NOT be transmitted externally by default; any external transmission MUST be explicit opt-in with policy enforcement and audit logging.

REQ-NFR-005 — Reliability
- Knowledge Graph storage SHALL be resilient to crashes (no silent corruption). Recovery procedures SHALL be documented (DOC-16).

REQ-NFR-006 — Portability
- MVP SHALL support at least one OS family end-to-end; v1 SHALL target multi-OS support with documented packaging.

REQ-NFR-007 — Auditability
- Every “gatekeeper” block event SHALL output a structured report with reasons and links to evidence.

5) Deliverables
D-001 — Oculus CLI (MVP)
- Core commands: init, index, query, blast-radius, verify, gatekeeper, view (TUI).

D-002 — Oculus TUI (MVP)
- Architecture view, Spec/Invariant panel, Chronoscope panel.

D-003 — Knowledge Graph Store (MVP)
- Persistent local database, schema versioning, migration mechanism.

D-004 — Verification Integrations (MVP)
- Property-based testing scaffolding for at least one language ecosystem.
- Evidence capture and storage conforming to DOC-01.

D-005 — Privacy & Policy Controls (MVP)
- Offline-first default; LLM opt-in controls; context redaction; audit logging.

D-006 — CI/SSOT Enforcement (MVP)
- Lint/check scripts enforcing: SSOT linkage, artifact validity, evidence presence for gated changes.

D-007 — Documentation (per DoC++ set)
- Completed and approved docs per the Document Plan, staged by milestone.

D-008 — Packaging & Release Artifacts
- Versioned binaries/packages and release notes; upgrade/migration notes for graph schema versions.

6) Acceptance Criteria & Verification (AC-###; testable)
AC-001 — Local Indexing Works Offline
- On a clean machine with network disabled, Oculus can initialize, index, and query dependencies for a sample repo.

AC-002 — Blast Radius Report
- For a controlled signature change, Oculus outputs an impacted-entities list (code + tests + docs) consistent with a known ground truth set.

AC-003 — Archaeology Output
- For a selected entity, Oculus produces a CTX artifact referencing at least: commit(s) and issue link(s) when available.

AC-004 — Verification Evidence Capture
- A PBT run produces stored evidence under `/ssot/evidence/<date>/<artifact_id>/` including seeds and summary.

AC-005 — Gatekeeper Blocking
- A failing invariant/PBT run blocks commit/merge per policy and outputs a structured report referencing evidence.

AC-006 — TUI Navigation
- User can navigate graph nodes, view invariants, and view temporal history for a selected entity.

AC-007 — SSOT Traceability Enforcement
- CI fails a PR lacking SSOT linkage (REQ/ADR/CR), except when labeled TRIVIAL per DOC-01.

AC-008 — Privacy Controls
- With LLM disabled, Oculus makes zero external calls.
- With LLM enabled, attempts to send disallowed paths are blocked and logged.

7) Governance (SSOT)
7.1 SSOT definition + update rules
- SSOT governance SHALL follow DOC-01 (DOC-01 is authoritative for SSOT process).

7.2 ADR process
- Architecture-affecting decisions SHALL be captured as ADRs prior to merge (per DOC-01).
- The first architectural baseline SHALL be captured as ADR-001 in DOC-07 phase.

7.3 Change control
- CRs SHALL be required for changes affecting public CLI, graph schema, verification policy, or privacy posture (per DOC-01).

7.4 Roles & responsibilities (RACI if relevant)
- Accountable Sponsor: Approves scope and budget (role TBD).
- Product Owner: Accountable for product outcomes and acceptance of PRD scope.
- Architect/Tech Lead: Accountable for ADR acceptance and technical consistency.
- Security Lead: Accountable for privacy and external data transmission policy.
- QA/Verification Lead: Accountable for gatekeeper policy and evidence standards.
- SRE/Operations Lead: Accountable for operability, packaging, and recovery readiness.
- Delivery Lead/PM: Accountable for milestones, reporting, and cross-team coordination.

8) Risks & mitigations (RISK-###)
RISK-001 — Adoption Risk from Excessive Friction
- Mitigation: tiered policies (warn → block) by repo criticality; “TRIVIAL” carve-outs; clear defaults.

RISK-002 — Performance Bottlenecks in Graph Construction
- Mitigation: incremental indexing; caching; profiling budgets; strict MVP language scope.

RISK-003 — Connector Complexity / Vendor Drift
- Mitigation: connector abstraction layer; contract tests; minimal connector set in MVP.

RISK-004 — Overpromising Formal Verification
- Mitigation: formal methods are optional and targeted; baseline correctness via PBT + invariants + blast radius.

RISK-005 — Privacy Regression via Misconfigured LLM Policies
- Mitigation: secure-by-default; explicit opt-in; allowlists; preflight secret scanning; audit logs.

RISK-006 — Graph Schema Migration Pain
- Mitigation: schema versioning; migrations; rollback strategy; documented recovery runbooks.

9) Open questions (OQ-###)
OQ-001 — Target language ecosystems for MVP
- Which two language stacks are priority (e.g., Rust + Python, Go + TypeScript)?

OQ-002 — Connector selections for MVP
- Which Git host and issue tracker are mandatory first (GitHub/GitLab; Jira/Linear/etc.)?

OQ-003 — Gatekeeper enforcement surface
- Pre-commit hook, pre-push hook, CI-only, or all three (with tiered severity)?

OQ-004 — Enterprise constraints
- Any explicit compliance frameworks, data residency constraints, or mandated encryption standards?

OQ-005 — Packaging targets
- Which OS targets are required for MVP vs v1 (Linux/macOS/Windows)?

OQ-006 — “Critical surfaces” definition
- How are critical modules identified (tag file, CODEOWNERS, policy config)?

10) Appendix
A. Milestone proposal (initial; refined in DOC-13)
- M0: Repo scaffolding + SSOT enforcement (DOC-01/02 baseline)
- M1: Indexer + minimal Knowledge Graph + CLI queries
- M2: Blast radius + TUI architecture view
- M3: PBT integration + evidence capture
- M4: Gatekeeper policy + CI integration
- M5: Connectors (one issue tracker + one Git host) + archaeology workflows
- M6: Hardening: performance, migrations, packaging, runbooks

B. Definition of “MVP”
- A usable local-first tool that:
  - builds/queries a graph,
  - produces blast radius reports,
  - generates and runs at least one verification modality (PBT),
  - blocks changes when configured,
  - provides a functional TUI for navigation and understanding.

