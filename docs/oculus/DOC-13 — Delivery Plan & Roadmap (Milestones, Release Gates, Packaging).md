DoC++: Delivery Plan & Roadmap — Oculus (Milestones, Release Gates, Packaging)

doc_id: DOC-13

version: v0.1

status: Draft

owner: Delivery Lead / Program Manager

audience: Sponsors, Product, Engineering, Security, QA/Verification, SRE/Operations

last_updated_utc: 2025-12-18T00:00:00Z

1) Purpose
Define the delivery roadmap for Oculus with:
- phased scope (MVP → v1),
- measurable exit criteria and release gates,
- documentation and SSOT milestones,
- packaging/distribution plan suitable for local-first and enterprise constraints.

2) Scope
2.1 In-Scope
- Milestones, workstreams, and deliverables sequencing.
- Release gates (quality, security, determinism, evidence).
- Packaging targets and upgrade/migration approach (KG schema + config).
- Resource roles and ownership per milestone.
- Risk-driven roadmap adjustments and scope control via CR process.

2.2 Out-of-Scope
- Detailed operating runbooks (DOC-16).
- Incident playbooks (DOC-17).
- Deep technical designs (DOC-07/08/10/11/12 remain authoritative for architecture/security).

3) Context & Background
Oculus’s differentiation (correctness, archaeology, evidence) requires a roadmap that ships value early without compromising the philosophy. Delivery must avoid:
- “speed-first feature creep” (accidental Cursor clone),
- shipping without determinism and auditability,
- adding connectors/LLM features before policy and no-egress guarantees are hardened.

4) Requirements
4.1 Functional Requirements (REQ-F-###)

REQ-F-001 — Phased Delivery
- The roadmap SHALL deliver Oculus in phases:
  - Phase 0: SSOT + scaffolding
  - Phase 1: KG + core CLI
  - Phase 2: Blast radius + TUI
  - Phase 3: Verification (PBT) + evidence
  - Phase 4: Gatekeeper + CI integration
  - Phase 5: Optional integrations + archaeology hardening
  - Phase 6: Hardening + packaging + release

REQ-F-002 — Milestone Exit Criteria
- Each milestone SHALL have explicit exit criteria that include:
  - functional completion,
  - determinism checks,
  - security/no-egress checks (where relevant),
  - documentation completeness (SSOT artifacts updated),
  - acceptance criteria from DOC-06 satisfied for the milestone scope.

REQ-F-003 — Release Gating Policy
- Releases SHALL not ship unless:
  - required tests pass (DOC-06),
  - no-egress default is proven (DOC-12),
  - schema migrations are tested (DOC-08),
  - evidence bundles are generated and traceable (DOC-01/10/12).

REQ-F-004 — Schema & Config Migration Discipline
- Any KG schema or report schema change SHALL:
  - bump schema version,
  - include migration tooling and tests,
  - ship with rollback guidance.

REQ-F-005 — Packaging & Distribution
- MVP SHALL ship with at least one supported installation method (e.g., single binary release + checksum).
- v1 SHALL provide OS-specific packaging plan (e.g., Homebrew, apt, winget/choco) aligned to enterprise offline needs.

4.2 Non-Functional Requirements (REQ-NFR-###; measurable)

REQ-NFR-001 — Predictable Delivery Cadence
- The roadmap SHALL define target release milestones and avoid “open-ended” phases by using explicit exit criteria rather than calendar-only goals.

REQ-NFR-002 — Quality Over Speed
- A milestone SHALL be considered incomplete if it lacks:
  - determinism validation for new public outputs,
  - evidence capture for verification changes,
  - security/no-egress validation for any feature that could cause egress.

REQ-NFR-003 — Minimal Supported Surface
- MVP SHALL keep scope narrow:
  - limited language ecosystem(s),
  - limited connector set (possibly none in MVP if policy/security not ready),
  to ensure correctness and maintainability.

5) Deliverables
- Roadmap with phases, milestones, and exit criteria (this document).
- Release gate checklist per milestone.
- Packaging plan (MVP + v1).
- Migration policy for KG schema, config schema, and report schemas.
- Documentation milestone mapping to DoC++ plan (DOC-01..DOC-20).

6) Acceptance Criteria & Verification (AC-###; testable)

AC-001 — Milestones Have Exit Criteria
- Each milestone in Section 10 includes:
  - deliverables,
  - required tests,
  - required SSOT updates,
  - “done” signals tied to ACs in DOC-06 and controls in DOC-12.

AC-002 — Release Gate Checklist Exists
- A checklist exists and is used in CI/release process for at least:
  - no-egress proof,
  - determinism snapshot suite,
  - schema migration tests,
  - SBOM and vulnerability scan (release).

AC-003 — Packaging Artifact Integrity
- Release artifacts include checksums and verification instructions; if signing is implemented, signatures verify.

7) Governance (SSOT)
7.1 SSOT definition + update rules
- DOC-13 is SSOT for the delivery roadmap and release gates.
- Any scope change affecting milestone deliverables requires CR-###.

7.2 ADR process
- ADR REQUIRED for:
  - packaging toolchain selection,
  - supported OS targets,
  - upgrade and migration mechanism for KG/config.

7.3 Change control
- Roadmap changes MUST be recorded in CR-### with:
  - scope impact analysis,
  - risks,
  - updated exit criteria.

7.4 Roles & responsibilities (RACI if relevant)
- Accountable: Delivery Lead / Program Manager.
- Responsible:
  - Engineering Lead (technical deliverables),
  - QA Lead (verification gates),
  - Security Lead (no-egress + policy),
  - SRE Lead (packaging, release automation).
- Consulted: Product Owner (scope and prioritization), Documentation Owner (SSOT).
- Informed: Sponsors and stakeholders.

8) Risks & mitigations (RISK-###)
RISK-001 — Scope creep toward speed-first features
- Mitigation: enforce DOC-03 non-goals; require CR for major additions; prioritize evidence and archaeology.

RISK-002 — Performance surprises late in the cycle
- Mitigation: introduce benchmarks early (Phase 1/2) and regressions gates in CI.

RISK-003 — Determinism breaks due to concurrency or external data
- Mitigation: deterministic IDs; snapshot fixtures; avoid connector dependency for gating unless explicitly configured.

RISK-004 — Security regressions from premature connector/LLM features
- Mitigation: ship connectors only after policy, allowlists, audit logs, and no-egress tests are hardened.

RISK-005 — Migration pain (KG schema evolution)
- Mitigation: schema versioning from day 1; migration tests; documented rollback/rebuild.

9) Open questions (OQ-###)
OQ-001 — MVP OS targets
- Linux vs macOS primary; Windows timing (v1?).

OQ-002 — MVP language ecosystem(s)
- Which language(s) will be first-class for parsing and PBT?

OQ-003 — Connector inclusion in MVP
- Do we ship without connectors in MVP to reduce risk, or include one issue+PR connector?

OQ-004 — Distribution model
- Open-source vs commercial; how this affects packaging and signing.

10) Appendix

A) Workstreams
- WS-1: SSOT + CI governance (DOC-01/CI checks)
- WS-2: KG core (parsing + storage + queries)
- WS-3: Blast radius + reporting
- WS-4: TUI cockpit
- WS-5: Verification (invariants + PBT) + evidence
- WS-6: Gatekeeper + CI integration
- WS-7: Privacy/policy + audit logging
- WS-8: Integrations/connectors (opt-in)
- WS-9: Packaging/release + migrations
- WS-10: Fixtures/benchmarks + regression gates

B) Milestones (Phased)

M0 — Foundations (SSOT + scaffolding)
- Deliverables:
  - DOC-01, DOC-02 approved (or at least reviewed)
  - repo scaffolding, CI skeleton, SSOT_INDEX
- Exit criteria:
  - SSOT checks in CI (traceability baseline)
  - default no-egress test harness stub exists

M1 — KG MVP (Index + Query)
- Deliverables:
  - indexer creates KG snapshot for a repo commit
  - `oculus index`, `oculus query deps/rdeps`
  - fixture_small and golden outputs
- Exit criteria:
  - KG determinism tests passing (DOC-06 AC-003/004)
  - schema versioning in place (DOC-08 AC-006 baseline)

M2 — Blast Radius + Report Contracts
- Deliverables:
  - `oculus blast-radius` + JSON schema
  - snapshot tests and explainability paths
- Exit criteria:
  - blast radius reproducibility (DOC-08 AC-003)
  - report schema versioning and snapshots stable (DOC-06 AC-002/005)

M3 — TUI Cockpit MVP
- Deliverables:
  - `oculus view` TUI: architecture view + chronoscope stub + invariants panel stub
- Exit criteria:
  - TUI core navigation test passes (DOC-06 AC-015)
  - performance baseline for TUI responsiveness captured

M4 — Verification Baseline (PBT + Evidence)
- Deliverables:
  - invariant registry (INV) + PBT generation/execution for MVP language
  - evidence writer + manifest
- Exit criteria:
  - reproducible PBT failure replay (DOC-06 AC-007; DOC-10 AC-002)
  - evidence metadata completeness (DOC-06 AC-008)

M5 — Gatekeeper (CI boundary)
- Deliverables:
  - `oculus gate` with PASS/WARN/BLOCK report
  - CI integration for at least one boundary
- Exit criteria:
  - gatekeeper blocks missing evidence (DOC-06 AC-009/010)
  - no-egress default proven (DOC-12 AC-001)

M6 — Archaeology Hardening (CTX + Significance)
- Deliverables:
  - archaeology report + CTX export
  - chronoscope enriched view
- Exit criteria:
  - archaeology determinism + “Do Not Guess” compliance (DOC-09 AC-003/006)

M7 — Optional Integrations (Opt-in)
- Deliverables:
  - one issue tracker + one PR host connector (if chosen)
  - caching + contract tests
- Exit criteria:
  - connector contract tests pass; policy blocks disallowed calls (DOC-11 AC-002/005)

M8 — Release Hardening & Packaging
- Deliverables:
  - packaging pipeline, checksums, (optional) signing
  - SBOM + vuln scan gates
  - migration docs + runbooks drafts
- Exit criteria:
  - release gate checklist passes (DOC-12 AC-006; DOC-13 AC-002/003)

C) Release Gates (Minimum for MVP)
- Functional:
  - index/query/blast/view/verify/gate flows succeed on fixture repos
- Determinism:
  - snapshot suites stable; reproducibility tests passing
- Security:
  - no-egress default; secret scan preflight blocks
- Evidence:
  - evidence manifests generated and referenced by gate decisions
- Docs:
  - DOC-01..DOC-07 reviewed; SSOT_INDEX updated; templates present

