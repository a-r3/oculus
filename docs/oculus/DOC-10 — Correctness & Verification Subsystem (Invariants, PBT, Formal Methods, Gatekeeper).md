DoC++: Correctness & Verification Subsystem — Oculus (Invariants, PBT, Formal Methods, Gatekeeper)

doc_id: DOC-10

version: v0.1

status: Draft

owner: QA/Verification Lead (with Architect co-ownership)

audience: Engineering, QA/Verification, Security, SRE/Operations, Product

last_updated_utc: 2025-12-18T00:00:00Z

1) Purpose
Specify the implementation-grade design for Oculus’s “conscience” layer:
- how invariants are defined, stored, and enforced,
- how Property-Based Testing (PBT) is generated and executed,
- how optional specification mining and formal checks integrate safely,
- how evidence is produced and persisted,
- how Gatekeeper decisions are made deterministically and explainably.

2) Scope
2.1 In-Scope
- Invariant lifecycle and registry (create/activate/deprecate).
- Verification Orchestrator (planner + runner + evidence writer).
- PBT integration (baseline correctness mechanism).
- Optional formal methods integration (spec mining + model checking) behind explicit enablement.
- Evidence format requirements and reproducibility hooks.
- Gatekeeper evaluation model (policy → required checks → PASS/WARN/BLOCK).

2.2 Out-of-Scope
- Selecting the KG storage engine (ADR-001; DOC-08 concerns).
- Detailed connector implementations (DOC-11).
- Full compliance mapping and encryption specifics (DOC-12).
- Packaging and distribution details (DOC-13).

3) Context & Background
LLM-assisted development increases risk of subtle, systemic bugs (races, invariants violations, boundary conditions). Unit tests validate examples; they do not prove properties broadly. Oculus is designed to prevent unsafe changes by:
- forcing explicit invariants (what must never be violated),
- generating verification evidence before merge,
- blocking unsafe commits/PRs (Gatekeeper) with explainable reasons.

4) Requirements
4.1 Functional Requirements (REQ-F-###)

A. Invariants / Contracts
REQ-F-001 — Invariant Registry (Authoritative)
- Oculus SHALL maintain an invariant registry containing:
  - invariant_id (INV-###),
  - title,
  - scope binding (PolicySurface/Module/Type/Function/API),
  - severity (INFO/WARN/BLOCK),
  - status (DRAFT/ACTIVE/DEPRECATED),
  - backend type (PBT, SPEC, LINT, MANUAL),
  - SSOT reference path(s),
  - evidence link(s).

REQ-F-002 — Invariant Storage as Text
- Invariants SHALL be stored as text artifacts under SSOT:
  - `/ssot/invariants/INV-###-<slug>.md`
  including: statement, rationale, scope, and verification method.

REQ-F-003 — Scope Binding Rules
- Oculus SHALL support binding invariants to code via:
  - symbol_id(s),
  - file/module globs,
  - diagram node IDs (for architecture constraints),
  - policy surfaces (critical surface definitions).
- Bindings SHALL be explicit; implicit binding is not allowed for BLOCK-level invariants.

REQ-F-004 — Invariant Activation
- Oculus SHALL treat only ACTIVE invariants as enforceable.
- Promoting DRAFT → ACTIVE requires:
  - evidence plan defined,
  - reviewer approval per policy (QA + ARCH minimum for BLOCK severity).

REQ-F-005 — Invariant Deprecation
- Deprecating an ACTIVE invariant requires:
  - CR-###,
  - rationale,
  - replacement or explicit removal justification.

B. Verification Orchestrator
REQ-F-010 — Verification Plan Generation
- Given a change set and policy profile, Oculus SHALL generate a verification plan that includes:
  - required checks (by type and scope),
  - execution order,
  - tool configurations (timeouts, iterations),
  - evidence output paths.

REQ-F-011 — Verification Execution
- Oculus SHALL execute the plan and produce:
  - per-check results,
  - aggregated outcome,
  - evidence artifacts stored per DOC-01.

REQ-F-012 — Verification Backends (Minimum)
- Oculus SHALL support at minimum:
  - PBT backend for at least one MVP language ecosystem.
- Oculus SHOULD support:
  - “Spec backend” (optional formal methods) when enabled and configured.

REQ-F-013 — Deterministic Runner
- Verification runs SHALL be reproducible via:
  - stored seeds (PBT),
  - stored tool versions,
  - stored configuration snapshot,
  - fixed repo commit hash reference.

C. Property-Based Testing (Baseline)
REQ-F-020 — PBT Scaffolding Generation
- Oculus SHALL generate PBT scaffolding for supported ecosystem(s), including:
  - property templates,
  - generators/strategies,
  - integration with existing test runners.

REQ-F-021 — Property Discovery Assistance
- Oculus SHALL assist in identifying candidate properties from:
  - invariant statements,
  - code patterns (e.g., commutativity, idempotence, monotonicity),
  but MUST mark these as “suggested” until accepted by user or policy.

REQ-F-022 — PBT Execution Controls
- PBT execution SHALL be configurable:
  - iterations (default per profile),
  - timeout,
  - seed control (fixed seed option),
  - max shrink steps (where applicable),
  - parallelism (optional).

REQ-F-023 — Counterexample Capture
- On failure, Oculus SHALL capture:
  - minimal counterexample(s),
  - seeds,
  - reproduction command,
  - stack trace or failure context,
  stored as evidence.

D. Specification Mining & Formal Checks (Optional)
REQ-F-030 — Opt-In Formal Toolchain
- Formal methods support SHALL be disabled by default and enabled only via explicit config:
  - selected spec format(s),
  - selected checker tools,
  - allowed scopes.

REQ-F-031 — Spec Mining Output
- When enabled, Oculus SHALL produce spec artifacts stored under SSOT:
  - `/ssot/specs/SPEC-###-<slug>.<ext>`
  with provenance:
  - source inputs used (intent text/code references),
  - assumptions and limitations.

REQ-F-032 — Checker Execution & Evidence
- When enabled and configured, Oculus SHALL execute checker tools and store:
  - tool output logs,
  - counterexamples (if any),
  - reproduction steps,
  as evidence artifacts.

REQ-F-033 — Safety: No “Proof” Claims Without Tool Output
- Oculus SHALL never claim a property is proven unless:
  - a configured formal checker ran successfully,
  - the result is stored as evidence,
  - the scope and assumptions are explicit.

E. Evidence Artifacts
REQ-F-040 — Evidence Directory Contract
- Evidence SHALL be written to:
  - `/ssot/evidence/<yyyy-mm-dd>/<artifact_id>/...`
  with `artifact_id` referencing the triggering entity:
  - PR/commit candidate ID, CR-###, or INV-###.

REQ-F-041 — Evidence Index Manifest
- Each evidence bundle SHALL include an index manifest file containing:
  - repo_commit,
  - executed checks list (IDs),
  - tool versions,
  - configuration snapshot,
  - seeds (if applicable),
  - checksums for included files.

REQ-F-042 — Evidence Schema
- Verification outputs SHALL include a machine-readable summary JSON with:
  - `schema_version`,
  - per-check status,
  - durations,
  - PASS/WARN/BLOCK mapping inputs (policy rule IDs),
  - evidence paths.

F. Gatekeeper Decision Model
REQ-F-050 — Policy-to-Checks Resolution
- Gatekeeper SHALL resolve required checks based on:
  - policy profile,
  - change classification (API/schema/critical surface),
  - impacted invariants (ACTIVE),
  - blast radius risk level.

REQ-F-051 — PASS/WARN/BLOCK Rules
- Gatekeeper decisions SHALL be deterministic:
  - BLOCK if any required BLOCK-severity invariant fails or required evidence is missing.
  - WARN if WARN-severity checks fail but policy allows warn-only.
  - PASS if all required checks succeed.

REQ-F-052 — Explainable Reports
- Gatekeeper output SHALL include:
  - decision,
  - triggered policy rules,
  - failing checks,
  - remediation steps,
  - links to evidence artifacts,
  - override options (only if policy permits).

REQ-F-053 — Overrides (Audited)
- When policy allows overrides, Gatekeeper SHALL require:
  - explicit reason,
  - user identity,
  - reference to CR-### or incident ID,
  and SHALL log an audit entry.

4.2 Non-Functional Requirements (REQ-NFR-###; measurable)

REQ-NFR-001 — Reproducibility
- A failing verification run SHALL be reproducible via stored evidence in ≤ 1 command (replay).

REQ-NFR-002 — Deterministic Decisions
- Gatekeeper decisions SHALL not depend on wall-clock timing or nondeterministic ordering.

REQ-NFR-003 — Performance Budgets
- Verification execution overhead SHALL be configurable per profile; “Default” profile SHALL complete within a bounded budget for typical changes (final thresholds in DOC-05 + benchmark ADR).

REQ-NFR-004 — Safety-by-Default
- Formal checks and any external tool invocation that may access network SHALL be disabled by default unless explicitly enabled.

REQ-NFR-005 — Auditability
- Every BLOCK decision SHALL have:
  - a stable reason code,
  - a policy rule ID,
  - evidence links, and
  - a reproducibility hook.

5) Deliverables
- SSOT templates:
  - `/ssot/templates/INV-template.md`
  - `/ssot/templates/SPEC-template.md`
- Verification report JSON schemas:
  - `verify_report.schema.json`
  - `gate_report.schema.json`
- PBT integration implementation for MVP language(s).
- Formal toolchain integration stubs behind feature flags.
- Evidence writer and manifest generator.

6) Acceptance Criteria & Verification (AC-###; testable)
AC-001 — Invariant Registry Works
- Creating INV-001 (DRAFT) produces SSOT artifact and registry entry; activating requires approvals per policy.

AC-002 — PBT Failure Reproducible
- A known failing property in fixtures produces evidence with seed/counterexample and replays successfully.

AC-003 — Gatekeeper Blocks Missing Evidence
- For a critical surface requiring PBT, a change without evidence produces BLOCK with a reason code and remediation.

AC-004 — Deterministic Gate Decision
- Re-running gatekeeper for the same change set and repo commit produces identical decision and report JSON.

AC-005 — Formal Checks Opt-In Only
- With defaults, no formal checker runs; when enabled, checker outputs are captured and referenced correctly.

AC-006 — No Unbacked Proof Claims
- Attempting to label a property as proven without stored checker evidence fails validation (policy/CI check).

7) Governance (SSOT)
7.1 SSOT definition + update rules
- DOC-10 is SSOT for verification and gatekeeper semantics.
- Invariant and spec templates are SSOT; changes require CR-###.

7.2 ADR process
- ADR REQUIRED for:
  - PBT library selection per language (ADR-011),
  - formal toolchain selection and scope rules (ADR-012),
  - evidence integrity mechanism (ADR-004 reference; may be refined).

7.3 Change control
- Breaking changes to:
  - gate decision rules,
  - evidence schema,
  - invariant severity semantics,
  require CR-### and schema version bump.

7.4 Roles & responsibilities (RACI if relevant)
- Accountable: QA/Verification Lead.
- Responsible: Verification engineers implementing orchestrator and evidence capture.
- Consulted: Architect (scope binding semantics), Security Lead (tool invocation safety), SRE Lead (CI integration).
- Informed: Product Owner (policy impact on UX), Documentation Owner (SSOT integrity).

8) Risks & mitigations (RISK-###)
RISK-001 — Developers bypass gatekeeper
- Mitigation: CI enforcement; audited overrides; integrate into PR checks; publish “why blocked” clarity.

RISK-002 — Too many false positives
- Mitigation: confidence scoring; policy tuning; staged rollout (warn-first); maintain fixtures and regression tests.

RISK-003 — PBT generation produces low-value properties
- Mitigation: property suggestions require acceptance; prioritize invariants tied to critical surfaces; library best practices.

RISK-004 — Formal methods complexity deters adoption
- Mitigation: optional; targeted; tooling templates; surface counterexamples clearly; no “PhD required” default.

RISK-005 — Evidence sprawl and storage cost
- Mitigation: retention policies, compression, evidence indexing, large artifact pointers.

9) Open questions (OQ-###)
OQ-001 — MVP PBT language targets
- Which ecosystem(s) are MVP: Python (Hypothesis), Rust (proptest/quickcheck), Go (rapid/gopter), TS (fast-check)?

OQ-002 — Default policy thresholds
- Iterations/timeouts per profile; when does Gate block vs warn by default?

OQ-003 — Invariant format conventions
- Are invariants written as plain English + structured fields, or do we require a semi-formal DSL?

OQ-004 — Formal toolchain selection
- Which tools are acceptable in enterprise offline environments; licensing constraints?

10) Appendix

A) Invariant Severity Semantics
- INFO: documented expectation; never gates.
- WARN: gates only in High-Assurance profile; otherwise warning.
- BLOCK: mandatory in Gate mode; cannot merge without pass or audited override (if allowed).

B) Example Gate Report Fields (Conceptual)
- schema_version
- repo_commit
- policy_profile
- change_classification
- decision (PASS/WARN/BLOCK)
- triggered_rules[]
- checks[] {check_id, status, duration_ms, evidence_link}
- remediation[]
- override_allowed (bool) + override_requirements

C) Evidence Manifest Fields (Minimum)
- repo_commit
- run_id
- executed_checks (IDs)
- tool_versions
- config_snapshot_hash
- seeds/counterexamples references
- checksums list

