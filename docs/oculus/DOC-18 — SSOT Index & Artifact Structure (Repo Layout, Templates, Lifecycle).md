DoC++: SSOT Index & Artifact Structure — Oculus (Repo Layout, Templates, Lifecycle)

doc_id: DOC-18

version: v0.1

status: Draft

owner: Documentation Owner

audience: Engineering, Product, Security, QA/Verification, SRE/Operations, Delivery, Audit

last_updated_utc: 2025-12-18T00:00:00Z

1) Purpose
Define the Single Source of Truth (SSOT) structure for Oculus:
- canonical repository layout for SSOT artifacts,
- artifact naming and ID conventions (DOC/REQ/ADR/CR/CTX/INV/SPEC/RISK/OQ),
- lifecycle rules (Draft/Review/Approved),
- update rules, traceability rules, and CI enforcement hooks.

2) Scope
2.1 In-Scope
- SSOT directory layout and required files.
- Template set for key artifacts (CR, ADR, CTX, INV, SPEC, RELEASE).
- Index files (SSOT_INDEX, CR_INDEX, ADR_INDEX, SCHEMA_REGISTRY).
- Evidence storage structure and integrity rules.
- Linkage rules between code changes and SSOT artifacts.
- CI checks required to keep SSOT consistent.

2.2 Out-of-Scope
- Detailed feature requirements (DOC-04/05).
- Security control mapping content (DOC-12).
- Runbooks and incident playbooks beyond structural placement (DOC-15/16).

3) Context & Background
Oculus is “audit-ready by design.” That requires that decisions, requirements, and evidence are not scattered across tools but can be traced and reviewed deterministically. SSOT must:
- be simple and stable,
- support incremental growth,
- minimize ambiguity in ownership and lifecycle status,
- be enforceable by CI checks.

4) Requirements
4.1 Functional Requirements (REQ-F-###)

A. SSOT Root and Required Indexes
REQ-F-001 — SSOT Root Directory
- The repository SHALL contain a `/ssot/` directory at repo root (or configured root) that holds all governance artifacts.

REQ-F-002 — SSOT Index File
- The repository SHALL contain:
  - `/ssot/SSOT_INDEX.md`
  listing all SSOT artifacts with:
  - ID, title, status, owner, last_updated_utc, and path.

REQ-F-003 — Sub-Indexes
- The repository SHALL contain:
  - `/ssot/change_control/CR_INDEX.md`
  - `/ssot/architecture/ADR_INDEX.md`
  - `/ssot/schemas/SCHEMA_REGISTRY.md`
  - `/ssot/tests/TEST_INDEX.md`
  each maintained as authoritative indexes for their category.

B. Canonical SSOT Directory Layout
REQ-F-010 — Standard Layout
- SSOT SHALL use the following directory structure (minimum):
  - `/ssot/docs/` (DoC++ DOC-XX)
  - `/ssot/requirements/` (requirements catalogs if split; optional)
  - `/ssot/architecture/` (ADRs, architecture notes)
  - `/ssot/change_control/` (CRs and change control rules)
  - `/ssot/security/` (threat model, egress policy, secret scanning)
  - `/ssot/compliance/` (control map)
  - `/ssot/invariants/` (INV-###)
  - `/ssot/specs/` (SPEC-###)
  - `/ssot/context/` (CTX-###)
  - `/ssot/diagrams/` (authoritative diagrams, Mermaid)
  - `/ssot/evidence/` (generated evidence bundles)
  - `/ssot/schemas/` (JSON schemas for reports/audit logs/config)
  - `/ssot/templates/` (artifact templates)
  - `/ssot/ops/` (operating model, triage SOP, diagnostics spec)
  - `/ssot/runbooks/` (RB-###)
  - `/ssot/risks/` (RISK register if split; optional)
  - `/ssot/open_questions/` (OQ register if split; optional)

REQ-F-011 — File Naming Convention
- Filenames SHALL follow:
  - `DOC-XX-<slug>.md`
  - `ADR-###-<slug>.md`
  - `CR-###-<slug>.md`
  - `CTX-###-<slug>.md`
  - `INV-###-<slug>.md`
  - `SPEC-###-<slug>.<ext>`
  - `RB-###-<slug>.md`

C. Artifact Header Fields (Minimum)
REQ-F-020 — Standard Header
- Every SSOT artifact SHALL include:
  - ID (doc_id/adr_id/cr_id/etc.)
  - version (vX.Y)
  - status (Draft/Review/Approved/Deprecated/Closed as applicable)
  - owner (role or name)
  - audience
  - last_updated_utc (ISO-8601)
- CI SHALL validate presence and ISO formatting.

D. Lifecycle & Update Rules
REQ-F-030 — Status Semantics
- Draft: working copy; not enforceable for gates.
- Review: awaiting approval; not enforceable unless policy explicitly allows.
- Approved: enforceable (e.g., INV ACTIVE/BLOCK; policies).
- Deprecated: retained for traceability; not enforced.
- Closed: (CR) implemented or rejected; retained.

REQ-F-031 — Update Rules for Approved Artifacts
- Updating Approved artifacts requires:
  - a CR-### (unless TRIVIAL metadata correction),
  - version bump,
  - changelog section noting what changed and why.

REQ-F-032 — ID Allocation
- IDs SHALL be unique and monotonically increasing per category:
  - ADR-001, ADR-002, …
  - CR-001, CR-002, …
- ID allocation SHALL be recorded in the relevant index file to prevent collisions.

E. Evidence Structure and Integrity
REQ-F-040 — Evidence Bundle Layout
- Evidence SHALL be stored under:
  - `/ssot/evidence/<YYYY-MM-DD>/<artifact_id>/<run_id>/`
  containing:
  - `MANIFEST.json`
  - `CHECKSUMS.txt` (or checksums.json)
  - tool outputs/logs
  - report summaries (verify/gate/blast)
- `artifact_id` MUST reference:
  - CR-###, INV-###, or release tag, depending on workflow.

REQ-F-041 — Evidence Immutability
- Evidence bundles SHALL be treated as immutable once written.
- If evidence must be superseded, a new `run_id` SHALL be created; old bundles retained per retention policy.

F. Traceability Rules
REQ-F-050 — PR Traceability Minimum
- Each PR SHALL link to at least one SSOT artifact:
  - REQ, ADR, CR, CTX, or INV,
  unless labeled TRIVIAL per DOC-01.

REQ-F-051 — Gate-Impacting Changes
- Changes affecting:
  - policy engine, gatekeeper, evidence manager, KG schema/canonicalization, report schemas, or egress rules
  SHALL require a CR-### and (where architectural) an ADR.

REQ-F-052 — Schema Ownership
- Schemas are public contracts; changes require:
  - schema version bump,
  - SCHEMA_REGISTRY update,
  - snapshots/fixtures updates,
  - CR-###.

G. CI Enforcement Hooks (Minimum)
REQ-F-060 — SSOT Lint
- CI SHALL run an SSOT linter that checks:
  - required header fields,
  - ID format and uniqueness,
  - index completeness (SSOT_INDEX includes all artifacts),
  - ISO timestamp formatting.

REQ-F-061 — Traceability Gate
- CI SHALL fail if a PR touches controlled areas without CR-### reference per DOC-17.

REQ-F-062 — Evidence Validation Gate
- When evidence is produced in CI, CI SHALL validate:
  - manifest presence,
  - checksums correctness,
  - required metadata fields.

4.2 Non-Functional Requirements (REQ-NFR-###; measurable)

REQ-NFR-001 — Discoverability
- An engineer SHALL be able to locate:
  - current requirements,
  - current architecture decisions,
  - current policies,
  within ≤ 2 minutes using SSOT_INDEX and sub-indexes.

REQ-NFR-002 — Audit Traceability
- For a released version, an auditor SHALL be able to trace:
  - policy and gate behavior to Approved SSOT artifacts and evidence bundles.

REQ-NFR-003 — Low Maintenance Overhead
- SSOT structure SHALL remain stable; additions extend by new files, not restructuring existing roots.

5) Deliverables
- `/ssot/SSOT_INDEX.md` initial population.
- Directory structure created per REQ-F-010.
- Templates created under `/ssot/templates/`.
- CI SSOT linter + traceability check scripts.
- Initial SCHEMA_REGISTRY entries for report schemas and config schema.

6) Acceptance Criteria & Verification (AC-###; testable)
AC-001 — SSOT Structure Exists
- All required directories exist and are referenced from SSOT_INDEX.

AC-002 — SSOT Linter Passes
- SSOT linter passes on main and fails on:
  - missing headers,
  - invalid timestamps,
  - duplicate IDs,
  - missing index entries.

AC-003 — Controlled Change Enforcement
- A PR touching controlled areas without CR-### fails CI.

AC-004 — Evidence Bundle Validation
- A sample evidence bundle from fixtures passes evidence validation checks.

7) Governance (SSOT)
7.1 SSOT definition + update rules
- DOC-18 is SSOT for SSOT structure and index rules.
- Any structural changes to `/ssot/` require CR-###.

7.2 ADR process
- ADR required only if SSOT structure change implies architectural tooling impacts (e.g., new evidence store backend).

7.3 Change control
- Changes to templates or index semantics require Documentation Owner approval; security-related template changes require Security review.

7.4 Roles & responsibilities (RACI if relevant)
- Accountable: Documentation Owner.
- Responsible: Documentation Owner + CI/DevEx engineer implementing lint gates.
- Consulted: Security Lead (policy docs), QA Lead (evidence validation), Architect (schema registries), SRE (ops docs).
- Informed: Delivery Lead and stakeholders.

8) Risks & mitigations (RISK-###)
RISK-001 — SSOT becomes stale
- Mitigation: CI enforcement; release checklist requires SSOT_INDEX update; CODEOWNERS for /ssot/.

RISK-002 — Too much bureaucracy
- Mitigation: TRIVIAL carve-out; templates reduce effort; automation for index updates.

RISK-003 — Evidence bloat
- Mitigation: retention policies; compression; pointers for large artifacts; immutable runs.

RISK-004 — Conflicting sources of truth
- Mitigation: SSOT-only enforcement for policy/schema; docs outside /ssot/ are non-authoritative.

9) Open questions (OQ-###)
OQ-001 — Single-repo vs multi-repo SSOT
- Do we keep SSOT within product repo only, or separate governance repo?

OQ-002 — Evidence retention default
- How long evidence bundles are retained locally vs CI artifacts.

OQ-003 — CODEOWNERS policy
- Which teams must approve changes to each SSOT subtree.

10) Appendix

A) Minimal `/ssot/SSOT_INDEX.md` Row Format (Recommended)
- ID | Title | Status | Owner | Last Updated (UTC) | Path

B) Template List (Minimum)
- CR-template.md
- ADR-template.md
- CTX-template.md
- INV-template.md
- SPEC-template.md
- RELEASE-CHECKLIST.md
- INCIDENT-REPORT.md

C) Example Directory Tree
/ssot
  /docs
    DOC-01-ssot-charter.md
    DOC-02-sow.md
    ...
  /architecture
    ADR_INDEX.md
    ADR-001-kg-storage-engine.md
  /change_control
    CHANGE-CLASSIFICATION.md
    CR_INDEX.md
    CR-001-initial-mvp-scope.md
  /schemas
    SCHEMA_REGISTRY.md
    blast_radius_report.schema.json
    gate_report.schema.json
  /evidence
    2025-12-18/
      CR-001/
        run-0001/
          MANIFEST.json
          CHECKSUMS.txt
  /security
    THREAT-MODEL.md
    EGRESS-POLICY.md
    SECRET-SCANNING.md

