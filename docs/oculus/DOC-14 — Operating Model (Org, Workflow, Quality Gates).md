DoC++: Operating Model — Oculus (Org, Workflow, Quality Gates)

doc_id: DOC-14

version: v0.1

status: Draft

owner: SRE/Operations Lead (with Delivery + QA + Security co-ownership)

audience: Engineering, QA/Verification, Security, SRE/Operations, Delivery, Product

last_updated_utc: 2025-12-18T00:00:00Z

1) Purpose
Define how Oculus is built, changed, released, and operated day-to-day, with an operating model that enforces:
- SSOT discipline (DOC-01),
- evidence-first engineering (DOC-10),
- no-silent-egress security posture (DOC-12),
- determinism and auditability (DOC-06).

2) Scope
2.1 In-Scope
- Team structure and responsibilities (RACI) for build/release/ops.
- Development workflow (branching, PR rules, code review, SSOT linkage).
- CI/CD pipelines and required quality/security gates.
- Release process, versioning, and artifact publication.
- Support model: issues triage, diagnostics, and escalation.
- Metrics/SLIs for product quality (local-first tooling) and delivery health.

2.2 Out-of-Scope
- Detailed runbooks (DOC-16).
- Incident response playbooks (DOC-17).
- Deep security control mappings (DOC-12 remains authoritative).

3) Context & Background
Oculus is not a “fast code generator”; it is a correctness and understanding engine. Therefore, the operating model must prevent:
- undocumented decisions,
- untraceable code changes,
- regressions in determinism/evidence behavior,
- privacy regressions via connectors/LLM egress,
- schema migration breakage for KG/evidence.

4) Requirements
4.1 Functional Requirements (REQ-F-###)

A. Org & Ownership
REQ-F-001 — Clear Ownership Per Domain
- The project SHALL assign a Domain Owner for:
  - KG/Indexer
  - Verification/Gatekeeper
  - TUI/UX
  - Integrations/Connectors
  - Security/Policy/Egress
  - Release/Packaging
  - Documentation/SSOT
- Each domain SHALL have an on-call escalation path (at least during release windows).

REQ-F-002 — RACI for Operational Decisions
- Operational decisions (release readiness, hotfix approval, security exceptions) SHALL follow a documented RACI.

B. Development Workflow
REQ-F-010 — Branching Model
- The project SHALL use a clear branching model:
  - `main` protected (no direct pushes),
  - feature branches via PR,
  - release tags for published versions.

REQ-F-011 — PR Requirements
- Every PR SHALL:
  - link at least one SSOT artifact (REQ/ADR/CR/CTX) unless TRIVIAL per DOC-01,
  - include verification evidence links when changing gate-related or verification behavior,
  - include a “risk notes” section when impacting critical surfaces.

REQ-F-012 — Review Requirements
- PRs SHALL require minimum reviews:
  - 1 engineering reviewer (always),
  - Security reviewer for policy/egress/auth changes,
  - QA reviewer for gate/evidence/schema changes,
  - SRE reviewer for release/packaging/upgrade changes.

C. CI/CD Gates
REQ-F-020 — CI Gate: Determinism & Snapshots
- CI SHALL run determinism tests and snapshot suites for:
  - blast radius,
  - archaeology reports,
  - gate reports,
  failing on drift unless explicitly approved via CR for schema/format change.

REQ-F-021 — CI Gate: No-Silent-Egress
- CI SHALL include automated tests verifying:
  - default config yields zero outbound calls,
  - policy blocks disallowed egress and logs correctly.

REQ-F-022 — CI Gate: Schema Migrations
- CI SHALL test KG schema migrations and report schema compatibility per versioning rules.

REQ-F-023 — CI Gate: Supply Chain
- CI SHALL perform:
  - dependency vulnerability scanning,
  - SBOM generation for release candidates,
  - license checks (policy-defined).

REQ-F-024 — CI Gate: Evidence Artifact Validation
- CI SHALL validate that evidence artifacts (when produced in tests) contain:
  - repo_commit,
  - tool versions,
  - config snapshot,
  - checksums manifest.

D. Release Management
REQ-F-030 — Versioning Policy
- The project SHALL use semantic versioning (SemVer) for the Oculus binary:
  - MAJOR: breaking CLI/report/KG schema changes,
  - MINOR: new features compatible with existing configs/schemas,
  - PATCH: bug fixes and non-breaking improvements.

REQ-F-031 — Release Checklist
- Each release SHALL run a checklist requiring:
  - passing CI gates,
  - updated release notes,
  - migration notes if schema/config changed,
  - signed artifacts (if enabled),
  - evidence bundle index published.

REQ-F-032 — Artifact Publication
- Release artifacts SHALL include:
  - binary/package,
  - checksums,
  - SBOM (release),
  - schema versions (KG/report),
  - verification instructions.

REQ-F-033 — Hotfix Policy
- Hotfixes SHALL be allowed only for:
  - security issues,
  - data corruption risks,
  - critical functional regressions,
  and SHALL require:
  - expedited reviews,
  - retroactive CR-### and postmortem note (CTX or incident doc).

E. Support & Diagnostics
REQ-F-040 — Diagnostics Bundle
- Oculus SHALL provide a command to generate a diagnostics bundle that includes:
  - version info,
  - config (redacted),
  - schema versions,
  - recent audit log summaries (redacted),
  - last index timestamps and error summaries,
  without including sensitive source code by default.

REQ-F-041 — Triage Workflow
- The project SHALL maintain an issue triage workflow with:
  - severity levels,
  - response SLAs (internal),
  - security escalation path.

F. Operational Metrics
REQ-F-050 — Quality KPIs (Aligned to Philosophy)
- The project SHALL track release health using:
  - regression rate (bugs introduced per release),
  - determinism drift incidents,
  - false gate blocks rate (policy UX),
  - mean time to diagnose (MTTD) using diagnostics bundles,
  rather than code-generation throughput metrics.

4.2 Non-Functional Requirements (REQ-NFR-###; measurable)

REQ-NFR-001 — Release Predictability
- Each release SHALL be reproducible from tagged source with pinned toolchain and documented build steps.

REQ-NFR-002 — Audit Readiness
- For each release, an auditor SHALL be able to trace:
  - a gate decision → policy rule → evidence manifest → repo commit,
  using published artifacts.

REQ-NFR-003 — Operational Safety
- Default settings SHALL remain safe-by-default across releases:
  - no silent egress,
  - minimal caching,
  - restrictive file permissions,
  unless changed by an approved CR with Security sign-off.

REQ-NFR-004 — Backward Compatibility Discipline
- Breaking changes SHALL be announced in release notes and require a MAJOR bump and migration guidance.

5) Deliverables
- `/ssot/ops/OPERATING-MODEL.md` (derived from this document; optional duplication avoided if DOC-14 stored as SSOT doc)
- CI pipeline definition and gate scripts:
  - determinism/snapshot gates,
  - no-egress gates,
  - migration gates,
  - SBOM/vuln scan gates,
  - evidence validation gates.
- Release checklist template:
  - `/ssot/templates/RELEASE-CHECKLIST.md`
- Support triage SOP:
  - `/ssot/ops/TRIAGE.md`
- Diagnostics bundle spec:
  - `/ssot/ops/DIAGNOSTICS-BUNDLE.md`

6) Acceptance Criteria & Verification (AC-###; testable)
AC-001 — Protected Main + PR Enforcement
- `main` is protected; PRs require checks and approvals.

AC-002 — CI Gates Active
- CI fails on:
  - determinism drift,
  - snapshot drift,
  - any outbound network request in default mode tests,
  - migration test failures,
  - missing evidence metadata in test-generated artifacts.

AC-003 — Release Checklist Executed
- A release tag cannot be created (or cannot be published) unless the checklist is completed and attached to the release artifacts.

AC-004 — Diagnostics Bundle Redaction
- Diagnostics bundle excludes raw source code and secrets by default; includes sufficient metadata for triage.

AC-005 — Audit Traceability Demonstration
- For a sample gate BLOCK in fixtures, the trace chain can be demonstrated end-to-end from report to evidence to commit.

7) Governance (SSOT)
7.1 SSOT definition + update rules
- DOC-14 is SSOT for operational workflow, CI/release gates, and responsibilities.
- Changes to CI gate semantics require CR-###.

7.2 ADR process
- ADR REQUIRED for:
  - build toolchain selection and pinning strategy,
  - signing approach,
  - diagnostics bundle content rules.

7.3 Change control
- Any change affecting:
  - release versioning rules,
  - required approvals,
  - security gating,
  requires CR-### and updated templates.

7.4 Roles & responsibilities (RACI if relevant)
- Accountable: SRE/Operations Lead.
- Responsible:
  - Engineering Lead (implementation compliance),
  - QA Lead (test gates),
  - Security Lead (no-egress + policy gates),
  - Delivery Lead (release coordination),
  - Documentation Owner (SSOT integrity).
- Consulted: Product Owner (policy UX tradeoffs).
- Informed: Sponsors and stakeholders.

8) Risks & mitigations (RISK-###)
RISK-001 — Gate fatigue (too many blocks)
- Mitigation: staged rollouts; warn-first profiles; measure false block rate; improve explainability and remediation.

RISK-002 — CI becomes slow and discourages contribution
- Mitigation: split fast PR gates vs nightly; cache builds; keep fixture repos small; performance tests nightly.

RISK-003 — Security posture erodes over time
- Mitigation: no-egress tests mandatory; Security sign-off required for policy changes; audit log reviews.

RISK-004 — Release migration breaks users
- Mitigation: schema versioning discipline; migration docs; rollback strategy; pre-release RC validation.

RISK-005 — Lack of operational clarity in enterprise deployments
- Mitigation: diagnostics bundles; runbooks; clear support SLAs; minimal required dependencies.

9) Open questions (OQ-###)
OQ-001 — Contribution model
- Open-source contributors vs internal only; impact on review requirements and signing.

OQ-002 — Release cadence expectation
- Is release cadence monthly, quarterly, or event-driven? (Operating model supports any; choose for planning.)

OQ-003 — Where diagnostics bundles are stored/shared
- Local file only, or optional secure upload endpoint for enterprise support?

10) Appendix

A) Minimal PR Checklist (Template)
- SSOT link (REQ/ADR/CR/CTX) or TRIVIAL label
- Tests added/updated
- Determinism impacts assessed (snapshots updated only via CR if format change)
- Privacy impact assessed (no-egress unchanged; policy updates reviewed)
- Evidence links for verification/gate changes
- Migration notes if schema/config changed

B) Release Gate Checklist (Minimum)
- Full test suite pass (DOC-06)
- No-egress default proof (DOC-12)
- Schema migration tests pass (DOC-08)
- SBOM generated and vuln scan pass (DOC-12)
- Release notes + migration notes complete
- Checksums (and signatures if enabled) published
- Evidence bundle index published

