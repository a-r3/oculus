DoC++: SSOT Charter — Oculus (Correctness-First CLI Agent)

doc_id: DOC-01

version: v0.1

status: Draft

owner: Documentation Architect

audience: Product, Engineering, Security, QA, SRE/Operations, Delivery/Program Management

last_updated_utc: 2025-12-18T00:00:00Z

1) Purpose
Define a Single Source of Truth (SSOT) for the Oculus project and enforce governance rules that prevent “vibe coding” drift by ensuring every change is traceable to: (a) an explicit intent, (b) explicit invariants/specs, and (c) verification evidence.

2) Scope
2.1 In-Scope
- SSOT definition, authoritative artifact list, and precedence rules.
- SSOT repository structure and lifecycle (draft → review → approved).
- ADR (Architecture Decision Record) process and identifiers.
- Change control workflow and required evidence (including correctness/verification evidence).
- Roles & responsibilities for SSOT stewardship (RACI).
- Audit-readiness requirements for documents and change history.

2.2 Out-of-Scope
- Full product feature specification (handled in DOC-04 PRD / DOC-05 Requirements Catalog).
- Detailed system architecture and data model (handled in DOC-07/08).
- Security controls and compliance mapping (handled in DOC-12).
- Runbooks and incident playbooks (handled in DOC-16/17).

3) Context & Background
Oculus is positioned as an “anti-speed” CLI/TUI agent that optimizes for correctness and understanding, not code throughput. The project’s philosophy requires introducing productive friction: invariants, formalization (where feasible), and verification evidence prior to code changes. Therefore, SSOT must:
- Preserve intent (“why”) alongside implementation (“what”).
- Preserve temporal context (history/provenance) as a first-class artifact.
- Make architecture and invariants executable/checked, not merely descriptive.
- Prevent divergence between documentation, diagrams, and code.

4) Requirements
4.1 Functional Requirements (REQ-F-###)
REQ-F-001 — SSOT Root & Repository
- The project SHALL maintain an SSOT root directory at repository path: `/ssot/`.
- The SSOT root SHALL be version-controlled in the same VCS as the codebase.

REQ-F-002 — SSOT Index (Artifact Registry)
- The project SHALL maintain `/ssot/SSOT_INDEX.md` listing every SSOT artifact with:
  - artifact_id, title, file path, owner role, status, last_updated_utc, and precedence tier.

REQ-F-003 — Precedence Rules (Conflict Resolution)
- The project SHALL apply the following precedence order when artifacts disagree:
  1) Approved ADRs (ADR-###) for architectural decisions and constraints.
  2) Approved Requirements Catalog entries (REQ-F/REQ-NFR) for product/system requirements.
  3) Approved PRD (DOC-04) for product intent and user outcomes.
  4) Approved SOW/Charter (DOC-02) for contractual scope and deliverables.
  5) Code and tests as implementation evidence, constrained by ADRs/REQs.
- Any detected conflict SHALL produce a “Delta Note” section in the lower-precedence artifact, referencing the higher-precedence artifact and a Change Request (CR-###).

REQ-F-004 — Decision Capture via ADR
- Any architectural decision with cross-module impact SHALL be recorded as an ADR before merging.
- ADRs SHALL be stored at `/ssot/adrs/ADR-###-<slug>.md`.

REQ-F-005 — Change Control via CR
- Any change that modifies:
  - public APIs/CLIs, data schemas, persistence formats, graph schema, verification policies, or security posture
  SHALL require a Change Request (CR-###) prior to merge.
- CRs SHALL be stored at `/ssot/changes/CR-###-<slug>.md`.

REQ-F-006 — Traceability (Bidirectional Links)
- Every PR/merge SHALL reference at least one:
  - REQ (REQ-F/REQ-NFR), ADR (ADR-###), or CR (CR-###).
- Every REQ/ADR/CR SHALL reference the implementing PR(s) and verification evidence location(s).

REQ-F-007 — Verification Evidence as SSOT
- Verification evidence SHALL be stored in a deterministic location:
  - `/ssot/evidence/<yyyy-mm-dd>/<artifact_id>/...`
- Evidence SHALL include at minimum:
  - test results summaries, PBT seeds/countersamples (if any), formal model checks (if any), and “blast radius” reports (if applicable).

REQ-F-008 — “Living Documentation” Synchronization
- Any diagram treated as authoritative SHALL be stored as text-based source (e.g., Mermaid) in:
  - `/ssot/diagrams/`
- A CI check SHALL validate that diagrams referenced as “authoritative” are present and parseable.

REQ-F-009 — Institutional Memory Artifacts
- Archaeology outputs (why/context summaries) SHALL be captured as “Context Notes” when produced for critical modules:
  - `/ssot/context/CTX-###-<slug>.md`
- Context Notes SHALL link to commits, tickets, and ADRs where available.

REQ-F-010 — Roles & Approvals
- Each SSOT artifact SHALL declare: owner, reviewers, status.
- “Approved” status SHALL require explicit reviewer sign-off as defined in RACI (Section 7.4).

4.2 Non-Functional Requirements (REQ-NFR-###; measurable)
REQ-NFR-001 — Auditability
- 100% of approved SSOT artifacts SHALL be immutable except via CR-### (tracked changes with reviewer identity and timestamp).

REQ-NFR-002 — Traceability Coverage
- ≥ 95% of merged PRs per release SHALL link to at least one SSOT artifact (REQ/ADR/CR).
- Exceptions SHALL be labeled “TRIVIAL” and limited to: typos, comments, formatting-only changes.

REQ-NFR-003 — Deterministic Evidence Retention
- Verification evidence for each release tag SHALL be retained for ≥ 12 months (configurable to enterprise policy) and stored under `/ssot/evidence/` or attached as CI artifacts with stable links.

REQ-NFR-004 — Review Latency Budget
- SSOT changes (REQ/ADR/CR) SHALL receive initial reviewer response within:
  - 2 business days (standard) or 1 business day (security-critical changes).

REQ-NFR-005 — Accessibility & Portability
- SSOT SHALL be readable offline (no hard dependency on SaaS-only tooling).
- SSOT formats SHALL be plain text (Markdown/YAML) to enable local-first operation.

REQ-NFR-006 — Consistency Checks
- CI SHALL fail if:
  - an approved ADR is missing required fields,
  - an artifact_id is duplicated,
  - a referenced artifact path does not exist,
  - a PR lacks SSOT linkage (unless TRIVIAL).

5) Deliverables
- `/ssot/SSOT_INDEX.md` (artifact registry)
- `/ssot/README.md` (SSOT overview and operating rules)
- `/ssot/templates/`:
  - ADR template
  - CR template
  - REQ entry template (if managed separately from DOC-05)
  - Evidence summary template
  - Context Note template
- `/ssot/adrs/` (ADR log)
- `/ssot/changes/` (Change Requests log)
- `/ssot/evidence/` (verification evidence store)
- `/ssot/diagrams/` (authoritative diagrams)
- `/ssot/context/` (institutional memory artifacts)

6) Acceptance Criteria & Verification (AC-###; testable)
AC-001 — SSOT Root Exists
- Verify repository contains `/ssot/` with `README.md` and `SSOT_INDEX.md`.

AC-002 — Artifact Registry Completeness
- Verify every SSOT artifact in `/ssot/` is listed in `SSOT_INDEX.md` with required metadata.

AC-003 — ADR Compliance
- Create ADR-001 using template; verify CI lints required fields and unique numbering.

AC-004 — Change Control Enforcement
- Create CR-001 for a simulated “public CLI change”; verify PR checklist blocks merge until CR is approved.

AC-005 — Traceability
- For a sample PR, verify:
  - PR references REQ/ADR/CR,
  - SSOT artifact references PR,
  - evidence is stored under `/ssot/evidence/`.

AC-006 — Diagram Validity
- Add a Mermaid diagram to `/ssot/diagrams/` and reference it from an SSOT doc; verify CI validates it is present and parseable.

7) Governance (SSOT)
7.1 SSOT definition + update rules
SSOT Definition
- SSOT is the authoritative set of project artifacts that define intent, constraints, decisions, and verification evidence for Oculus.

Update Rules
- Draft: Anyone may propose changes via PR.
- Review: Designated reviewers must be assigned per artifact owner role.
- Approved: Only achieved after required approvals (Section 7.4) and passing CI checks.
- Any modification to an Approved artifact requires:
  - a CR-### describing the change, rationale, and impact; and
  - reviewer re-approval.

Numbering & IDs
- Documents: DOC-XX
- Decisions: ADR-###
- Change Requests: CR-###
- Context Notes: CTX-###
- Requirements: REQ-F-###, REQ-NFR-###
- Acceptance Criteria: AC-###
- Risks: RISK-###

Versioning
- SSOT documents SHALL include `version` and SHALL increment minor version on substantive changes (v0.1 → v0.2).
- Release tags SHALL snapshot SSOT state; evidence for the release SHALL be linked from the release notes.

7.2 ADR process
Trigger (ADR REQUIRED when)
- Introducing or changing:
  - core architecture boundaries,
  - storage engines (e.g., embedded graph DB),
  - graph schema strategy,
  - verification policy (PBT/formal methods),
  - LLM gateway privacy policy,
  - plugin/extension model.

ADR Template (minimum fields)
- ADR ID, Title, Status (Proposed/Accepted/Deprecated/Superseded)
- Context
- Decision
- Alternatives considered
- Consequences (positive/negative)
- Security/Privacy implications
- Verification/Validation plan
- Links: REQs, CRs, PRs, Evidence

Supersession
- Superseding an ADR SHALL create a new ADR that references the prior ADR and marks it “Superseded”.

7.3 Change control
Change Request (CR) REQUIRED when
- Modifying public CLI commands/flags, output formats, TUI keybindings that are documented as stable.
- Modifying graph schema nodes/edges or evidence retention policy.
- Changing privacy policy for LLM calls or data export behavior.
- Changing gatekeeper behavior (blocking thresholds, required checks).

CR Template (minimum fields)
- CR ID, Title, Owner, Reviewers, Status
- Motivation / problem statement
- Scope (in/out)
- Impact analysis:
  - blast radius summary,
  - backward compatibility,
  - migration steps,
  - risks introduced/mitigations.
- Verification plan and required evidence
- Rollback plan
- Links: ADRs, REQs, PRs, Evidence

Emergency Changes
- Allowed only for security/availability incidents.
- Must be followed by a retroactive CR within 2 business days.

7.4 Roles & responsibilities (RACI if relevant)
RACI (default; may be refined in DOC-02/DOC-11)
- Product Owner (PO)
  - R: PRD intent acceptance
  - A: product scope decisions
- Tech Lead / Architect (ARCH)
  - A: ADR acceptance for architecture
  - R: core technical consistency
- Security Lead (SEC)
  - A: privacy/security posture changes
  - R: threat model alignment
- QA/Verification Lead (QA)
  - A: verification policy changes (gate criteria)
  - R: evidence adequacy
- SRE/Operations Lead (SRE)
  - A: operational impacts, runbook requirements
  - R: observability/operability constraints
- Documentation Owner (DOC)
  - A: SSOT governance enforcement, artifact registry quality
  - R: templates, structure, review workflow
- Contributors (DEV)
  - R: drafting PRs, producing evidence, maintaining links

Approval Matrix (minimum)
- ADR Accepted requires: ARCH (A) + SEC (review if security impact) + QA (review if verification impact).
- CR Approved requires: Owner role (R) + at least one Approver (A) per impact category (Architecture/Security/QA/SRE).

8) Risks & mitigations (RISK-###)
RISK-001 — SSOT Drift (docs diverge from code/tests)
- Mitigation: CI traceability checks; diagram parse checks; require evidence links; release snapshots.

RISK-002 — Over-Friction Reduces Adoption
- Mitigation: define “TRIVIAL” exception policy; timeboxed review SLAs; provide templates and automation.

RISK-003 — Hidden Decisions in Chat/IM Tools
- Mitigation: require ADR for cross-cutting decisions; Context Notes for archaeology outputs; PR checklist enforcement.

RISK-004 — Evidence Loss / Non-Reproducibility
- Mitigation: deterministic evidence storage paths; retention policy; store PBT seeds/countersamples.

RISK-005 — Reviewer Bottleneck
- Mitigation: defined backup approvers; rotate duty; automate linting to reduce manual load.

9) Open questions (OQ-###)
OQ-001 — SSOT Hosting & Access Model
- Will SSOT live only in-repo, or also be mirrored to an internal portal/wiki for read-only browsing?

OQ-002 — Evidence Storage Location for Enterprises
- Should evidence be committed to git, stored as CI artifacts, or both (hybrid) for large binaries?

OQ-003 — Required Tooling for CI SSOT Checks
- What is the minimal CI environment assumed (GitHub Actions, GitLab CI, self-hosted)?

OQ-004 — Compliance Targets
- Are there explicit regulatory frameworks (e.g., SOC2, ISO 27001) that must shape SSOT retention and approvals?

OQ-005 — “Authoritative Diagram” Definition
- Which diagrams are legally/operationally binding, and which are informational?

10) Appendix
A. Proposed `/ssot/` structure
- /ssot/
  - README.md
  - SSOT_INDEX.md
  - templates/
  - adrs/
  - changes/
  - evidence/
  - diagrams/
  - context/

B. Definition of “Productive Friction”
- Mandatory steps that reduce long-term defect cost: explicit invariants, blast radius analysis, property-based testing evidence, and decision provenance.

C. Glossary
- SSOT: Single Source of Truth
- ADR: Architecture Decision Record
- CR: Change Request
- PBT: Property-Based Testing
- Evidence: stored verification outputs supporting correctness claims

