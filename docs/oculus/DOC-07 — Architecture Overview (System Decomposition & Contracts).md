DoC++: Architecture Overview — Oculus (System Decomposition & Contracts)

doc_id: DOC-07

version: v0.1

status: Draft

owner: Architect / Tech Lead

audience: Engineering, Security, QA/Verification, SRE/Operations, Product

last_updated_utc: 2025-12-18T00:00:00Z

1) Purpose
Define the high-level technical architecture of Oculus such that:
- components, interfaces, and data contracts are explicit,
- “Correctness-First” and “Local-First Privacy” principles are enforceable by design,
- auditability and determinism are first-class constraints.

2) Scope
2.1 In-Scope
- System decomposition (modules/services within the CLI binary and supporting assets).
- Data flows between modules, including trust boundaries.
- Public interfaces: CLI commands, report schemas, configuration schema, plugin contracts.
- Persistence: local Knowledge Graph store, evidence store, caches.
- Security and privacy boundaries for connectors and LLM egress (at a high level; details in DOC-12).
- Operational hooks: logging, diagnostics, recovery entry points.

2.2 Out-of-Scope
- Detailed Knowledge Graph schema (DOC-08).
- Detailed connector mapping for each vendor (DOC-11).
- Detailed security controls/compliance mapping (DOC-12).
- Runbook-level procedures (DOC-16/17).

3) Context & Background
Oculus differs from speed-first agents by enforcing:
- evidence and invariants prior to approval (“Gatekeeper”),
- archaeology (“why”) powered by temporal/provenance analysis,
- architecture-as-code with diagram authority checks,
- local-first operation with explicit, auditable external interactions.

Therefore the architecture must:
- represent code + history + context as structured knowledge (graph),
- provide deterministic analysis outputs (blast radius),
- integrate verification toolchains and persist evidence,
- implement policy as a central decision engine,
- isolate risk-bearing integrations (connectors, LLM) behind explicit trust boundaries.

4) Requirements
4.1 Functional Requirements (REQ-F-###)

REQ-F-001 — Single-Binary CLI/TUI Core (MVP)
- Oculus SHALL deliver as a single executable for MVP, embedding:
  - CLI command router,
  - TUI renderer,
  - KG engine access layer,
  - policy engine,
  - evidence writer,
  - connector/LLM gateways (disabled by default).

REQ-F-002 — Modular Internal Architecture
- Oculus SHALL implement internal modules with explicit interfaces:
  - Indexer
  - KG Store
  - Query Engine
  - Blast Radius Engine
  - Archaeology Engine
  - Diagram Authority Engine
  - Verification Orchestrator
  - Policy Engine
  - Report Renderer (text + JSON)
  - Evidence Manager
  - Connector Gateway
  - LLM Gateway
  - Plugin Host
  - TUI Frontend
  - Telemetry/Diagnostics (opt-in; minimal by default)

REQ-F-003 — Configuration Contract
- Oculus SHALL load a validated configuration file (e.g., `oculus.yml`) with:
  - schema_version,
  - policy profile selection,
  - critical surface definitions,
  - diagram authority toggles and mapping rules,
  - verification backends config,
  - egress policy (allowlists, redaction modes),
  - plugin enablement and compatibility constraints.

REQ-F-004 — Persistent Local Stores
- Oculus SHALL persist:
  - KG database under `.oculus/` (or configured path),
  - evidence artifacts under SSOT evidence path rules (DOC-01),
  - caches for connector metadata (opt-in, policy governed).

REQ-F-005 — Deterministic Reports
- Oculus SHALL produce deterministic outputs for:
  - blast radius,
  - gatekeeper decisions,
  - archaeology summaries,
  given a fixed repo revision and configuration.

REQ-F-006 — Explicit Trust Boundaries
- Oculus SHALL treat the following as distinct trust zones:
  - Local Repo Zone (code, git history, local docs)
  - Local Stores Zone (KG DB, evidence store, caches)
  - External Connectors Zone (issues/PR/chat APIs)
  - External LLM Zone (if enabled)
- Cross-zone data flow SHALL be mediated by policy enforcement and audit logging.

REQ-F-007 — Plugin Isolation
- Oculus SHALL execute plugins in an isolation strategy that prevents KG corruption:
  - failure containment,
  - strict input/output schemas,
  - explicit capability declaration (what plugin may read/write).

REQ-F-008 — Report Schemas as Public API
- JSON report schemas (blast radius, gate, verify, archaeology, diagram divergence) SHALL be versioned and treated as public interfaces.

4.2 Non-Functional Requirements (REQ-NFR-###; measurable)

REQ-NFR-001 — Offline First
- Core components SHALL function without network access:
  - Indexer (local), KG Store/Query, Blast Radius, TUI navigation, Evidence Manager.

REQ-NFR-002 — No Silent Egress
- External zones (connectors/LLM) SHALL be disabled by default and SHALL require explicit enablement plus allowlists/redaction.

REQ-NFR-003 — Crash Resilience
- KG Store SHALL be crash-resilient with detectable corruption and documented recovery entry points.

REQ-NFR-004 — Determinism
- For a fixed repo revision and config, analysis outputs SHALL be reproducible across runs (allowing timestamp normalization in logs).

REQ-NFR-005 — Performance Budgets
- Architecture SHALL support meeting DOC-05 performance budgets via incremental indexing and bounded queries.

5) Deliverables
- Component diagram (authoritative Mermaid) under `/ssot/diagrams/ARCH-OVERVIEW.mmd`.
- Module interface contracts:
  - config schema definition,
  - report JSON schema definitions,
  - plugin contract specification stub (expanded in DOC-20).
- ADRs for foundational choices:
  - ADR-001 KG storage engine selection,
  - ADR-002 plugin isolation approach,
  - ADR-003 policy engine rule format,
  - ADR-004 evidence format + integrity mechanism.

6) Acceptance Criteria & Verification (AC-###; testable)
AC-001 — Architecture Diagram Exists and Parses
- `/ssot/diagrams/ARCH-OVERVIEW.mmd` exists, parses successfully in CI, and is referenced by DOC-07.

AC-002 — Public Schemas Versioned
- JSON schemas exist for:
  - blast radius, gate report, verify report, archaeology report, diagram divergence report,
  and each includes `schema_version`.

AC-003 — Trust Boundary Enforcement
- With default config, attempts to invoke connector/LLM calls fail closed and produce an audit event “BLOCKED_EGRESS_DISABLED”.

AC-004 — Plugin Failure Containment
- A deliberately crashing test plugin does not corrupt KG and produces a contained error with a stable exit code.

AC-005 — Deterministic Output
- Re-running blast radius for the same fixture repo commit produces identical JSON (normalized fields excluded).

7) Governance (SSOT)
7.1 SSOT definition + update rules
- This document is SSOT for system decomposition and component boundaries.
- Component boundary changes require:
  - ADR update (or new ADR),
  - CR-### if public interfaces change.

7.2 ADR process
- ADR REQUIRED for any change to:
  - KG storage engine,
  - report schema contracts,
  - plugin isolation mechanisms,
  - egress policy mechanisms,
  - diagram authority semantics.

7.3 Change control
- Changes to public CLI surface, JSON schemas, KG schema, or egress rules require CR-###.

7.4 Roles & responsibilities (RACI if relevant)
- Accountable: Architect/Tech Lead.
- Responsible: Engineering leads for each module; Security Lead for trust boundaries; QA Lead for determinism and evidence checks; SRE Lead for operability.
- Consulted: Product Owner (scope), Documentation Owner (SSOT integrity).
- Informed: Delivery Lead and stakeholders.

8) Risks & mitigations (RISK-###)
RISK-001 — Monolithic binary becomes unmaintainable
- Mitigation: strict internal module interfaces; plugin host separation; maintain ADRs for boundary decisions.

RISK-002 — KG store choice blocks performance or portability
- Mitigation: ADR-001 with benchmark-driven selection; abstraction layer enabling swap; fixture-based regression tests.

RISK-003 — Plugin ecosystem creates safety risk
- Mitigation: capability declarations, sandboxing/isolation, signed plugins (future), strict schemas.

RISK-004 — Determinism undermined by nondeterministic inputs (time, concurrency)
- Mitigation: deterministic scheduling where feasible; fixed seeds; normalization of timestamps in reports; reproducibility tests.

RISK-005 — Privacy regressions via connectors/LLM
- Mitigation: default-off; allowlists; redaction; secret scanning; auditable logs; security CI gates.

9) Open questions (OQ-###)
OQ-001 — Core implementation language
- Rust vs Go final selection (affects TUI library choice and plugin isolation mechanism).

OQ-002 — KG storage engine selection criteria
- Benchmark thresholds and enterprise constraints (encryption, portability).

OQ-003 — Plugin isolation approach
- In-process with strict boundaries vs out-of-process sandbox (WASM/OS process).

OQ-004 — Report schema stability policy
- How long are schema versions supported; deprecation policy.

OQ-005 — Diagram authority semantics
- Enforcement scope: module dependencies only vs data flows/service calls too (phased?).

10) Appendix

A) Component Decomposition (Logical)
1. CLI Router
2. Config Loader/Validator
3. Indexer
4. Knowledge Graph Store (KG DB)
5. Query Engine
6. Blast Radius Engine
7. Archaeology Engine
8. Diagram Authority Engine
9. Verification Orchestrator (PBT + optional formal)
10. Policy Engine (central decision point)
11. Evidence Manager
12. Report Renderer (Text/JSON)
13. Connector Gateway (opt-in)
14. LLM Gateway (opt-in)
15. Plugin Host
16. TUI Frontend
17. Diagnostics (logs, bundles)

B) Data Stores (Physical)
- `.oculus/graph.db` (example)
- `.oculus/cache/` (connector caches; policy-governed)
- `/ssot/evidence/...` (verification evidence; release/audit ready)

C) Trust Boundary Rules (Summary)
- Local→External: only via policy-approved, audited egress with minimization.
- External→Local: connector data treated as untrusted; must be validated and tagged with provenance.
- Plugin writes: restricted to declared outputs; KG writes mediated by KG access layer.

D) Suggested Mermaid Sketch (to be created as ARCH-OVERVIEW.mmd)
- CLI/TUI → Policy Engine → (Indexer/KG/Blast/Archaeology/Verify)
- Connectors + LLM behind Policy + Audit Log
- Evidence Manager writes SSOT evidence

