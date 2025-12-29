DoC++: Temporal & Archaeology Subsystem — Oculus (Provenance, “Why”, and Memory)

doc_id: DOC-09

version: v0.1

status: Draft

owner: Architect / Tech Lead (Archaeology Domain Owner)

audience: Engineering, Product, QA/Verification, Security, SRE/Operations

last_updated_utc: 2025-12-18T00:00:00Z

1) Purpose
Specify how Oculus reconstructs and preserves “why”:
- mine and model temporal evolution from Git history,
- link code to decisions (ADR/CR), issues/PRs (connectors), and curated Context Notes (CTX),
- produce deterministic, auditable archaeology outputs that reduce institutional memory loss.

2) Scope
2.1 In-Scope
- Temporal data ingestion from Git: commits, parents, authors, touched files, message parsing.
- “Significance” detection: identifying key commits and fragile/hot spots.
- Linking code entities to external artifacts (opt-in): PRs/issues/discussions.
- Context Note (CTX) lifecycle: creation, updates, provenance rules, SSOT storage.
- “Chronoscope” TUI panel data model and query contracts.
- Privacy model for context acquisition and caching.

2.2 Out-of-Scope
- Detailed connector implementations (DOC-11).
- Knowledge Graph core schema (DOC-08) beyond archaeology-specific aspects.
- Formal verification details (DOC-10).
- Compliance mapping and encryption specifics (DOC-12).

3) Context & Background
Most professional development is “change existing systems safely.” The dominant failure mode of speed-first AI tools is producing changes without preserving:
- causal context (“why the code is weird”),
- temporal context (“what broke last time we touched this”),
- decision context (“what tradeoff was accepted”).
Oculus treats history and provenance as first-class engineering artifacts, not optional commentary.

4) Requirements
4.1 Functional Requirements (REQ-F-###)

A. Git Mining & Temporal Modeling
REQ-F-001 — Commit Graph Ingestion
- Oculus SHALL ingest Git commit DAG including:
  - commit hash, parent(s), author identity, timestamp, message,
  - touched files list,
  - diff summary metrics (additions/deletions; exactness depends on performance budget).

REQ-F-002 — Identity Resolution
- Oculus SHALL map commit authors to a canonical `Identity` record using:
  - email/name normalization,
  - optional `.mailmap` support,
  - local alias rules in config.
- If mapping is ambiguous, Oculus SHALL preserve original fields and flag ambiguity.

REQ-F-003 — Commit-to-Entity Attribution
- Oculus SHALL attribute commits to code entities using:
  - file path → entity containment mapping (exact),
  - optional symbol-level mapping when parsers allow (preferred),
  producing `TOUCHES` and `MODIFIED/INTRODUCED/DELETED` edges with provenance.

REQ-F-004 — Time Windows & Snapshots
- Archaeology queries SHALL operate on:
  - a KG snapshot tied to a repo commit hash, and
  - optionally a time window (e.g., last 90 days) for hotspot analysis.

B. Key Commit & Fragility Detection (“Significance”)
REQ-F-010 — Significance Scoring
- Oculus SHALL compute a deterministic significance score for commits per entity using at minimum:
  - magnitude of change (diff size proxy),
  - semantic change signals (signature/API changes where detectable),
  - revert patterns,
  - “fix” keywords or linked ticket references,
  - adjacency to incident/hotfix tags (if available).

REQ-F-011 — Hotspot Detection
- Oculus SHALL compute deterministic hotspot indicators for entities:
  - churn (changes per window),
  - author spread (bus factor proxy),
  - revert frequency,
  - fix clustering (multiple bugfix commits touching the same region).

REQ-F-012 — “Fragile Region” Flagging
- Oculus SHALL flag entities/regions as “fragile” when hotspot indicators exceed policy thresholds, and SHALL surface this in:
  - archaeology reports,
  - blast radius risk scoring,
  - TUI chronoscope.

C. External Artifact Linking (Opt-in)
REQ-F-020 — Artifact Reference Extraction (Local)
- Oculus SHALL parse commit messages for structured references using configurable patterns:
  - issue keys (e.g., ABC-123),
  - PR numbers (#123),
  - URLs (optional; policy governed).
- Extracted references SHALL be stored as `REFERENCES` edges with provenance `derived` and confidence.

REQ-F-021 — Connector-Enriched Linking
- When connectors are enabled, Oculus SHALL:
  - resolve referenced artifacts to metadata (title/state/links),
  - link artifacts to commits and, where possible, to code entities (`MENTIONS`, `ASSOCIATED_WITH`).

REQ-F-022 — Caching Rules for External Metadata
- External metadata caching SHALL be:
  - minimal-field,
  - time-bounded (TTL),
  - stored locally under `.oculus/cache/`,
  and SHALL respect egress policy and encryption rules defined in DOC-12.

D. Context Notes (CTX) as SSOT Artifacts
REQ-F-030 — CTX Creation Workflow
- Oculus SHALL support exporting archaeology results as a Context Note:
  - `/ssot/context/CTX-###-<slug>.md`
  with required fields:
  - CTX ID, status, owner, scope (symbols/files/modules), repo_commit(s), sources, and summary.

REQ-F-031 — CTX Update Rules
- Updating an Approved CTX artifact SHALL require a CR-### per DOC-01.
- Oculus SHALL preserve a “Provenance” section in CTX listing all sources (commits, artifacts, human notes).

REQ-F-032 — CTX Binding to Code Entities
- Oculus SHALL link CTX artifacts into the KG as `ContextNote` nodes connected to code entities via a `EXPLAINS` (or equivalent) relationship, with pointers to SSOT paths.

REQ-F-033 — CTX “Do Not Guess” Policy
- Archaeology outputs SHALL distinguish:
  - observed facts (from git/connector/SSOT artifacts),
  - inferred hypotheses (explicitly labeled).
- Oculus SHALL never present an inference as a fact.

E. Chronoscope (TUI Temporal Panel)
REQ-F-040 — Chronoscope Data Contract
- The Chronoscope view SHALL show, for a selected entity:
  - top commits by significance (configurable N),
  - authorship summary,
  - churn over time (bucketed),
  - linked artifacts (issues/PRs),
  - linked CTX notes and ADR/CR references.

REQ-F-041 — Deterministic Ordering
- Chronoscope lists SHALL be deterministic with stable tie-breakers.

F. Archaeology Report Output Contract
REQ-F-050 — Report Content (Minimum)
- Archaeology report SHALL include:
  - entity identifier(s) and scope,
  - “What it does now” (observed),
  - “Key changes over time” (commits),
  - “Why” section (linked artifacts + CTX + ADRs),
  - “Warnings” (fragility/hotspot indicators),
  - “Verification advice” (recommended evidence checks; references to invariants if present).

REQ-F-051 — JSON + Text Output
- Archaeology reports SHALL support:
  - human-readable output,
  - JSON output with schema versioning for automation and TUI usage.

4.2 Non-Functional Requirements (REQ-NFR-###; measurable)

REQ-NFR-001 — Determinism
- For a fixed repo commit and config, archaeology reports SHALL be reproducible (excluding normalized timestamps).

REQ-NFR-002 — Explainability
- Every “warning” or “fragility” flag SHALL include:
  - the metric(s) triggering it,
  - the threshold,
  - the evaluated values.

REQ-NFR-003 — Privacy by Default
- With connectors disabled, archaeology SHALL use only local Git and SSOT artifacts.
- With connectors enabled, any external lookup SHALL be policy-governed and audited.

REQ-NFR-004 — Performance
- Archaeology query for a single entity SHALL complete within a target budget defined in DOC-05/bench ADR for the reference repo size.

5) Deliverables
- Archaeology report schema (JSON) and renderer.
- Chronoscope data model and TUI panel implementation plan.
- CTX template in `/ssot/templates/CTX-template.md`.
- Reference fixtures:
  - `fixture_history` with known key commits, reverts, and ticket references.
- CI checks:
  - determinism tests for archaeology outputs,
  - “Do Not Guess” labeling enforcement (no unlabeled inference fields in JSON).

6) Acceptance Criteria & Verification (AC-###; testable)
AC-001 — Key Commit Extraction Correctness
- On `fixture_history`, archaeology reports include a known expected set of key commits (by hash) for a target entity.

AC-002 — Fragility Flag Explainability
- When fragility is flagged, the report includes metric values, thresholds, and the triggering rule ID.

AC-003 — Deterministic Output
- Re-running archaeology on the same fixture commit produces identical JSON output (normalized fields excluded).

AC-004 — CTX Export
- Running CTX export produces a valid `/ssot/context/CTX-###-...md` file with required metadata and links.

AC-005 — Connector Opt-In Behavior
- With connectors disabled, no external requests occur and report shows “External artifacts: disabled”.
- With connectors enabled, resolved artifact metadata appears and is logged per egress auditing rules.

AC-006 — “Do Not Guess” Compliance
- Reports label inferred content; removing labels fails a schema validation test.

7) Governance (SSOT)
7.1 SSOT definition + update rules
- DOC-09 is SSOT for archaeology workflows, CTX semantics, and chronoscope contracts.
- Changes to CTX required fields require CR-### and schema version bump.

7.2 ADR process
- ADR REQUIRED for:
  - significance scoring formula (ADR-008),
  - author identity resolution rules (ADR-009),
  - commit-to-symbol attribution strategy per language (ADR-010).

7.3 Change control
- Any breaking change to archaeology report JSON schema requires CR-### and a schema major version bump.

7.4 Roles & responsibilities (RACI if relevant)
- Accountable: Architect/Tech Lead.
- Responsible: Engineering owner for archaeology engine + TUI chronoscope.
- Consulted: QA Lead (determinism and fixtures), Security Lead (connector privacy), Product Owner (report usefulness).
- Informed: SRE/Operations (performance and diagnostics), Documentation Owner (SSOT compliance).

8) Risks & mitigations (RISK-###)
RISK-001 — “Why” inferred incorrectly
- Mitigation: strict fact vs inference separation; confidence tagging; CTX human curation path.

RISK-002 — Author identity ambiguity reduces usefulness
- Mitigation: .mailmap support; local alias config; preserve raw identity and flag ambiguity.

RISK-003 — Too much noise in hotspot/fragility flags
- Mitigation: policy thresholds; provide rationale; allow per-repo tuning; surface confidence levels.

RISK-004 — Connector data becomes privacy liability
- Mitigation: default-off; minimal caching; encryption; audit logs; allowlists and TTL.

RISK-005 — Performance degradation on large histories
- Mitigation: incremental mining; windowing; precomputed aggregates stored in KG snapshot metadata.

9) Open questions (OQ-###)
OQ-001 — Significance scoring weights
- What default weights for diff-size vs revert vs “fix” keywords; do we ship profiles?

OQ-002 — How to detect semantic API changes across languages
- Which parsers support signature hashing reliably; fallback strategy?

OQ-003 — CTX governance
- Who can approve CTX notes; do CTX notes require review for critical surfaces?

OQ-004 — Connector caching policy defaults
- TTL defaults; encryption requirements; what fields are allowed to be cached.

10) Appendix

A) CTX Required Fields (Template Outline)
- DoC++: Context Note — <Title>
- ctx_id: CTX-###
- version / status / owner / audience / last_updated_utc
- Scope: symbols/files/modules
- Observed facts (sources)
- Inferred hypotheses (clearly labeled)
- Key commits (hash + reason)
- Linked artifacts (issues/PRs)
- Related ADR/CR
- Safety notes / regression risks
- Verification guidance
- Evidence links

B) Example Chronoscope Rows (Conceptual)
- 2019-03-14 | commit abc123 | “Fix floating point rounding for corporate accounts” | linked: BANK-431
- 2021-09-02 | commit def456 | “Refactor interest calc pipeline” | linked: PR#88
- 2023-01-10 | commit 987xyz | “Revert: rounding changes” | linked: incident INC-77

