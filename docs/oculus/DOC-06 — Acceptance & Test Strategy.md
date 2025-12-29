DoC++: Acceptance & Test Strategy — Oculus (Correctness-First CLI/TUI Agent)

doc_id: DOC-06

version: v0.1

status: Draft

owner: QA/Verification Lead

audience: Engineering, QA/Verification, Security, SRE/Operations, Product

last_updated_utc: 2025-12-18T00:00:00Z

1) Purpose
Define a deterministic, audit-ready verification strategy for Oculus, ensuring:
- correctness of Knowledge Graph (KG) construction and queries,
- correctness and reproducibility of blast radius outputs,
- correctness and reproducibility of verification evidence (PBT/spec checks),
- safety of gatekeeper decisions (PASS/WARN/BLOCK),
- privacy guarantees (no silent egress),
- operability and recovery readiness for local-first deployments.

2) Scope
2.1 In-Scope
- Test levels: unit, integration, end-to-end (E2E), performance, security/privacy, compatibility, and recovery tests.
- Golden fixture repositories for deterministic expected outputs.
- Evidence capture format and storage rules aligned with DOC-01.
- CI gating policy for releases (merge gates and release gates).
- Coverage requirements for CLI, TUI, KG, plugins/connectors, and policy engine.

2.2 Out-of-Scope
- Testing third-party external systems beyond connector contract boundaries (their uptime/correctness is not owned).
- Formal verification of all algorithms; formal tooling tests cover integration and consistency, not universal proof.
- Benchmarking of unrelated infrastructure (e.g., CI runners outside defined reference environment).

3) Context & Background
Oculus is designed to prevent “vibe coding” drift by introducing productive friction:
- It must be able to justify decisions with evidence.
- It must be reproducible and auditable.
- It must default to offline behavior and must never leak sensitive data silently.
Therefore, the test strategy emphasizes determinism, artifacted evidence, and policy explainability.

4) Requirements
4.1 Functional Requirements (REQ-F-###)

Test Strategy Coverage
REQ-F-001 — Requirements-to-Tests Traceability
- The project SHALL maintain a traceability mapping from REQ-F/REQ-NFR to test cases and suites.

REQ-F-002 — Golden Fixture Repositories
- The project SHALL maintain versioned fixture repos (“goldens”) with known dependency graphs and histories, used for deterministic expected outputs.

REQ-F-003 — Deterministic Snapshot Testing for Reports
- Blast radius reports, archaeology reports, and gatekeeper reports SHALL have snapshot tests with stable normalization rules (timestamps and non-deterministic fields normalized).

REQ-F-004 — Evidence Artifact Validation
- Verification evidence output SHALL be validated by tests for:
  - required metadata presence (repo hash, tool versions, config snapshot),
  - reproducibility hooks (seeds/counterexamples),
  - integrity markers (checksums or equivalent).

REQ-F-005 — Offline / No-Egress Tests
- The project SHALL include automated tests that prove:
  - default configuration performs zero outbound network calls,
  - attempts to egress when disallowed are blocked and logged.

REQ-F-006 — Gatekeeper Decision Tests
- The project SHALL include tests that assert gatekeeper outcomes for defined scenarios:
  - PASS for compliant changes,
  - WARN for policy warnings,
  - BLOCK for missing evidence or failing checks,
  with explainable output referencing policy rules and evidence.

REQ-F-007 — KG Schema Migration Tests
- The project SHALL include automated tests for KG schema upgrades and safe failure on downgrade/unknown versions.

REQ-F-008 — Recovery & Corruption Handling Tests
- The project SHALL include tests for:
  - detection of KG corruption (simulated),
  - safe recovery path (rebuild / restore),
  - prevention of silent partial data usage.

REQ-F-009 — TUI Interaction Tests (Minimum)
- The project SHALL include automated tests for core TUI flows:
  - open view, navigate nodes, open invariant panel, open chronoscope,
  and non-crash behavior under constrained terminal sizes.

4.2 Non-Functional Requirements (REQ-NFR-###; measurable)

REQ-NFR-001 — Deterministic Test Runs
- Test suites SHALL produce deterministic pass/fail outcomes under pinned toolchain versions and fixed fixture inputs.

REQ-NFR-002 — Performance Regression Gates
- The project SHALL define performance benchmarks and fail CI when regressions exceed thresholds (defined in DOC-05).

REQ-NFR-003 — Security Regression Gates
- The project SHALL include automated checks for:
  - no-egress default,
  - policy enforcement,
  - secrets scanning behavior,
  - audit log writes for egress attempts.

REQ-NFR-004 — Evidence Retention for Releases
- For each release tag, CI SHALL publish verification evidence bundles (or pointers) sufficient for audit review.

5) Deliverables
D-001 — Test Plan Index
- `/ssot/tests/TEST_INDEX.md` listing test suites, owners, and what REQs they cover.

D-002 — Fixtures / Golden Repos
- `/fixtures/` containing:
  - `fixture_small/` (minimal graph)
  - `fixture_history/` (rich commit history, reverts, churn)
  - `fixture_polyglot/` (multi-language edges if supported)
  - `fixture_diagrams/` (authoritative diagrams + mappings)
  - `fixture_privacy/` (files containing synthetic secrets to test blocking)
  - `fixture_migration/` (KG schema versions for migration testing)

D-003 — Snapshot Corpus
- Deterministic snapshots for:
  - blast radius JSON,
  - archaeology reports,
  - gatekeeper PASS/WARN/BLOCK outputs,
  - diagram divergence reports.

D-004 — CI Gate Definitions
- A documented CI pipeline that enforces:
  - unit/integration/E2E requirements,
  - performance budgets,
  - security/no-egress guarantees,
  - artifact generation for evidence.

D-005 — Evidence Bundle Format
- Standard layout for CI-produced evidence bundles:
  - evidence index file,
  - checksums,
  - run configuration and tool versions.

6) Acceptance Criteria & Verification (AC-###; testable)

Traceability & Completeness
AC-001 — REQ Coverage Map Exists
- `TEST_INDEX.md` exists and maps every MVP-tagged REQ (per DOC-05 tagging) to at least one test suite.

AC-002 — Snapshot Stability Rules Implemented
- Report snapshots normalize non-deterministic fields (timestamps, random IDs) and remain stable across repeated runs.

Knowledge Graph Correctness
AC-003 — KG Build Determinism
- For each fixture repo at a fixed commit hash, full indexing produces equivalent KG query results across ≥ 3 consecutive runs.

AC-004 — KG Query Correctness
- For fixture repos, query outputs (deps, reverse deps, hotspots) match expected golden outputs.

Blast Radius Correctness
AC-005 — Blast Radius Ground Truth Matching
- For controlled change scenarios in fixtures, blast radius includes all required impacted entities and excludes known non-impacted entities (exact inclusion/exclusion lists stored in fixtures).

Archaeology Correctness
AC-006 — Archaeology Key Commit Extraction
- For `fixture_history`, archaeology output includes the expected “key commits” set and references known associated artifacts (e.g., simulated ticket IDs).

Verification Evidence
AC-007 — PBT Evidence Includes Repro Hooks
- PBT failures store seeds, minimized counterexample inputs, and a single-command reproduction instruction validated by an automated “replay” test.

AC-008 — Evidence Metadata Completeness
- Each evidence artifact includes:
  - repo commit hash,
  - tool version(s),
  - config snapshot,
  - integrity markers,
  validated by automated schema checks.

Gatekeeper Safety
AC-009 — Gatekeeper Blocks Without Required Evidence
- For a policy requiring PBT on critical surfaces, a change touching those surfaces without evidence produces BLOCK and outputs a structured report referencing the missing requirement/policy rule.

AC-010 — Gatekeeper Explains Decisions
- Each PASS/WARN/BLOCK report includes:
  - decision,
  - triggered policy rule(s),
  - failing checks (if any),
  - remediation steps,
  - evidence links (if any).

Privacy & Security
AC-011 — No Silent Egress (Default)
- With default config, network instrumentation confirms zero outbound requests for core workflows (index/query/view/blast/verify with local-only).

AC-012 — Policy Blocks Disallowed Egress
- With LLM/connectors enabled but allowlist disallowing certain paths, attempted egress is blocked and an audit log entry is created.

Schema Migration & Recovery
AC-013 — KG Migration Works
- Upgrade from KG schema version N to N+1 for `fixture_migration` succeeds and preserves expected query outputs.

AC-014 — Corruption Handling is Safe
- Simulated KG corruption causes Oculus to refuse unsafe operations and provide a recovery path (rebuild/restore) without producing misleading results.

TUI Stability
AC-015 — TUI Core Navigation Works
- Automated tests validate opening the TUI and performing minimal navigation flows without crash across supported terminal sizes.

Performance Regression
AC-016 — Performance Budgets Enforced
- Benchmarks for incremental indexing and blast radius meet REQ-NFR thresholds; CI fails on regressions beyond allowed delta.

7) Governance (SSOT)
7.1 SSOT definition + update rules
- This document is SSOT for verification strategy and acceptance gates.
- Any change to release gates or evidence requirements requires a CR-###.

7.2 ADR process
- ADR REQUIRED for:
  - benchmark harness selection and measurement rules,
  - network instrumentation approach for “no-egress” proof,
  - snapshot normalization rules that may affect audit interpretation.

7.3 Change control
- Changes affecting:
  - gatekeeper policy semantics,
  - evidence artifact formats,
  - JSON schema versions for reports,
  MUST be accompanied by:
  - CR-###,
  - updated snapshots/fixtures,
  - backwards compatibility notes (or explicit breaking change declaration).

7.4 Roles & responsibilities (RACI if relevant)
- Accountable: QA/Verification Lead (verification completeness and release gates).
- Responsible:
  - Engineering Lead (test implementation and fixtures maintenance),
  - Security Lead (privacy/no-egress validation),
  - SRE/Operations Lead (performance harness and release artifact publication).
- Consulted: Product Owner (acceptance scope), Documentation Owner (SSOT compliance).
- Informed: Delivery Lead and stakeholders.

8) Risks & mitigations (RISK-###)
RISK-001 — Flaky tests due to nondeterminism (randomness, time)
- Mitigation: pin toolchains, normalize timestamps, seed all randomness, freeze time in tests where feasible.

RISK-002 — Snapshot brittleness slowing development
- Mitigation: normalize fields; snapshot only externally visible contracts; require schema version bumps for intentional format changes.

RISK-003 — Insufficient ground truth for blast radius correctness
- Mitigation: fixture repos explicitly encode expected impacts; expand fixtures as new edge types are introduced; require new fixtures with new features.

RISK-004 — Performance tests unstable across machines
- Mitigation: define a reference environment; use relative regression thresholds; isolate noisy neighbors in CI; record environment metadata.

RISK-005 — “No-egress” proof incomplete
- Mitigation: combine approaches:
  - OS-level network sandbox/deny-by-default,
  - instrumentation assertions,
  - negative tests that intentionally attempt egress.

RISK-006 — Evidence artifacts grow too large
- Mitigation: compress bundles; store pointers for large artifacts; define retention tiers and truncation rules via policy.

9) Open questions (OQ-###)
OQ-001 — Reference environment definition
- What OS/CPU/RAM baseline and toolchain pinning is required for performance gates?

OQ-002 — Fixture repo licensing and distribution
- Should fixtures be public, internal, or dual (synthetic public + private enterprise)?

OQ-003 — TUI testing approach
- Which technique will be used: headless terminal emulation, snapshot rendering, or event-driven simulation?

OQ-004 — Evidence storage location
- Will evidence be committed to git for fixtures only, with releases stored as CI artifacts, or hybrid?

OQ-005 — Connector test strategy
- Will connectors be tested via:
  - recorded HTTP fixtures (VCR style),
  - contract tests against a local mock server,
  - both?

10) Appendix

A) Test Levels and Ownership
- Unit: parsing, policy evaluation, schema validation (Engineering)
- Integration: KG build, migrations, connectors against mocks (Engineering + QA)
- E2E: CLI flows, gatekeeper flows, evidence generation, offline tests (QA)
- Security: no-egress, secret scanning preflight, audit logs (Security + QA)
- Performance: indexing and blast radius benchmarks (SRE + QA)
- Recovery: corruption simulation, rebuild/restore (SRE + QA)

B) CI Gate Recommendations (MVP)
- Required on every PR:
  - Unit + Integration
  - Offline/no-egress default test
  - Snapshot suite (contract stability)
- Required on main branch nightly:
  - E2E suite
  - Performance benchmarks
- Required for release tag:
  - Full suite + evidence bundle publication + checksum manifest

C) Normalization Rules (for snapshots)
- Normalize: timestamps, absolute paths, machine hostnames, randomized IDs
- Preserve: repo commit hash, schema versions, policy rule IDs, evidence paths, exit codes

D) Report Contract Baseline
- Each report MUST include:
  - `schema_version`
  - `repo_commit`
  - `command`
  - `policy_profile`
  - `decision` (if gate)
  - `findings[]` with stable IDs
  - `evidence_links[]` (when applicable)

