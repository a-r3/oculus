DoC++: Runbooks — Oculus (Operational Procedures)

doc_id: DOC-15

version: v0.1

status: Draft

owner: SRE/Operations Lead

audience: SRE/Operations, Engineering (on-call), Security (for privacy runbooks), Support/Delivery

last_updated_utc: 2025-12-18T00:00:00Z

1) Purpose
Provide step-by-step operational runbooks for Oculus, covering installation, indexing lifecycle, KG storage management, evidence/audit handling, connector operations, upgrades/migrations, and common troubleshooting. These runbooks are designed for offline-first and enterprise-restricted environments.

2) Scope
2.1 In-Scope
- Install/upgrade/uninstall procedures.
- First-run initialization and baseline validation.
- Indexing and re-indexing operations (full/incremental).
- KG database backup/restore, corruption detection, and rebuild.
- Evidence store management (location, integrity checks, retention).
- Audit log management (verification and export).
- Connector enablement/disablement and cache management.
- Diagnostics bundle generation for support.
- Recovery from common failures and regression scenarios.

2.2 Out-of-Scope
- Incident coordination and communications (DOC-17).
- Deep security policy definitions (DOC-12 remains SSOT for controls).
- Internal development workflows (DOC-14).

3) Context & Background
Oculus is local-first and safe-by-default:
- default no-egress posture,
- deterministic outputs tied to repo commits,
- evidence and audit logs as first-class artifacts.
Runbooks must emphasize:
- safe operations (no data loss, no unintended egress),
- reproducibility (tie operations to commit hash + config),
- audit-readiness (evidence manifests, log integrity).

4) Requirements
4.1 Functional Requirements (REQ-F-###)

REQ-F-001 — Runbook Format Standard
- Each runbook procedure SHALL include:
  - Preconditions
  - Inputs
  - Commands (exact)
  - Expected outputs
  - Verification steps
  - Rollback steps
  - Escalation criteria

REQ-F-002 — Offline-Safe Procedures
- Every runbook SHALL have an offline-safe path (where applicable) and explicitly state when internet is required.

REQ-F-003 — Safety Callouts
- Each procedure that could risk data leakage, corruption, or irreversible deletion SHALL include a “SAFETY” section.

REQ-F-004 — Deterministic References
- Procedures SHALL reference:
  - Oculus version,
  - repo commit hash (where relevant),
  - config profile,
  - KG schema version,
  to ensure reproducibility.

4.2 Non-Functional Requirements (REQ-NFR-###; measurable)

REQ-NFR-001 — Operator Clarity
- A trained operator SHALL be able to execute each runbook without needing additional undocumented knowledge.

REQ-NFR-002 — Auditability
- Procedures that modify evidence/audit artifacts SHALL preserve integrity markers and produce verifiable logs.

5) Deliverables
- A set of runbooks (sections below) stored as:
  - `/ssot/runbooks/RUNBOOKS.md` (single consolidated file) OR
  - `/ssot/runbooks/RB-###-<slug>.md` (split files; preferred for growth).
This document defines the minimum required runbooks for MVP and v1.

6) Acceptance Criteria & Verification (AC-###; testable)
AC-001 — Runbook Completeness
- All runbooks listed in Section 10 exist and include required subsections per REQ-F-001.

AC-002 — Runbook Drill
- A tabletop drill using fixture repos demonstrates:
  - successful index,
  - blast radius report generation,
  - gate decision and evidence production,
  - KG backup/restore,
  - corruption rebuild,
  - no-egress validation,
  using only documented steps.

7) Governance (SSOT)
7.1 SSOT definition + update rules
- DOC-15 is SSOT for operational procedures.
- Changes to runbooks require review by SRE/Operations and, where security-related, Security approval.

7.2 ADR process
- ADR REQUIRED if a runbook reveals a systemic architectural change need (e.g., missing migration tooling).

7.3 Change control
- Runbooks affecting security posture, evidence handling, or audit logs require CR-###.

7.4 Roles & responsibilities (RACI if relevant)
- Accountable: SRE/Operations Lead
- Responsible: SRE/Operations authors; Engineering owners for subsystem-specific steps
- Consulted: Security Lead (privacy/egress runbooks), QA Lead (drill validation)
- Informed: Delivery Lead, Support stakeholders

8) Risks & mitigations (RISK-###)
RISK-001 — Operators unknowingly trigger egress
- Mitigation: explicit no-egress verification steps; default-off connectors; SAFETY callouts.

RISK-002 — KG corruption leads to incorrect analysis
- Mitigation: integrity checks; safe failure modes; rebuild procedures; backups.

RISK-003 — Evidence tampering or loss
- Mitigation: manifest checksums; retention policies; controlled deletion procedures.

RISK-004 — Runbooks drift from reality
- Mitigation: runbook drills as release gate; update runbooks in same PR as behavior changes.

9) Open questions (OQ-###)
OQ-001 — Runbook packaging
- Single RUNBOOKS.md vs split RB-### files; preference impacts discoverability and maintenance.

OQ-002 — Enterprise support model
- Whether diagnostics bundles can be uploaded to a secure endpoint or must remain local-only.

10) Appendix

A) Runbook Index (Minimum Set)

RB-001 — Install (Online)
1) Preconditions
- OS supported for this release.
- Operator has permissions to install binaries/packages.

2) Inputs
- Oculus version: `<x.y.z>`
- Distribution: `<binary|package>`
- Install location: `<path>`

3) Commands
- Verify checksum:
  - `sha256sum oculus-<x.y.z>-<os>-<arch> | grep <expected>`
- Install:
  - Linux: `install -m 0755 oculus /usr/local/bin/oculus`
  - macOS: `sudo mv oculus /usr/local/bin/oculus && sudo chmod 0755 /usr/local/bin/oculus`

4) Expected outputs
- `oculus --version` prints `<x.y.z>`.

5) Verification
- `oculus --version`
- `oculus help`

6) Rollback
- Remove binary:
  - `sudo rm /usr/local/bin/oculus`

7) Escalation
- Install fails due to permissions or quarantine policies.

RB-002 — Install (Offline / Air-Gapped)
- SAFETY: confirm artifact provenance and checksums from trusted channel.
- Steps mirror RB-001, with artifact transfer via approved media and offline checksum verification.

RB-003 — First Run: Initialize a Repo
Preconditions
- Repo exists locally with Git history.
Inputs
- Repo path: `<repo>`
Commands
- `cd <repo>`
- `oculus init`
Expected
- `.oculus/` created, `oculus.yml` created.
Verification
- `oculus config validate`
Rollback
- `rm -rf .oculus/ oculus.yml` (ONLY if safe; confirm no evidence stored there)

RB-004 — Full Index Build
Inputs
- Target repo commit: `<hash>` (or HEAD)
Commands
- `oculus index --full --at <hash>`
Expected
- KG snapshot created for `<hash>`
Verification
- `oculus query deps --symbol <symbol_id> --json > /tmp/deps.json`
Rollback
- None (read-only), unless storage exhausted (see RB-007)

RB-005 — Incremental Re-Index After Changes
Commands
- `oculus index --incremental`
Verification
- KG snapshot updated; query results reflect recent change.
Notes
- If index drift suspected, run RB-004.

RB-006 — Blast Radius Report (Pre-Change)
Inputs
- Changed symbols/files/diff
Commands
- `oculus blast-radius --diff <range> --json > /tmp/blast.json`
Expected
- Findings list includes transitive dependents and rationale paths.
Verification
- Confirm `repo_commit` in report matches current HEAD or specified commit.

RB-007 — KG Storage: Backup & Restore
Backup
- `oculus kg backup --out /secure/backups/graph-<date>.tgz`
Verify
- checksum file exists; archive can be listed.
Restore
- `oculus kg restore --from /secure/backups/graph-<date>.tgz`
Rollback
- Restore previous backup.

RB-008 — KG Corruption Suspected: Detect & Rebuild
Detect
- `oculus kg verify`
If failed:
- SAFETY: preserve corrupted DB for forensics; do not delete immediately.
Rebuild
- `mv .oculus/graph.db .oculus/graph.db.corrupt.<date>`
- `oculus index --full --at <hash>`
Verify
- `oculus kg verify` passes; determinism checks on fixtures (if available).

RB-009 — Evidence Bundle: Validate Integrity
Inputs
- Evidence path: `/ssot/evidence/<date>/<artifact_id>/`
Commands
- `oculus evidence verify --path <evidence_dir>`
Expected
- checksums/manifest validate.
Escalation
- Any mismatch is treated as integrity incident (see DOC-17).

RB-010 — Gatekeeper Run (Local)
Commands
- `oculus gate --change <diff|files|symbols> --profile <profile>`
Expected
- PASS/WARN/BLOCK with reason codes and evidence links.
Verification
- Evidence manifest created/updated under SSOT rules.

RB-011 — No-Egress Validation (Operator Check)
Commands
- `oculus privacy status`
- `oculus audit tail --last 50`
Expected
- External calls disabled unless explicitly enabled; no ALLOWED egress entries.
Escalation
- Unexpected egress indicates policy misconfig or bug.

RB-012 — Enable Connectors (Opt-In) Safely
Preconditions
- Security-approved config, allowlists defined.
Commands
- `oculus config set connectors.enabled=true`
- `oculus config set egress.mode=SUMMARY_ONLY`
- `oculus connectors test --all`
Verification
- Audit log shows connector test calls with ALLOWED outcomes and rule IDs.
Rollback
- `oculus config set connectors.enabled=false`

RB-013 — Clear Connector Cache (Privacy/Debug)
SAFETY: cache may contain sensitive metadata; ensure secure deletion policy.
Commands
- `oculus cache purge --connector <name>`
Verification
- Cache directory reduced/removed; audit log records purge event.

RB-014 — Upgrade Oculus (Including Schema Migrations)
Preconditions
- Backup KG (RB-007)
- Backup config and evidence pointers (read-only)
Commands
- install new version (RB-001/002)
- `oculus migrate --dry-run`
- `oculus migrate --apply`
Verification
- `oculus kg verify`
- run a blast radius snapshot check on fixture repo (if available)
Rollback
- restore prior binary and KG backup; document rollback in CR if production-like usage.

RB-015 — Generate Diagnostics Bundle (For Support)
SAFETY: ensure no raw source code included by default.
Commands
- `oculus diag bundle --out /tmp/oculus-diag-<date>.zip`
Verification
- bundle includes version/config-redacted/schema versions/audit summaries.
Escalation
- If bundle includes sensitive data, treat as security incident (DOC-17).

B) Standard Output & Exit Codes (Runbook Expectations)
- Exit code 0: success
- Exit code 2: config validation error
- Exit code 3: policy block (gate/egress)
- Exit code 4: KG storage error/corruption detected
- Exit code 5: connector error (when enabled)
- Exit code 6: verification failure (tests/spec checks failed)
(NOTE: exact codes must match DOC-06/DOC-10/DOC-06; update if the canonical list differs.)

C) Operator “SAFETY” Checklist (Before Sensitive Ops)
- Confirm profile and egress mode
- Confirm allowlists
- Confirm secret scanning enabled
- Confirm evidence path and permissions
- Confirm backups exist before migrations or destructive actions

