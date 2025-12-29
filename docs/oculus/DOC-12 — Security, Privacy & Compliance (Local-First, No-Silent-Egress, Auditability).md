DoC++: Security, Privacy & Compliance — Oculus (Local-First, No-Silent-Egress, Auditability)

doc_id: DOC-12

version: v0.1

status: Draft

owner: Security Lead

audience: Security, Engineering, QA/Verification, SRE/Operations, Product, Compliance/Audit

last_updated_utc: 2025-12-18T00:00:00Z

1) Purpose
Define security, privacy, and compliance requirements and controls for Oculus, ensuring:
- local-first operation by default,
- zero silent data egress,
- policy-governed external integrations (connectors/LLM),
- auditable evidence and decision trails suitable for enterprise environments.

2) Scope
2.1 In-Scope
- Threat model and trust boundaries for local repo, local stores, connectors, and LLM egress.
- Data classification and handling rules (including secrets and sensitive code).
- Egress policy, allowlisting, redaction/minimization, and secret scanning preflight.
- Encryption-at-rest requirements for local caches/KG/evidence (where applicable).
- Audit logging requirements (egress + gate decisions + overrides).
- Compliance posture and control mapping approach (framework-agnostic; adaptable to SOC2/ISO/etc.).
- Secure development lifecycle requirements relevant to Oculus (supply chain, signing, vulnerabilities).
- Incident categories and security operational hooks (hand-off to DOC-17).

2.2 Out-of-Scope
- Full incident runbooks (DOC-17).
- Detailed connector vendor auth setups (DOC-11).
- Full operational runbooks (DOC-16).
- Legal advice; compliance mapping is control-oriented and requires organization-specific validation.

3) Context & Background
Oculus targets environments where code and context are sensitive (banks, government, regulated industries). Many competing tools rely on cloud indexing and uncontrolled context sharing. Oculus must be safe-by-default:
- Offline-first,
- Explicit opt-in for connectors and LLM usage,
- Strict policy enforcement and auditing,
- Evidence-driven gating that is reproducible and reviewable.

4) Requirements
4.1 Functional Requirements (REQ-F-###)

A. Threat Model & Trust Boundaries
REQ-F-001 — Trust Zones Definition
- Oculus SHALL define and enforce distinct trust zones:
  - Local Repo Zone (working tree + .git)
  - Local Stores Zone (.oculus KG DB + cache + config + logs)
  - SSOT Zone (/ssot artifacts + evidence)
  - External Connectors Zone (issue/PR/chat APIs)
  - External LLM Zone (if enabled)

REQ-F-002 — Data Flow Mediation
- Any data flow from Local/SSOT zones to external zones SHALL be mediated by:
  - Policy Engine decision,
  - Redaction/minimization pipeline,
  - Secret scanning preflight,
  - Audit log entry.

B. Data Classification & Handling
REQ-F-010 — Data Classes
- Oculus SHALL classify data it handles into at minimum:
  - DC-0 Public (non-sensitive)
  - DC-1 Internal (general repo metadata)
  - DC-2 Confidential (source code, internal tickets, architecture)
  - DC-3 Restricted (secrets, credentials, regulated data, customer identifiers)
- Classification SHALL drive default handling and egress decisions.

REQ-F-011 — Default Handling Rules
- Default profile SHALL treat all code and ticket content as DC-2 unless explicitly overridden.
- DC-3 content SHALL be blocked from egress unconditionally unless an explicit “Restricted Override” policy is enabled (enterprise-only; requires additional approvals and logging).

REQ-F-012 — Secret Detection Coverage
- Oculus SHALL implement secret scanning preflight on any outbound payload using:
  - pattern-based detectors (tokens/keys),
  - high-entropy heuristics,
  - configurable allow/deny patterns.
- Detected secrets SHALL cause:
  - egress BLOCK,
  - secure log entry without leaking the secret value.

C. Egress Policy (Connectors + LLM)
REQ-F-020 — Default-Off External Calls
- Connectors and LLM egress SHALL be disabled by default.

REQ-F-021 — Allowlisting
- When external calls are enabled, Oculus SHALL require explicit allowlists for:
  - repository paths/globs,
  - symbol scopes,
  - maximum payload size,
  - permitted destinations (connector types / LLM endpoints).

REQ-F-022 — Redaction & Minimization Modes
- Oculus SHALL support at minimum the following modes:
  - SUMMARY_ONLY: no raw code; only abstract summaries.
  - SNIPPET: limited snippets with size caps and path allowlist.
  - AST_ONLY (if supported): structured representation without raw identifiers where feasible.
  - FULL_CONTEXT (explicitly discouraged; must require CR + Security approval in enterprise profile).
- Policy profiles SHALL define the default mode; default is SUMMARY_ONLY.

REQ-F-023 — Preflight Policy Evaluation
- Before any egress, Oculus SHALL perform a preflight that checks:
  - allowlist match,
  - data class,
  - secret scanning,
  - payload size,
  - destination allowlist,
  producing a deterministic ALLOW/BLOCK decision.

REQ-F-024 — User Confirmation (Optional Policy)
- Policy MAY require interactive confirmation for any non-summary payload egress; when enabled:
  - Oculus SHALL show a redacted preview and require explicit confirmation.

D. Local Storage Security
REQ-F-030 — Local Store Permissions
- Oculus SHALL ensure `.oculus/` and sensitive SSOT evidence directories are created with restrictive file permissions appropriate to the OS.

REQ-F-031 — Encryption at Rest (Configurable)
- Oculus SHOULD support encryption at rest for:
  - connector caches,
  - audit logs,
  - KG DB (if supported by chosen engine),
  using OS key management where feasible.
- If encryption is not available for a store, Oculus SHALL document the limitation and provide mitigations (e.g., place stores on encrypted disk).

REQ-F-032 — Data Retention & Deletion
- Oculus SHALL support configurable retention policies for:
  - caches,
  - evidence bundles,
  - audit logs,
  including a secure deletion workflow (best-effort depending on filesystem).

E. Audit Logging
REQ-F-040 — Egress Audit Log
- Oculus SHALL write an audit record for every attempted external call (allowed or blocked) including:
  - timestamp_utc
  - repo_commit context
  - destination (connector/LLM)
  - operation type
  - payload classification and mode (SUMMARY/SNIPPET/etc.)
  - policy rule ID
  - outcome (ALLOWED/BLOCKED)
  - reason_code (if blocked)
- Audit logs SHALL never include secrets or raw restricted payloads.

REQ-F-041 — Gatekeeper Audit Log
- Gatekeeper PASS/WARN/BLOCK decisions SHALL be logged with:
  - policy profile,
  - triggered rule IDs,
  - evidence references,
  - override usage (if any).

REQ-F-042 — Tamper Evidence (Best Effort)
- Audit logs SHOULD be tamper-evident via:
  - append-only design,
  - hash chaining, or
  - signed log segments,
  as feasible for local-first environments.

F. Secure Development & Supply Chain
REQ-F-050 — Dependency Hygiene
- Oculus SHALL track dependencies with:
  - lockfiles,
  - SBOM generation (e.g., CycloneDX/SPDX) for releases,
  - vulnerability scanning in CI.

REQ-F-051 — Release Signing
- Oculus SHOULD sign release artifacts (binary/package) and publish verification instructions.

REQ-F-052 — Plugin Security Controls
- Plugins SHALL declare capabilities and SHALL be restricted by policy.
- Oculus SHOULD support:
  - plugin signing/verification (v1+),
  - sandboxing/isolation (ADR-driven).

G. Compliance Posture (Framework-Agnostic)
REQ-F-060 — Control Mapping Artifacts
- The project SHALL maintain a control mapping document in SSOT:
  - `/ssot/compliance/CONTROL-MAP.md`
  mapping Oculus controls to common frameworks (SOC2/ISO27001-style categories), without claiming certification.

REQ-F-061 — Evidence for Audits
- For each release, Oculus SHALL provide:
  - evidence bundle index,
  - audit logs (or pointers),
  - SBOM,
  enabling an audit reviewer to trace a gate decision to evidence and code state.

4.2 Non-Functional Requirements (REQ-NFR-###; measurable)

REQ-NFR-001 — No Silent Network Activity
- Default config SHALL produce zero outbound network requests (validated by automated tests).

REQ-NFR-002 — Deterministic Policy Decisions
- For a given config and payload classification, preflight decisions SHALL be deterministic.

REQ-NFR-003 — Minimal Disclosure Defaults
- Default profile SHALL use SUMMARY_ONLY for any allowed external interaction unless explicitly changed.

REQ-NFR-004 — Audit Coverage
- 100% of egress attempts and gate decisions SHALL be logged.

REQ-NFR-005 — Least Privilege
- Connector auth guidance SHALL specify minimal scopes explained in docs; no connector should require admin scopes by default.

REQ-NFR-006 — Incident Readiness
- Security-relevant events SHALL emit stable reason codes and be exportable in a diagnostics bundle (handoff to DOC-16/17).

5) Deliverables
- Threat Model (text + diagram) under `/ssot/security/THREAT-MODEL.md` (created as part of DOC-12 rollout).
- Egress Policy Spec and rule IDs:
  - `/ssot/security/EGRESS-POLICY.md`
- Secret Scanning Rules documentation:
  - `/ssot/security/SECRET-SCANNING.md`
- Audit Log schema (JSON) and reason code catalog.
- Compliance control mapping stub:
  - `/ssot/compliance/CONTROL-MAP.md`
- CI security gates:
  - no-egress tests,
  - dependency vulnerability scanning,
  - SBOM generation for release tags.

6) Acceptance Criteria & Verification (AC-###; testable)
AC-001 — Default No-Egress
- Running `init/index/query/view/blast/verify` with default config produces zero outbound network activity and no “ALLOWED” egress audit entries.

AC-002 — Policy Blocks Disallowed Payloads
- With connectors/LLM enabled but path not allowlisted, preflight blocks egress and logs:
  - outcome=BLOCKED, reason_code=EGR-ALLOWLIST-DENY.

AC-003 — Secret Scanning Blocks Egress
- With a fixture containing synthetic secrets, any attempt to egress content triggers BLOCK and logs:
  - reason_code=EGR-SECRET-DETECTED,
  without storing the secret value.

AC-004 — Audit Log Completeness
- For a scenario with N attempted egress calls, audit log contains N entries with required fields.

AC-005 — Tamper Evidence (If Implemented)
- Modifying an audit log segment is detected by verification tooling (hash chain or signature check).

AC-006 — SBOM and Dependency Scanning
- Release pipeline outputs SBOM and passes vulnerability scan thresholds (thresholds defined by security policy).

AC-007 — Evidence Traceability
- A gate BLOCK decision can be traced to:
  - policy rule ID,
  - evidence manifest,
  - repo_commit,
  via stored artifacts.

7) Governance (SSOT)
7.1 SSOT definition + update rules
- DOC-12 is SSOT for security and privacy posture.
- Any change to egress defaults, redaction modes, or secret scanning behavior requires CR-### and Security approval.

7.2 ADR process
- ADR REQUIRED for:
  - encryption-at-rest approach (ADR-016),
  - audit log tamper-evidence mechanism (ADR-017),
  - plugin isolation and signing strategy (ADR-002 refinement),
  - secret scanning engine selection (ADR-018).

7.3 Change control
- Breaking changes to security-relevant schemas (audit log, policy rules) require CR-### and version bumps.

7.4 Roles & responsibilities (RACI if relevant)
- Accountable: Security Lead.
- Responsible: Security engineering + platform engineering implementing controls and tests.
- Consulted: QA Lead (verification), SRE Lead (release pipeline), Product Owner (UX impacts).
- Informed: Delivery Lead, stakeholders, and (where applicable) compliance/audit partners.

8) Risks & mitigations (RISK-###)
RISK-001 — Accidental data egress through misconfiguration
- Mitigation: secure defaults; allowlists; preflight; explicit confirmation policies; audit logs.

RISK-002 — Secret scanning false negatives/positives
- Mitigation: layered detection; configurable patterns; continuous tuning via fixtures; never allow DC-3 by default.

RISK-003 — Local data theft (device compromise)
- Mitigation: recommend encrypted disks; optional encryption at rest; restrictive permissions; minimize cached content.

RISK-004 — Plugin supply chain risk
- Mitigation: capability restrictions; sandboxing; future signing; curated plugin registry (optional).

RISK-005 — Compliance misinterpretation as certification
- Mitigation: CONTROL-MAP is “mapping only”; avoid certification claims; require legal/compliance review for marketing.

9) Open questions (OQ-###)
OQ-001 — Mandatory compliance targets
- Which frameworks are required by target customers (SOC2, ISO 27001, internal banking standards)?

OQ-002 — Encryption requirements
- Is encryption-at-rest mandatory for KG DB and caches, or is “use encrypted disk” acceptable?

OQ-003 — Allowed LLM endpoints
- Are cloud LLMs permitted at all for target markets? If yes, which vendors/endpoints?

OQ-004 — Audit log storage strategy
- Where should audit logs live in enterprise setups: local only, central SIEM export (optional), both?

OQ-005 — Plugin trust model
- Are third-party plugins allowed, or only first-party?

10) Appendix

A) Reason Code Catalog (Initial)
- EGR-DISABLED: external calls disabled by config
- EGR-ALLOWLIST-DENY: payload path/symbol not allowlisted
- EGR-DESTINATION-DENY: destination not permitted
- EGR-SECRET-DETECTED: secret scan found restricted token
- EGR-PAYLOAD-TOO-LARGE: payload exceeds configured limit
- EGR-CLASSIFICATION-RESTRICTED: DC-3 blocked by policy

B) Data Handling Summary Table (Default Profile)
- DC-0: allowed; may be shared if allowlisted
- DC-1: allowed; summary preferred
- DC-2: local-only by default; summary-only if external enabled and allowlisted
- DC-3: blocked from egress by default; requires explicit restricted override policy + approvals

C) Security Testing Checklist (Minimum)
- No-egress default instrumentation test
- Allowlist deny tests (paths/symbols)
- Secret scanning tests with fixtures
- Audit log completeness tests
- Dependency vulnerability scanning
- SBOM generation for releases

