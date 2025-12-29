DoC++: Product Requirements Document — Oculus (Correctness-First CLI/TUI Agent)

doc_id: DOC-04

version: v0.1

status: Draft

owner: Product Owner

audience: Product, Engineering, Security, QA/Verification, SRE/Operations, Delivery

last_updated_utc: 2025-12-18T00:00:00Z

1) Purpose
Define the product requirements for Oculus: a local-first CLI/TUI agent that helps engineers change software safely by (a) understanding code + history (“archaeology”), (b) predicting impact (“blast radius”), and (c) producing correctness evidence (“specify-and-verify”) before code is merged.

2) Scope
2.1 In-Scope
- CLI workflows for repository onboarding, indexing, querying, and change planning.
- TUI “cockpit” for architecture, invariants/contracts, and temporal context navigation.
- Knowledge Graph-backed reasoning (dependencies + provenance + links to SSOT artifacts).
- Blast radius analysis prior to refactors/changes.
- Verification workflows with evidence capture:
  - baseline: Property-Based Testing (PBT) scaffolding + execution where supported.
  - optional: specification mining and formal checks where enabled.
- Gatekeeper mode that enforces policy on commit/PR boundaries.
- Local-first privacy model; explicit, policy-governed external connectors and LLM usage.
- SSOT integration: generation and enforcement of traceability to REQ/ADR/CR and evidence.

2.2 Out-of-Scope
- IDE-first autocompletion experiences (e.g., “tab-tab-ship”).
- Building proprietary foundation models.
- Universal language support in MVP (MVP supports a limited set).
- Guaranteeing full formal verification coverage (formal methods are targeted and optional).
- SaaS-first indexing or mandatory cloud dependency.

3) Context & Background
Industry tooling has optimized for speed from intent to code output, increasing the risk of “vibe coding”: changes made without durable understanding, explicit invariants, or evidence. Oculus is designed as “System 2 for engineering”: it introduces productive friction that prevents fragile changes and preserves institutional memory.

Core product principles (SSOT for philosophy; see DOC-03):
- Correctness > Probability
- Archaeology > Greenfield
- Architecture as Code (diagrams must not lie)
- Evidence > Examples
- Local-first privacy by default

Assumptions (initial; must be confirmed in DOC-05):
- MVP targets senior/staff engineers and legacy maintainers working in regulated or reliability-sensitive environments.
- MVP supports one primary language ecosystem end-to-end for verification (PBT) and at least one additional ecosystem for graph navigation and blast radius.
- External connectors (issue trackers/chat) are opt-in and enterprise-friendly (self-hosted compatible where possible).

4) Requirements
4.1 Functional Requirements (REQ-F-###)

Product Positioning & Modes
REQ-F-001 — Modes of Operation
- Oculus SHALL support three interaction modes:
  - Explore: read-only insights (graph navigation, archaeology, impact previews).
  - Recommend: proposes change plans and verification steps, without applying changes by default.
  - Gate: enforces policy and blocks commits/merges when required checks fail.

REQ-F-002 — Refusal/De-escalation
- In Gate mode, Oculus SHALL refuse to apply or approve changes when:
  - required invariants/contracts for the affected “critical surface” are missing, OR
  - blast radius exceeds policy thresholds without an approved CR, OR
  - required verification evidence is missing or failing.

Repository Onboarding & Indexing
REQ-F-003 — Project Initialization
- Oculus SHALL initialize a project workspace with:
  - local storage directory (e.g., `.oculus/`),
  - configuration file (`oculus.yml` or equivalent),
  - schema/version markers for the Knowledge Graph.

REQ-F-004 — Local Indexing Pipeline
- Oculus SHALL build and persist a Knowledge Graph from:
  - source code structure (entities and relationships),
  - Git history (commits, authorship, timestamps, messages),
  - test inventory and documentation inventory (where detectable).
- Indexing SHALL support incremental updates.

REQ-F-005 — Knowledge Graph Query API (CLI-Level)
- Oculus SHALL expose CLI commands to query:
  - dependencies (imports/calls/inheritance/overrides),
  - ownership/hotspots (change frequency, churn),
  - documentation references (README/API docs touched),
  - test coverage proxies (test files linked to entities where inferable).

Archaeology (“Why”) Features
REQ-F-006 — Deep Context (“Why”) Output
- Oculus SHALL provide an archaeology command that, for a selected entity, outputs:
  - what it does (current behavior),
  - when it changed materially (key commits),
  - why it changed (linked PR/ticket references where available),
  - risk hints (fragility signals: churn, revert history, incident links if connected).
- Output SHALL be producible as a SSOT Context Note (CTX-###).

REQ-F-007 — Context Linkage
- Oculus SHALL support linking code entities to external artifacts (opt-in connectors):
  - PRs, issues/tickets, and optionally chat threads.
- Linkage SHALL be stored as provenance in the Knowledge Graph with source attribution.

Architecture as Code (Diagram-Driven)
REQ-F-008 — Authoritative Diagram Sources
- Oculus SHALL support architecture diagrams as text sources (e.g., Mermaid) and treat selected diagrams as authoritative.
- Oculus SHALL validate diagram syntax and maintain stable identifiers for nodes representing key modules.

REQ-F-009 — Bidirectional Traceability Between Diagrams and Code
- Oculus SHALL map diagram nodes to code entities via explicit mapping rules:
  - path globs, module/package names, or tags.
- When diagram-authoritative constraints are enabled, Oculus SHALL detect and report divergence:
  - “diagram declares dependency A→B but code lacks it” and
  - “code introduces dependency A→C not allowed by diagram”.

Blast Radius & Change Planning
REQ-F-010 — Blast Radius Report
- Given a proposed change (file path(s), symbol(s), or diff), Oculus SHALL compute and output:
  - direct dependents and transitive dependents,
  - impacted tests (direct/heuristic),
  - impacted docs (references/heuristic),
  - impacted diagram constraints (if enabled),
  - risk score and rationale (policy-driven).
- Report SHALL be exportable as an SSOT evidence artifact.

REQ-F-011 — Change Plan Generation
- Oculus SHALL generate a structured change plan that includes:
  - steps, impacted artifacts, required migrations,
  - required verification tasks (PBT/spec checks),
  - rollback plan template,
  - required SSOT updates (REQ/ADR/CR triggers).
- In Recommend mode, the plan SHALL be proposed before any code edits.

Verification & Evidence
REQ-F-012 — Invariants/Contracts Registry
- Oculus SHALL maintain a registry of invariants/contracts:
  - per module/service boundary or per critical surface,
  - with status (draft/active/deprecated),
  - linked to evidence and ADRs where relevant.
- Invariants SHALL be storable in SSOT (as text artifacts).

REQ-F-013 — Property-Based Testing (Baseline)
- Oculus SHALL support PBT generation and execution for MVP-supported ecosystem(s):
  - generate strategies/generators,
  - run configurable iterations,
  - record seeds and counterexamples.
- Results SHALL be captured as SSOT evidence and referenced by PR/CR.

REQ-F-014 — Specification Mining (Optional)
- When enabled, Oculus SHALL generate formal/spec-like artifacts from:
  - natural-language intent, OR
  - code patterns,
  producing a spec representation (format(s) TBD).
- If a checker/model tool is configured, Oculus SHALL execute it and capture results as evidence.

Gatekeeper Integration
REQ-F-015 — Policy Configuration
- Oculus SHALL support policy profiles (e.g., Default, Enterprise, High-Assurance) that define:
  - what is “critical surface”,
  - required checks by change type,
  - thresholds for blast radius,
  - block vs warn rules,
  - evidence retention rules.

REQ-F-016 — Commit/PR Boundary Enforcement
- Oculus SHALL integrate with at least one boundary in MVP:
  - pre-commit hook OR CI gate (minimum),
  and SHOULD support both in v1.
- On failure, Oculus SHALL produce a structured report with:
  - failed checks, remediation steps, and links to evidence.

Privacy & External Interactions
REQ-F-017 — Local-First Default
- Oculus SHALL function with all core features offline.
- External connectors and LLM calls SHALL be disabled by default.

REQ-F-018 — Data Egress Controls
- If external calls are enabled, Oculus SHALL enforce:
  - allowlist of paths/symbols eligible for sharing,
  - redaction rules,
  - preflight secret scanning,
  - audit logs of what was shared and why.

TUI “Cockpit”
REQ-F-019 — Architecture View
- The TUI SHALL render an interactive architecture/dependency view:
  - node navigation, expand/collapse, focus on a symbol/module,
  - ability to preview prospective changes and highlight newly introduced edges.

REQ-F-020 — Spec/Invariant Panel
- The TUI SHALL display active invariants/contracts for the selected scope and surface violations or pending requirements.

REQ-F-021 — Chronoscope (Temporal Panel)
- The TUI SHALL show a timeline for a selected entity:
  - key commits, authorship, churn indicators,
  - links to CTX notes and external artifacts if connected.

4.2 Non-Functional Requirements (REQ-NFR-###; measurable)

REQ-NFR-001 — Offline Operation
- 100% of Explore mode core features SHALL function offline:
  - index (from local repo), query, blast radius, TUI navigation.

REQ-NFR-002 — Reproducibility
- For a given commit hash and config, blast radius outputs SHALL be deterministic.
- For PBT runs, Oculus SHALL store seeds and run configuration to reproduce counterexamples.

REQ-NFR-003 — Performance Targets (MVP Baseline)
- Incremental indexing after a small change (≤ 10 files changed) SHALL complete within 60 seconds on a defined reference machine class (to be specified in DOC-05).
- Blast radius computation for a single-symbol change SHALL complete within 10 seconds on the same reference machine class.

REQ-NFR-004 — Usability (CLI)
- CLI commands SHALL provide:
  - consistent exit codes,
  - machine-readable output option (e.g., JSON) for reports,
  - stable command naming and help text.

REQ-NFR-005 — Usability (TUI)
- TUI SHALL be keyboard-driven and operable without a mouse.
- TUI SHALL remain usable on standard terminal sizes (minimum size to be defined) with graceful degradation.

REQ-NFR-006 — Security: No Silent Egress
- With external calls disabled, Oculus SHALL perform zero network requests.
- With external calls enabled, every egress event SHALL be logged with payload class (redacted/summary/snippet), destination, and policy rule permitting it.

REQ-NFR-007 — Evidence Integrity
- Evidence artifacts SHALL be written with checksums (or equivalent integrity markers) and referenced by immutable identifiers (date + artifact_id + repo hash).

REQ-NFR-008 — Extensibility
- The extension mechanism SHALL allow adding:
  - a new language analyzer, OR
  - a new connector,
  without modifying the core binary beyond registering the plugin (exact mechanism defined in DOC-11/DOC-20).

REQ-NFR-009 — Quality Metrics (Product Success)
- Oculus SHALL track product success using quality-oriented KPIs per release:
  - Change Failure Rate proxy (rollbacks/hotfix tags) reduction target (to be set),
  - Mean Time To Safe Change (MTTSC) reduction target (to be set),
  - Onboarding time for a new maintainer (time-to-first-safe-change) reduction target (to be set).
- Speed metrics (lines generated, acceptance rate) SHALL NOT be primary KPIs.

5) Deliverables
- PRD-approved scope and user journeys (this document).
- MVP CLI commands: init, index, query, archaeology, blast-radius, verify, gate, view (TUI).
- Knowledge Graph storage with schema versioning and migration plan.
- PBT integration for MVP-supported ecosystem(s) with evidence capture.
- Policy profiles and configuration schema.
- SSOT artifacts generated/updated by workflows:
  - CTX notes, evidence reports, CR/ADR triggers.
- CI or pre-commit integration for gatekeeper enforcement (minimum one boundary).
- Release artifacts for MVP distribution (packaging targets per DOC-13).

6) Acceptance Criteria & Verification (AC-###; testable)

AC-001 — MVP Explore Workflow (Offline)
- Given a local repo:
  - Oculus initializes, indexes, and answers dependency queries offline.
  - TUI opens and navigates an architecture view for a selected module.

AC-002 — Archaeology Output
- For a selected function/class/module:
  - Oculus produces a “Why” report including key commits and churn indicators.
  - Oculus can export the output as CTX-### under SSOT structure.

AC-003 — Blast Radius Correctness (Controlled Repo)
- Using a controlled fixture repo with known dependencies:
  - Oculus blast radius output matches the known impacted set within an agreed tolerance (exact tolerance defined in DOC-05).

AC-004 — PBT Evidence Capture
- Oculus generates and runs PBT for a fixture module:
  - stores seeds/config,
  - stores counterexample if found,
  - writes evidence under SSOT evidence path with a summary.

AC-005 — Gatekeeper Enforcement
- When configured policy requires PBT:
  - a failing run blocks commit/PR boundary and emits a structured failure report referencing evidence.
  - a passing run allows progress and emits a success report.

AC-006 — Privacy Guarantees
- With external calls disabled:
  - verified by network instrumentation that no outbound requests occur.
- With external calls enabled and allowlist disallowing a path:
  - Oculus blocks sending content from that path and logs the denial.

AC-007 — Diagram Constraint Reporting (If Enabled)
- With an authoritative diagram defining allowed dependencies:
  - Oculus reports any divergence introduced by a change plan prior to code modification.

7) Governance (SSOT)
7.1 SSOT definition + update rules
- This PRD is SSOT for product scope, personas, and success metrics.
- Any change to:
  - target personas,
  - product modes (Explore/Recommend/Gate),
  - offline-first default,
  requires CR-### approval (per DOC-01).

7.2 ADR process
- Architectural impacts implied by PRD requirements MUST be captured as ADRs before implementation merges, including:
  - Knowledge Graph storage choice,
  - plugin system boundaries,
  - policy engine design,
  - evidence storage format.

7.3 Change control
- Any change to gatekeeper behavior or privacy egress rules requires:
  - CR-###,
  - Security review sign-off,
  - QA/Verification review sign-off.

7.4 Roles & responsibilities (RACI if relevant)
- Accountable: Product Owner (scope and outcomes).
- Responsible: Engineering Lead (implementation feasibility), QA Lead (verification standards), Security Lead (privacy posture).
- Consulted: SRE/Operations (operability), Documentation Owner (SSOT integrity).
- Informed: Delivery Lead and stakeholders.

8) Risks & mitigations (RISK-###)

RISK-001 — Perceived Slowness / Over-Strictness
- Mitigation: default policy begins in Explore/Recommend; Gate mode opt-in; tiered warn/block; clear ROI metrics.

RISK-002 — False Positives in Gatekeeper Blocking
- Mitigation: reproducible evidence; deterministic reports; allow controlled overrides with audited rationale; improve heuristics via fixtures.

RISK-003 — Performance Degradation on Large Repos
- Mitigation: incremental indexing; caching; bounded queries; performance budgets; staged language support.

RISK-004 — Connector/LLM Privacy Regression
- Mitigation: secure defaults; allowlists; redaction; preflight secret scanning; audit logs; security tests in CI.

RISK-005 — Graph Schema Migration Failures
- Mitigation: schema versioning; migration tooling; backup/restore; runbooks; automatic recovery checks.

RISK-006 — Philosophy Drift Toward “Speed Metrics”
- Mitigation: enforce KPIs centered on correctness and understanding; prohibit speed metrics as primary; require evidence artifacts for gated changes.

9) Open questions (OQ-###)

OQ-001 — MVP Language Ecosystems
- Which ecosystems are MVP priorities for:
  - graph entity extraction,
  - PBT integration,
  - test discovery?

OQ-002 — Connector Minimum Set
- Which are required in MVP: GitHub vs GitLab; Jira vs Linear; any chat source?

OQ-003 — Gate Boundary for MVP
- Should MVP implement pre-commit hooks, CI gating, or both?

OQ-004 — Diagram Authority Strategy
- Which diagrams are authoritative in MVP, and what is the mapping strategy between diagram nodes and code?

OQ-005 — Evidence Storage Policy
- Commit evidence into git vs CI artifacts vs hybrid; retention duration defaults; handling large artifacts.

OQ-006 — Policy Profiles
- What are the default profiles and thresholds for:
  - “critical surfaces”,
  - blast radius limits,
  - required verification checks?

OQ-007 — Licensing and Distribution
- Open-source vs source-available vs commercial; how plugins/connectors are licensed.

10) Appendix

A) Primary user journeys (MVP)
1. Explore: “Understand before changing”
- User selects module → sees architecture view → opens chronoscope → reads archaeology report → exports CTX note.

2. Recommend: “Plan change safely”
- User proposes change → Oculus computes blast radius → proposes change plan → identifies required SSOT updates and checks.

3. Gate: “Block unsafe merges”
- User runs gatekeeper → failing invariant/PBT blocks → report references evidence → user fixes → re-run passes.

B) Non-goals (explicit)
- Autocomplete-first coding.
- “Generate full feature from a sentence” workflows.
- Cloud-mandatory operation.
- Claiming absolute correctness guarantees without scoped evidence.

C) Definitions
- Critical surface: a module/interface boundary requiring heightened evidence and review, defined by policy.
- Evidence: stored, reproducible artifacts proving checks executed and outcomes observed for a specific repo state.
- Blast radius: transitive set of affected entities (code/tests/docs/diagrams) for a proposed change.

