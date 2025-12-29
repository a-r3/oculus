DoC++: Data & Integrations — Oculus (Connectors, Artifact Models, Offline Sync)

doc_id: DOC-11

version: v0.1

status: Draft

owner: Integrations Lead / Platform Engineer

audience: Engineering, Security, QA/Verification, SRE/Operations, Product

last_updated_utc: 2025-12-18T00:00:00Z

1) Purpose
Define how Oculus integrates with external systems (opt-in) while preserving:
- local-first default behavior,
- strict privacy/egress controls,
- deterministic, auditable provenance,
- connector reliability via contract-based integration design.

2) Scope
2.1 In-Scope
- Connector abstraction layer and capability model.
- Canonical external artifact model (Issue/PR/Discussion/Comment/Attachment metadata pointers).
- Data ingestion, caching, and TTL rules.
- Mapping external artifacts to commits and code entities (linking and mention detection).
- Offline-first sync behavior (degraded mode).
- Authentication models and secret handling requirements (high-level; detailed controls in DOC-12).
- Contract tests and mock strategy for connectors.

2.2 Out-of-Scope
- Vendor-by-vendor field mapping exhaustiveness (initial mapping is sufficient for MVP; deepening is iterative).
- Building a hosted sync service.
- Storage engine selection for KG (ADR-001; DOC-08).

3) Context & Background
Oculus’s archaeology and decision support improve significantly when code can be linked to:
- PR discussions explaining tradeoffs,
- issue tickets describing bugs and constraints,
- incident postmortems and hotfix notes,
- architecture decisions (ADRs) and changes (CRs).

However, most target environments (enterprise, regulated) require:
- minimal external dependency,
- strict data egress control,
- audit logs for any network interaction,
- ability to operate entirely offline.

Therefore connectors are:
- disabled by default,
- constrained by explicit policies (allowlists, redaction, TTL),
- designed for deterministic caching and provenance.

4) Requirements
4.1 Functional Requirements (REQ-F-###)

A. Connector Architecture
REQ-F-001 — Connector Abstraction Interface
- Oculus SHALL define a connector interface with the following primitives:
  - `authenticate()` (or configuration validation hook)
  - `fetch_artifact(artifact_ref)` → `ExternalArtifact`
  - `search_artifacts(query, scope)` → list of `ExternalArtifact`
  - `fetch_thread(artifact_ref)` → `DiscussionThread` (optional capability)
  - `rate_limits()` → current known limits (optional)
  - `capabilities()` → declared connector capabilities (see REQ-F-003)

REQ-F-002 — Connector Types
- Oculus SHALL support connector categories:
  - SCM/Hosting (e.g., PR metadata, commit linkage)
  - Issue tracker (tickets, status, labels)
  - Discussion/Chat (threads; optional in MVP)
- Each connector SHALL be independently enabled/disabled.

REQ-F-003 — Capability Declaration
- Each connector SHALL declare capabilities, including:
  - ARTIFACT_FETCH (single artifact)
  - ARTIFACT_SEARCH (query support)
  - THREAD_FETCH (comments/discussion)
  - LINK_RESOLUTION (e.g., PR↔commit mapping)
  - WEBHOOKS (not required; future)
- Policy engine SHALL use capabilities to decide allowed operations.

REQ-F-004 — Strict Policy Mediation
- All connector calls SHALL be routed through the Policy Engine:
  - if policy denies, call is blocked,
  - denial is audit-logged with reason code.

B. Canonical External Artifact Model
REQ-F-010 — ExternalArtifact Canonical Schema
- Oculus SHALL represent external artifacts using a canonical model:
  - `source_system` (e.g., jira, github, gitlab)
  - `artifact_type` (issue, pull_request, discussion, comment, incident)
  - `external_id` (stable within source)
  - `url` (optional; may be withheld by policy)
  - `title` (optional)
  - `state` (open/closed/merged/etc.)
  - `created_at`, `updated_at`
  - `labels/tags` (optional)
  - `participants` (optional; minimal)
  - `content_excerpt` (optional; policy-controlled)
  - `content_hash` (for cache integrity)
  - `provenance` (retrieval timestamp, connector version)

REQ-F-011 — DiscussionThread Model (Optional)
- When THREAD_FETCH is supported, Oculus SHALL model threads as:
  - `thread_id` + ordered `messages[]` with:
    - author id, timestamp, content_excerpt (policy-controlled), message_id.

REQ-F-012 — Minimal Storage Principle
- Connectors SHALL store only the fields required for:
  - linking,
  - archaeology summaries,
  - traceability references,
  unless policy explicitly allows content caching.

C. Linking & Mention Extraction
REQ-F-020 — Local Reference Extraction
- Oculus SHALL extract references from:
  - commit messages,
  - PR titles (if fetched),
  - branch names (optional),
  using configurable regex patterns, producing `REFERENCES` edges.

REQ-F-021 — Artifact Resolution
- If policy permits, Oculus SHALL resolve extracted references by calling connectors and enriching KG with:
  - `ExternalArtifact` nodes,
  - `ASSOCIATED_WITH` edges (artifact↔commit),
  - `MENTIONS` edges (artifact↔code entities) when parseable.

REQ-F-022 — Code Mention Detection (Optional MVP; v1)
- Oculus SHOULD detect code mentions in artifact content via:
  - file paths, symbol patterns, code blocks,
  and store them as heuristic links with confidence < 1.

REQ-F-023 — ADR/CR/CTX Cross-Linking
- Oculus SHALL link SSOT artifacts (ADR/CR/CTX) to external artifacts when referenced, using:
  - explicit links in SSOT docs,
  - artifact key extraction.

D. Caching, Offline Behavior, and TTL
REQ-F-030 — Local Cache Store
- Connector-fetched metadata SHALL be cached under:
  - `.oculus/cache/<connector>/<artifact_type>/<external_id>.json`
  or engine-appropriate equivalent, with schema versioning.

REQ-F-031 — Cache TTL & Refresh
- Cache entries SHALL have TTL and refresh rules:
  - TTL default per policy profile (e.g., 24h enterprise; 1h dev; configurable),
  - stale-while-offline behavior: use cached metadata but mark as stale in outputs.

REQ-F-032 — Offline Degraded Mode
- When offline or connectors disabled, Oculus SHALL:
  - still extract local references (commit messages),
  - display “unresolved references” as placeholders,
  - never block core workflows solely due to inability to fetch external metadata (unless policy explicitly mandates it for high-assurance).

REQ-F-033 — Cache Integrity & Provenance
- Cache entries SHALL include:
  - retrieval timestamp,
  - connector version,
  - content hash/checksum,
  enabling tamper detection and reproducibility.

E. Authentication & Secrets (Interface-Level)
REQ-F-040 — Secret Input Mechanisms
- Connectors SHALL support auth via:
  - environment variables,
  - OS keychain/credential store (preferred; if supported),
  - config references to secret names (not plaintext),
  with plaintext secrets in config prohibited by default policy.

REQ-F-041 — Least Privilege Scopes
- Connector documentation SHALL specify minimal required scopes/permissions per source system.

REQ-F-042 — Audit Logging for External Calls
- Each connector call SHALL be audit-logged with:
  - destination (source_system),
  - operation type,
  - artifact identifiers (no sensitive content),
  - policy rule ID allowing it,
  - timestamp and repo_commit context.

F. Contract Testing & Reliability
REQ-F-050 — Connector Contract Tests
- For each connector, Oculus SHALL provide contract tests using:
  - recorded fixtures OR a local mock server (preferred for determinism),
  verifying:
  - schema conformance,
  - rate limit handling,
  - failure modes (timeouts, 401/403),
  - pagination correctness.

REQ-F-051 — Backoff and Retry Policy
- Connectors SHALL implement bounded retries with exponential backoff:
  - retries disabled or minimized in offline mode,
  - retries never bypass policy checks.

REQ-F-052 — Partial Failure Handling
- Connector failures SHALL degrade gracefully:
  - return partial enrichment,
  - mark artifacts as unresolved,
  - never corrupt KG or block non-connector workflows by default.

4.2 Non-Functional Requirements (REQ-NFR-###; measurable)

REQ-NFR-001 — Default-Off Network
- With default config, connector subsystem SHALL perform zero network calls.

REQ-NFR-002 — Deterministic Caching
- Given identical connector responses and config, cached artifacts SHALL be stored deterministically (stable keys, stable ordering).

REQ-NFR-003 — Privacy & Minimization
- Cached artifact content SHALL be minimized; content excerpts are disabled by default unless policy enables them.

REQ-NFR-004 — Connector Latency Budgets
- Connector calls SHALL have bounded timeouts (e.g., ≤ 5s per request, configurable).
- Archaeology/blast radius workflows SHALL not exceed overall time budget due to connector calls; when budget exceeded, Oculus SHALL return partial results with clear “incomplete enrichment” markers.

REQ-NFR-005 — Auditability
- 100% of external calls SHALL be represented in an audit log record.

REQ-NFR-006 — Enterprise Compatibility
- Connectors SHOULD support self-hosted variants where feasible (e.g., GitHub Enterprise / GitLab self-managed), subject to policy and configuration.

5) Deliverables
- Connector interface specification (code + docs).
- Canonical ExternalArtifact and DiscussionThread schemas (JSON Schema).
- Reference implementations (MVP):
  - Connector A: Issue tracker (TBD by ADR)
  - Connector B: SCM/PR host (TBD by ADR)
- `.oculus/cache/` layout and cache schema versioning.
- Contract test harness + fixtures/mocks.
- Documentation: minimal required scopes and configuration examples (without secrets).

6) Acceptance Criteria & Verification (AC-###; testable)
AC-001 — Default-Off Guarantee
- Running Oculus core workflows with default config generates no network activity and no connector audit entries.

AC-002 — Policy Enforcement
- Enabling connectors but denying `ARTIFACT_FETCH` in policy results in blocked calls with an audit log entry including reason code and rule ID.

AC-003 — Deterministic Cache Writes
- For a mocked connector response, cache files produced are byte-identical across repeated runs.

AC-004 — Offline Degraded Mode
- With network disabled, archaeology shows unresolved references without failing and marks enrichment as incomplete.

AC-005 — Contract Tests
- Each connector passes contract tests for:
  - auth failure handling,
  - rate limiting behavior,
  - pagination correctness,
  - schema conformance.

AC-006 — Partial Failure Handling
- Simulated connector outage returns partial enrichment with explicit markers and does not block blast radius computation.

7) Governance (SSOT)
7.1 SSOT definition + update rules
- DOC-11 is SSOT for connector architecture, canonical artifact models, and caching rules.
- Changes to canonical schemas require CR-### and schema version bump.

7.2 ADR process
- ADR REQUIRED for:
  - MVP connector selection (ADR-013),
  - caching TTL defaults per profile (ADR-014),
  - mock/fixture strategy for contract tests (ADR-015).

7.3 Change control
- Breaking changes to connector interface or canonical artifact schema require CR-### and compatibility notes.

7.4 Roles & responsibilities (RACI if relevant)
- Accountable: Integrations Lead.
- Responsible: Connector engineers implementing specific connectors and tests.
- Consulted: Security Lead (auth/egress), QA Lead (determinism), SRE Lead (timeouts/backoff), Product Owner (usefulness).
- Informed: Documentation Owner (SSOT compliance), Delivery Lead.

8) Risks & mitigations (RISK-###)
RISK-001 — Connector sprawl increases maintenance cost
- Mitigation: strict abstraction, capability model, prioritize minimal MVP set, contract tests.

RISK-002 — Privacy incidents via cached content
- Mitigation: minimal fields by default, encryption at rest (DOC-12), allowlists, audit logs, TTL.

RISK-003 — Nondeterminism due to changing external data
- Mitigation: snapshot by caching with timestamps; mark stale; avoid using external content for deterministic gates unless explicitly configured.

RISK-004 — Rate limit and reliability issues
- Mitigation: bounded retries, backoff, caching, partial enrichment behavior.

RISK-005 — Authentication complexity in enterprise environments
- Mitigation: support keychain/env/secrets manager references; document minimal scopes; provide clear diagnostics.

9) Open questions (OQ-###)
OQ-001 — MVP connector targets
- Which issue tracker and PR host must be supported first?

OQ-002 — Self-hosted requirements
- Are GitHub Enterprise / GitLab self-managed / Jira Data Center mandatory?

OQ-003 — Content caching policy
- Is content_excerpt ever allowed by default in any profile, or always opt-in?

OQ-004 — Chat/discussion connectors
- Is Slack/MS Teams support required, or deferred?

OQ-005 — Artifact link patterns
- What are the organization’s standard ticket key formats and PR reference conventions?

10) Appendix

A) Example Capability Declaration (Conceptual)
- capabilities:
  - ARTIFACT_FETCH: true
  - ARTIFACT_SEARCH: true
  - THREAD_FETCH: false
  - LINK_RESOLUTION: true

B) Example Cache Record Fields (Minimum)
- schema_version
- source_system
- artifact_type
- external_id
- retrieved_at_utc
- ttl_seconds
- title/state (if allowed)
- content_excerpt (optional; policy-gated)
- content_hash
- connector_version

C) Example Audit Log Record (Conceptual)
- event_id
- timestamp_utc
- repo_commit
- operation: ARTIFACT_FETCH
- destination: jira
- artifact_id: ABC-123
- policy_rule_id: POLICY-EGRESS-002
- outcome: ALLOWED|BLOCKED
- reason_code (if blocked)

