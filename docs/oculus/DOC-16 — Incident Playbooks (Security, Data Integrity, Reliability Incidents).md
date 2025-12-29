DoC++: Incident Playbooks — Oculus (Security, Data Integrity, and Reliability Incidents)

doc_id: DOC-16

version: v0.1

status: Draft

owner: Security Lead (with SRE/Operations co-ownership)

audience: Security, SRE/Operations, Engineering On-Call, QA/Verification, Delivery/Support

last_updated_utc: 2025-12-18T00:00:00Z

1) Purpose
Provide actionable, audit-ready incident playbooks for Oculus covering the highest-impact failure modes:
- privacy incidents (unexpected data egress),
- secret exposure risks,
- KG corruption and incorrect analysis outputs,
- evidence/audit log integrity failures,
- connector regressions,
- release rollback and emergency hotfix handling.

Playbooks prioritize: containment, evidence preservation, deterministic reproduction, and SSOT-compliant change control.

2) Scope
2.1 In-Scope
- Incident classification (types, severities, triggers).
- Step-by-step response playbooks with containment, eradication, recovery, and post-incident actions.
- Required artifacts and evidence capture (logs, configs, versions, commit hashes).
- Communication and escalation rules (internal; external comms templates optional).
- Linkage to CR/ADR/CTX artifacts and release processes.

2.2 Out-of-Scope
- Organization-wide crisis management and legal communications.
- Detailed runbook operations for normal procedures (DOC-15).
- Full compliance/certification claims (DOC-12 governs controls).

3) Context & Background
Oculus is correctness- and privacy-first. Its credibility depends on:
- “no silent egress” being reliably true by default,
- deterministic, reproducible analysis outputs,
- evidence artifacts being trustworthy and traceable.
Incidents are treated as failures against these core principles and must be handled with high rigor.

4) Requirements
4.1 Functional Requirements (REQ-F-###)

REQ-F-001 — Incident Taxonomy & Severity
- The project SHALL maintain an incident taxonomy with severity levels:
  - SEV-1 Critical (data exposure, unbounded egress, widespread corruption)
  - SEV-2 High (policy bypass without confirmed exposure; integrity failures with limited scope)
  - SEV-3 Medium (connector outages, false blocks, localized corruption recoverable)
  - SEV-4 Low (minor regressions, cosmetic issues)

REQ-F-002 — Evidence Preservation First
- Every incident response SHALL begin with preserving:
  - Oculus version,
  - repo_commit context,
  - config (redacted),
  - schema versions (KG/report),
  - relevant audit log slices,
  - evidence manifests/checksums involved.

REQ-F-003 — Containment Actions Must Be Explicit
- Playbooks SHALL specify explicit containment actions (e.g., disable connectors/LLM, freeze upgrades, block network) and verification steps confirming containment.

REQ-F-004 — SSOT Linkage for Remediation
- Any remediation that changes behavior SHALL require:
  - CR-###,
  - and ADR-### if architectural/security semantics change,
  with CTX note summarizing incident learnings.

REQ-F-005 — Reproducibility Requirement
- Incident tickets SHALL include a “repro recipe”:
  - exact commands,
  - inputs,
  - repo revision,
  - config profile,
  enabling engineering to reproduce deterministically.

REQ-F-006 — Post-Incident Review
- Every SEV-1/SEV-2 incident SHALL produce:
  - a post-incident CTX note (CTX-###),
  - action items with owners and due dates,
  - regression tests/fixtures updates (DOC-06).

4.2 Non-Functional Requirements (REQ-NFR-###; measurable)

REQ-NFR-001 — Response Time Targets (Internal)
- SEV-1: initial acknowledgement ≤ 30 minutes; containment started ≤ 60 minutes.
- SEV-2: acknowledgement ≤ 2 hours; containment started ≤ 1 business day.

REQ-NFR-002 — Auditability
- Incident artifacts SHALL be stored in a traceable location and linked to CR/PR/release tags.
- No incident process step may require copying secrets into tickets or logs.

REQ-NFR-003 — Safety-by-Default Restoration
- Recovery SHALL restore safe defaults:
  - connectors/LLM disabled unless explicitly required and approved,
  - allowlists and secret scanning enabled.

5) Deliverables
- Incident taxonomy and severity rubric.
- Playbooks for the incident types listed in Section 10.
- Standard incident artifact checklist and redaction guidance.
- Templates:
  - `/ssot/templates/INCIDENT-REPORT.md`
  - `/ssot/templates/POSTMORTEM-CTX.md` (CTX variant)

6) Acceptance Criteria & Verification (AC-###; testable)
AC-001 — Playbook Completeness
- Each playbook includes:
  - Triggers, Severity Guidance, Immediate Containment, Evidence Capture, Recovery, Verification, Post-Incident Actions.

AC-002 — Tabletop Exercises
- At least one tabletop exercise per quarter (or per release for early stage) demonstrates:
  - unexpected egress containment,
  - KG corruption recovery,
  - evidence integrity failure handling,
  using documented steps only.

AC-003 — Regression Closure
- For any SEV-1/SEV-2, a regression test or fixture update is added and referenced in the CTX postmortem.

7) Governance (SSOT)
7.1 SSOT definition + update rules
- DOC-16 is SSOT for incident response procedures specific to Oculus.
- Changes to containment steps that affect security posture require Security approval.

7.2 ADR process
- ADR REQUIRED if incident learnings require:
  - change to egress policy semantics,
  - change to audit log tamper-evidence approach,
  - change to KG integrity mechanisms.

7.3 Change control
- Remediations require CR-###; emergency changes follow DOC-01 emergency rule and must be backfilled within 2 business days.

7.4 Roles & responsibilities (RACI if relevant)
- Incident Commander (IC): SRE/Operations Lead (A for execution)
- Security Incident Lead: Security Lead (A for privacy/exposure determination)
- Engineering Lead: subsystem owner (R for fix and verification)
- QA/Verification Lead: R for regression tests and fixture updates
- Documentation Owner: R for CTX/SSOT updates
- Delivery Lead: C for stakeholder comms and release coordination

8) Risks & mitigations (RISK-###)
RISK-001 — Overreacting causes unnecessary downtime
- Mitigation: severity rubric; containment verification; staged response.

RISK-002 — Underreacting to privacy signals
- Mitigation: default SEV-1 treatment for confirmed egress of code or secrets; immediate disablement of external calls.

RISK-003 — Evidence contamination (logs altered, missing versions)
- Mitigation: diagnostics bundle; tamper-evident logs where feasible; strict artifact checklist.

RISK-004 — Regressions repeat
- Mitigation: mandatory postmortem CTX + regression tests in fixtures and CI gates.

9) Open questions (OQ-###)
OQ-001 — Centralized incident tracking
- What system is used (Jira, PagerDuty, etc.) and what fields are mandatory?

OQ-002 — SIEM export
- Do audit logs need optional export to a centralized SIEM in enterprise deployments?

OQ-003 — Disclosure policy
- Who approves external disclosures if customer impact occurs?

10) Appendix

A) Incident Artifact Checklist (Attach to every incident)
- Oculus version (`oculus --version`)
- OS/arch, terminal type (for TUI issues)
- Repo identifier + commit hash (`git rev-parse HEAD`)
- Config profile + redacted config (`oculus config export --redacted`)
- KG schema version + report schema versions
- Command(s) executed and exact flags
- Audit log slice (last N entries; redacted)
- Evidence manifest(s) and checksums (if involved)
- Diagnostics bundle (`oculus diag bundle ...`) if safe to share internally

B) Playbooks

PB-001 — Unexpected External Egress (Confirmed or Suspected)
Triggers
- Any outbound request observed in default mode, OR
- Audit log shows ALLOWED egress when policy expected BLOCK, OR
- User reports prompts/connector calls without enablement.

Severity Guidance
- SEV-1 if:
  - code or tickets content may have been sent externally,
  - secrets might be included,
  - repeated/unbounded egress.
- SEV-2 if:
  - egress occurred but payload is proven SUMMARY_ONLY and non-sensitive, and bounded.

Immediate Containment
1) Disable all external interactions:
   - `oculus config set connectors.enabled=false`
   - `oculus config set llm.enabled=false`
2) Verify:
   - `oculus privacy status` shows disabled
   - `oculus audit tail --last 50` shows no new ALLOWED egress events
3) If in enterprise environment, apply OS/network containment:
   - block outbound network for Oculus process/user if policy allows.

Evidence Capture
- Capture audit log entries around the event (redacted).
- Capture policy config and rule IDs permitting egress.
- Capture payload classification mode in the audit record (SUMMARY/SNIPPET/AST).

Recovery
- If bug: ship hotfix with:
  - policy preflight hardening,
  - regression test for “no-egress default”.
- If misconfig: publish configuration remediation and add a guardrail validation.

Verification
- Run DOC-12 AC-001 and AC-002 tests on the fixed version/config.
- Re-run the original reproduction steps under network instrumentation.

Post-Incident
- Create CTX-### postmortem summarizing root cause and new regression tests.
- If policy semantics changed: ADR and CR required.

PB-002 — Secret Exposure Risk (Detected by Scanner or Reported)
Triggers
- Secret scanning blocks attempted egress (EGR-SECRET-DETECTED), OR
- Secret found in cache/evidence artifacts, OR
- User reports leaked credential.

Severity Guidance
- SEV-1 if secret likely exposed outside local machine.
- SEV-2 if secret contained locally but stored improperly (e.g., plaintext config).

Immediate Containment
1) Stop any external calls (PB-001 containment).
2) Identify secret location:
   - config, cache, evidence, logs.
3) Prevent further use:
   - rotate/revoke credentials immediately (outside Oculus; per org process).

Evidence Capture
- Do NOT copy the secret value into tickets/logs.
- Record:
  - file path(s),
  - detection reason code,
  - hashes/fingerprints if applicable (non-reversible).

Recovery
- Purge/secure-delete affected caches/evidence per policy.
- Patch secret scanning rules if false negative caused exposure.

Verification
- Add fixture-based regression test ensuring scanner detects that secret pattern.
- Validate redaction prevents secret storage in logs/audit.

Post-Incident
- CTX postmortem + action items for improving scanner and documentation.

PB-003 — KG Corruption or Integrity Failure
Triggers
- `oculus kg verify` fails, OR
- crash during index leading to inconsistent results, OR
- determinism tests fail unexpectedly for fixtures.

Severity Guidance
- SEV-1 if corrupted KG could lead to unsafe gate PASS or incorrect blast radius in production-like workflows.
- SEV-3 if corruption is localized and safely detected/blocked.

Immediate Containment
1) Prevent unsafe outputs:
   - run Gate in “safe fail” mode (policy: BLOCK on KG verify failure).
2) Quarantine corrupted DB:
   - move `.oculus/graph.db` to `.oculus/graph.db.corrupt.<date>` (do not delete).

Evidence Capture
- Capture KG verify output, schema version, last successful index timestamp.
- Capture crash logs or error summaries.

Recovery
- Restore from backup (DOC-15 RB-007) OR rebuild full index (RB-008).
- If migration-related, rollback to previous version and restore backup.

Verification
- Run KG determinism and query correctness on fixtures.
- Run blast radius reproducibility checks for a known scenario.

Post-Incident
- File CR for remediation; add corruption simulation regression test.

PB-004 — Incorrect Blast Radius (False Negative / False Positive)
Triggers
- User reports missed impacted entity (false negative) OR excessive noise (false positive) beyond policy tolerance.

Severity Guidance
- SEV-1 if false negative could allow unsafe merge under Gate policy.
- SEV-3 for noise-only issues causing workflow friction.

Immediate Containment
- If false negative:
  - enforce stricter policy temporarily (increase depth, include more edge types),
  - treat as BLOCK for critical surfaces until fixed.

Evidence Capture
- Capture:
  - change set definition,
  - KG snapshot commit,
  - blast radius JSON,
  - expected ground truth.

Recovery
- Fix traversal rules, edge generation, or heuristic confidence handling.
- Add fixture case encoding the ground truth scenario.

Verification
- Update snapshot tests and fixture expected outputs.
- Validate determinism remains intact.

PB-005 — Evidence Manifest / Checksum Integrity Failure
Triggers
- `oculus evidence verify` fails, OR
- missing required metadata (repo_commit/tool versions), OR
- checksum mismatch.

Severity Guidance
- SEV-1 if integrity failure impacts auditability or could mask verification failures.
- SEV-2 if confined to non-critical evidence artifacts.

Immediate Containment
- Treat affected verification results as invalid:
  - Gate should BLOCK if required evidence cannot be validated.

Evidence Capture
- Preserve the evidence directory as-is for forensics.
- Capture the manifest, checksum file, and relevant logs.

Recovery
- Re-run verification to regenerate evidence.
- Patch evidence writer and add regression tests.

Verification
- DOC-06 AC-008 and DOC-10 evidence requirements must pass.

PB-006 — Connector Regression (Rate Limits, Auth Failures, Wrong Linking)
Triggers
- Connector calls fail systematically, or link wrong artifacts, or violate policy.

Severity Guidance
- SEV-2 if policy bypass/egress risk involved.
- SEV-3 if functionality degraded but safe (no egress beyond policy).

Immediate Containment
- Disable connectors (config) in affected environments.
- Ensure core offline workflows remain functional.

Evidence Capture
- Connector logs (redacted), audit entries, connector version, endpoint type (cloud/self-hosted).

Recovery
- Fix connector + contract tests; update mock fixtures.
- Ensure policy mediation cannot be bypassed.

Verification
- DOC-11 AC-002/005/006 must pass.

PB-007 — Emergency Hotfix & Rollback
Triggers
- Any SEV-1/SEV-2 requiring immediate remediation.

Immediate Containment
- Roll back to last known good version if safe and available.
- Disable risky features via config toggles (connectors/LLM/gate overrides).

Fix Path
- Implement minimal patch.
- Run targeted gates:
  - no-egress tests,
  - determinism snapshots for affected reports,
  - evidence integrity checks,
  - migration safety if touched.

Post-Incident
- Retroactive CR-### within 2 business days.
- CTX postmortem and regression tests merged.

C) Standard Severity Rubric (Quick Reference)
- SEV-1: confirmed or likely external exposure of code/secrets; unsafe PASS possible; widespread corruption
- SEV-2: policy bypass without confirmed exposure; integrity failures; major regression with safety impact
- SEV-3: degraded connectors; false blocks; localized corruption with safe detection
- SEV-4: minor defects without safety/privacy implications

