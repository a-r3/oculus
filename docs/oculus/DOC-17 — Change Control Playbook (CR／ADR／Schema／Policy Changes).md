DoC++: Change Control Playbook — Oculus (CR/ADR/Schema/Policy Changes)

doc_id: DOC-17

version: v0.1

status: Draft

owner: Documentation Owner / Configuration Manager

audience: Engineering, Product, Security, QA/Verification, SRE/Operations, Delivery, Audit/Compliance

last_updated_utc: 2025-12-18T00:00:00Z

1) Purpose
Define a strict, audit-ready change control system for Oculus that ensures:
- SSOT integrity (DOC-01),
- deterministic and explainable behavior changes,
- safe evolution of public interfaces (CLI/report schemas/KG schema),
- controlled security posture changes (egress, secret scanning, connectors, plugin trust).

2) Scope
2.1 In-Scope
- Change request (CR-###) lifecycle, templates, and required fields.
- Approval matrix for different change categories (Product/Architecture/Security/QA/SRE).
- ADR-### creation rules and linkage to CRs.
- Versioning rules for:
  - CLI surface,
  - JSON report schemas,
  - KG schema and migrations,
  - config schema,
  - policy profiles (gate/egress).
- Emergency change process (hotfix) with retroactive governance.
- Evidence requirements for changes that affect gate decisions or privacy/egress.

2.2 Out-of-Scope
- Incident response procedures (DOC-16).
- Day-to-day PR workflow details (DOC-14).
- Deep security control definitions (DOC-12).

3) Context & Background
Oculus’s value depends on trust:
- “no silent egress” must remain true by default,
- gatekeeper outcomes must be reproducible and explainable,
- evidence and audit logs must be integrity-preserving,
- changes must be traceable from decision → implementation → verification → release.

Therefore, change control is not optional documentation; it is an engineering control.

4) Requirements
4.1 Functional Requirements (REQ-F-###)

REQ-F-001 — CR Required for Controlled Change Classes
- A Change Request (CR-###) SHALL be mandatory before merge for changes in any of these classes:
  - CC-1 Public Interface (CLI flags/commands, report JSON schemas)
  - CC-2 KG Schema / Canonicalization (node/edge types, IDs, migrations)
  - CC-3 Gatekeeper Semantics (PASS/WARN/BLOCK rules, required checks resolution)
  - CC-4 Evidence Formats (manifest fields, checksums, storage paths)
  - CC-5 Security/Egress/Secret Scanning (defaults, allowlist semantics, redaction modes)
  - CC-6 Connector Behavior (policy mediation, caching rules, auth scopes)
  - CC-7 Plugin Security Model (capabilities, isolation, signing requirements)
  - CC-8 Diagram Authority Semantics (enforcement rules and mapping behavior)

REQ-F-002 — ADR Required for Architectural Decisions
- An ADR-### SHALL be mandatory when a change:
  - introduces a new foundational dependency or engine (KG storage, verification backend),
  - changes trust boundaries or data flows,
  - changes plugin isolation approach,
  - changes determinism assumptions or canonicalization rules,
  - changes diagram authority enforcement model.

REQ-F-003 — Determinism & Evidence Gate for Controlled Changes
- Any CC-1..CC-8 change SHALL include:
  - updated or new deterministic fixture tests (DOC-06),
  - updated snapshots (where report formats change),
  - evidence artifacts demonstrating correctness (where verification/gate is impacted),
  - migration tests if any schema changes occur.

REQ-F-004 — Policy Changes Require Security Approval
- Any change affecting:
  - default egress posture,
  - redaction modes,
  - secret scanning logic,
  - connector enablement defaults,
  SHALL require Security Lead approval and a CR-###.

REQ-F-005 — Versioning Discipline
- Controlled changes SHALL follow strict version bump rules:
  - CLI breaking changes → MAJOR (binary version)
  - Report schema breaking changes → schema major bump + MAJOR or MINOR (per compatibility policy)
  - KG schema breaking changes → KG schema major bump + migration tooling
  - Config schema changes → schema bump; breaking config changes require migration guidance.

REQ-F-006 — Emergency Change Path
- Emergency fixes (hotfix) SHALL be permitted without pre-approved CR only when:
  - SEV-1/SEV-2 incident (DOC-16),
  - confirmed privacy, integrity, or safety risk.
- Emergency changes SHALL be backfilled with:
  - CR-### within 2 business days,
  - CTX postmortem within 5 business days,
  - regression test/fixture updates in the same or follow-up PR.

4.2 Non-Functional Requirements (REQ-NFR-###; measurable)

REQ-NFR-001 — Traceability Completeness
- ≥ 95% of merged PRs SHALL link a SSOT artifact (REQ/ADR/CR/CTX) excluding TRIVIAL changes.

REQ-NFR-002 — Auditability
- For any released change affecting CC-1..CC-8, an auditor SHALL be able to trace:
  - release tag → PR → CR/ADR → test evidence → schema versions.

REQ-NFR-003 — Safety-by-Default Preservation
- Any change that weakens default safety posture (e.g., enabling external calls by default) SHALL be prohibited unless:
  - explicit sponsor + Security + QA approval,
  - and documented risk acceptance in CR-###.

5) Deliverables
- CR template:
  - `/ssot/templates/CR-template.md`
- CR index:
  - `/ssot/change_control/CR_INDEX.md`
- ADR linkage rule enforcement:
  - CI check ensuring CR/ADR references exist when touching controlled areas.
- Schema version registers:
  - `/ssot/schemas/SCHEMA_REGISTRY.md` (CLI, report JSON, KG, config, audit log)
- Change classification rules file:
  - `/ssot/change_control/CHANGE-CLASSIFICATION.md`

6) Acceptance Criteria & Verification (AC-###; testable)
AC-001 — CI Enforces CR for Controlled Changes
- A PR modifying any file under these paths fails CI unless it references an approved CR-###:
  - `/ssot/security/**`
  - `/ssot/schemas/**`
  - `/ssot/invariants/**`
  - code paths tagged as: policy engine, gatekeeper, evidence manager, KG schema/migrations, connector gateway, plugin host.
(Exact path list is maintained in `/ssot/change_control/CHANGE-CLASSIFICATION.md`.)

AC-002 — Schema Registry Updated on Schema Changes
- Any PR changing a schema file updates `SCHEMA_REGISTRY.md` with:
  - version bump,
  - breaking/non-breaking indicator,
  - migration notes link.

AC-003 — Emergency Change Backfill Verified
- A hotfix PR without pre-approved CR is only allowed with:
  - incident reference,
  - and CI requires a follow-up CR-### within 2 business days (enforced via tracking label and scheduled check).

7) Governance (SSOT)
7.1 SSOT definition + update rules
- DOC-17 is SSOT for change control rules.
- CR/ADR templates and classification rules are SSOT; changes require Security + QA review.

7.2 ADR process
- ADRs must link to:
  - the initiating CR-###,
  - impacted requirements (REQ-F/REQ-NFR),
  - affected schemas (if any),
  - and test plan updates (DOC-06 references).

7.3 Change control
- No controlled change is “implicit”.
- If a PR touches a controlled area, it MUST include:
  - CR-### reference (or incident reference for emergency),
  - updated tests/snapshots,
  - and reviewer approvals per Section 10.

7.4 Roles & responsibilities (RACI if relevant)
- Accountable:
  - Product Owner for product scope changes,
  - Architect for architectural correctness,
  - Security Lead for safety/privacy posture,
  - QA/Verification Lead for gate/evidence integrity,
  - SRE/Operations Lead for release and operability.
- Responsible:
  - Change Owner (author of CR) for completing fields and driving approvals.
- Consulted:
  - Documentation Owner for SSOT consistency.
- Informed:
  - Delivery Lead and stakeholders.

8) Risks & mitigations (RISK-###)
RISK-001 — Process overhead slows delivery
- Mitigation: TRIVIAL carve-out; clear classification rules; lightweight CR format; automation in CI.

RISK-002 — Changes slip through without correct classification
- Mitigation: path-based + tag-based classification; codeowners; CI enforcement; periodic audits.

RISK-003 — Emergency path abused
- Mitigation: only SEV-1/SEV-2 allowed; mandatory backfill CR/CTX; sponsor visibility; quarterly review of emergency usage.

RISK-004 — Schema/version drift causes ecosystem breakage
- Mitigation: schema registry; strict SemVer; migration tests; deprecation policy with timelines.

9) Open questions (OQ-###)
OQ-001 — Controlled path list finalization
- Exact code directories to treat as controlled areas for CI enforcement.

OQ-002 — Deprecation window policy
- How long older report schema versions remain supported.

OQ-003 — Override policy
- Who can approve overrides to gate blocks (and when), and how overrides are audited.

10) Appendix

A) Change Classification Matrix (Approval Requirements)

CC-0 TRIVIAL (typos, comments, non-functional refactors outside controlled areas)
- Required: 1 Eng review
- CR: Not required
- ADR: Not required

CC-1 Public Interface (CLI/flags/commands; report JSON schema)
- Required: Product + Eng + QA
- CR: Required
- ADR: If behavioral semantics change materially or compatibility strategy changes

CC-2 KG Schema / Canonicalization / Migrations
- Required: Architect + Eng + QA + SRE
- CR: Required
- ADR: Required (canonicalization/storage/migration strategy)

CC-3 Gatekeeper Semantics / Required Checks Resolution
- Required: QA + Architect + Security (if affects egress decisions) + Eng
- CR: Required
- ADR: Required if rules engine semantics change

CC-4 Evidence Formats / Integrity Mechanisms
- Required: QA + Security + SRE + Eng
- CR: Required
- ADR: Required if integrity mechanism changes (hash chaining/signing)

CC-5 Security/Egress/Secret Scanning Defaults
- Required: Security + QA + Architect + Eng
- CR: Required
- ADR: Required if trust boundaries or policy semantics change

CC-6 Connectors (Policy Mediation, Caching, Auth)
- Required: Security + Integrations Lead + QA
- CR: Required
- ADR: Required if caching model or data flow changes

CC-7 Plugin Security Model (Capabilities/Isolation/Signing)
- Required: Security + Architect + Eng + QA
- CR: Required
- ADR: Required

CC-8 Diagram Authority Semantics
- Required: Architect + QA + Eng (+ Product if UX impact)
- CR: Required
- ADR: Required if enforcement semantics change

B) CR Template (Minimum Required Fields)

DoC++: Change Request — <Title>
cr_id: CR-###
version: v0.1
status: Draft | Review | Approved | Implemented | Closed
owner: <name/role>
last_updated_utc: <ISO-8601>

1) Purpose
- Why this change is needed.

2) Change Classification
- CC-#: <one of CC-0..CC-8>
- Impacted SSOT docs: <DOC-## list>
- Impacted requirements: <REQ-F/REQ-NFR list>

3) Scope
- In-scope / out-of-scope.

4) Proposed Change
- What will change (explicit), including:
  - CLI changes (if any),
  - schema changes (if any),
  - policy changes (if any).

5) Compatibility & Migration
- Breaking? yes/no
- Migration plan:
  - KG schema migration steps
  - config migration steps
  - report schema migration steps
- Rollback plan.

6) Security & Privacy Impact
- Egress posture change? yes/no
- Data classes affected (DC-0..DC-3)
- Secret scanning impact.

7) Verification Plan (Required)
- Tests to add/update (fixtures, snapshots)
- Evidence artifacts expected
- Determinism checks.

8) Approvals
- Required approvers per classification
- Approval signatures/dates.

C) Schema Registry Entry (Example Fields)
- Artifact: blast_radius_report.schema.json
- Current schema_version: 2.0.0
- Compatibility: Breaking from 1.x due to field rename
- Migration notes: CR-042
- Deprecation window: 2 releases for v1.x

D) Emergency Change Backfill Checklist
- Incident reference (INC-### or equivalent)
- Hotfix PR merged
- CR-### created within 2 business days
- CTX postmortem created within 5 business days
- Regression test/fixture added
- Release notes updated with hotfix rationale

