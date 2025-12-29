DoC++: Plugin & Extensibility Architecture — Oculus (Capabilities, Isolation, Versioning)

doc_id: DOC-19

version: v0.1

status: Draft

owner: Platform Architect (Plugins)

audience: Engineering, Security, QA/Verification, SRE/Operations, Product

last_updated_utc: 2025-12-18T00:00:00Z

1) Purpose
Define an implementation-grade plugin architecture for Oculus that enables extensibility (languages, verifiers, connectors, UI panels) without compromising:
- determinism and reproducibility,
- KG and evidence integrity,
- no-silent-egress defaults,
- auditability and enterprise security posture.

2) Scope
2.1 In-Scope
- Plugin types and their contracts.
- Plugin manifest schema and capability declaration model.
- Compatibility/versioning rules (core ↔ plugin).
- Isolation and failure containment requirements.
- Data access boundaries (KG read/write, filesystem, network).
- Plugin distribution and trust model (first-party vs third-party; signing optional).
- Test strategy for plugins (contract tests, security tests).

2.2 Out-of-Scope
- Implementation details of a specific plugin (e.g., Rust analyzer).
- Marketplace/hosting service.
- Legal/licensing policy for third-party plugins (organization-specific).

3) Context & Background
Oculus must evolve across ecosystems and environments. Plugins are a controlled extension mechanism—NOT a free-for-all:
- plugins must not corrupt KG or evidence,
- plugins must not bypass policy (especially egress controls),
- plugin output must be deterministic or explicitly labeled as heuristic,
- plugin actions must be attributable and auditable.

4) Requirements
4.1 Functional Requirements (REQ-F-###)

A. Plugin Taxonomy & Contracts
REQ-F-001 — Supported Plugin Categories
- Oculus SHALL support at minimum these plugin categories:
  - PLUG-LANG: Language Analyzer (parsing, symbol extraction, relationship edges)
  - PLUG-VERIFY: Verification Backend (PBT runner, spec checker integration)
  - PLUG-CONNECT: Connector (issue/PR/discussion systems; opt-in)
  - PLUG-UI: TUI Extension (optional; additional panels/views)
  - PLUG-POLICY: Policy Rule Extension (optional; must be tightly controlled)

REQ-F-002 — Category-Specific Interfaces
- Each category SHALL have a distinct interface contract:
  - PLUG-LANG: `analyze(repo_commit, files[]) -> GraphDelta`
  - PLUG-VERIFY: `plan(change_set, invariants) -> CheckPlan` and `run(CheckPlan) -> CheckResult + Evidence`
  - PLUG-CONNECT: `fetch/search` methods per DOC-11 plus capability declaration
  - PLUG-UI: `register_view()` and `render(state)` (read-only state access by default)
  - PLUG-POLICY: `register_rules()` with deterministic evaluation requirement

REQ-F-003 — Standardized Plugin Outputs
- Plugin outputs SHALL be normalized into core formats:
  - GraphDelta for KG modifications,
  - CheckResult for verification,
  - ExternalArtifact for connectors,
  - ViewModel updates for UI,
  with schema versioning.

B. Plugin Manifest & Metadata
REQ-F-010 — Manifest Required
- Every plugin SHALL ship with a manifest file (e.g., `plugin.json`) containing:
  - plugin_id (unique, stable)
  - name, description
  - plugin_version (SemVer)
  - plugin_category (one of REQ-F-001)
  - core_compatibility:
    - min_core_version
    - max_core_version (or compatible range)
    - required_schema_versions (KG/report/config if relevant)
  - entrypoint (binary/module reference)
  - capabilities (REQ-F-020)
  - deterministic_claim (true/false; if false, must specify nondeterminism sources)
  - author, license (metadata)
  - signing info (optional)

REQ-F-011 — Manifest Validation
- Oculus SHALL validate manifests on load and refuse to load plugins that:
  - lack required fields,
  - declare incompatible core versions,
  - declare forbidden capabilities under current policy profile,
  - fail signature checks when signature enforcement is enabled.

REQ-F-012 — Plugin Registry (Local)
- Oculus SHALL maintain a local registry file under `.oculus/plugins/registry.json` containing:
  - installed plugins,
  - resolved compatibility state,
  - last load status,
  - hashes of plugin artifacts for tamper detection (best-effort).

C. Capability Model & Least Privilege
REQ-F-020 — Capability Declaration (Mandatory)
- Plugins SHALL declare capabilities using an allowlist model, including:
  - CAP-KG-READ
  - CAP-KG-WRITE (restricted; only via GraphDelta application)
  - CAP-FS-READ (scoped paths)
  - CAP-FS-WRITE (scoped paths; default denied)
  - CAP-NETWORK (default denied)
  - CAP-PROCESS-EXEC (running external tools; restricted)
  - CAP-SECRETS-ACCESS (default denied; typically prohibited)
  - CAP-UI-REGISTER (for PLUG-UI)

REQ-F-021 — Path Scoping
- CAP-FS-READ/WRITE SHALL specify explicit path allowlists:
  - repo-relative globs and/or SSOT subtrees.
- Plugins SHALL not access outside allowlisted scopes.

REQ-F-022 — Network Mediation
- Any CAP-NETWORK plugin action SHALL be mediated by the Policy Engine and subject to:
  - destination allowlists,
  - redaction/minimization,
  - secret scanning preflight,
  - audit logging,
  identical to core connector/LLM flows.

REQ-F-023 — External Process Execution
- CAP-PROCESS-EXEC SHALL be restricted to:
  - allowlisted executables,
  - allowlisted args patterns (where feasible),
  - timeouts and resource limits,
  and SHALL emit audit entries for each invocation.

D. Isolation & Failure Containment
REQ-F-030 — Isolation Strategy (Configurable)
- Oculus SHALL support an isolation strategy for plugins, selectable by config/profile:
  - ISOL-1 In-Process (MVP-possible; strict guards required)
  - ISOL-2 Out-of-Process (recommended for untrusted plugins; OS process sandbox)
  - ISOL-3 WASM Sandbox (optional v1+)
- Security profiles SHALL define defaults (e.g., enterprise = out-of-process).

REQ-F-031 — No KG Corruption Guarantee
- Plugins SHALL not write to KG directly. They SHALL only propose changes via GraphDelta, and core SHALL apply deltas with validation:
  - schema validation,
  - determinism/canonicalization enforcement,
  - provenance tagging (plugin_id + version).

REQ-F-032 — Timeouts and Resource Limits
- Oculus SHALL enforce per-plugin execution limits:
  - wall-clock timeout,
  - memory limit (where feasible),
  - CPU quota (best-effort),
  and SHALL terminate plugins exceeding limits.

REQ-F-033 — Failure Handling
- Plugin failures SHALL:
  - not crash Oculus,
  - not partially apply KG changes,
  - produce structured error reports,
  - be recorded in plugin registry and diagnostics bundle.

E. Determinism, Heuristics, and Provenance
REQ-F-040 — Deterministic Mode
- Oculus SHALL support a “deterministic mode” where only plugins with `deterministic_claim=true` are permitted for gated workflows.

REQ-F-041 — Heuristic Outputs
- If a plugin produces heuristic outputs:
  - outputs MUST include confidence scores,
  - outputs MUST be labeled as heuristic,
  - Gatekeeper MUST be able to exclude heuristic edges/results via policy.

REQ-F-042 — Provenance Tagging
- All plugin-derived KG entities/edges/evidence MUST include provenance:
  - source_kind=plugin
  - plugin_id
  - plugin_version
  - execution_run_id
  - repo_commit context.

F. Distribution, Trust, and Signing
REQ-F-050 — First-Party vs Third-Party Policy
- Oculus SHALL support policy profiles that define whether:
  - only first-party plugins are allowed,
  - third-party plugins are allowed but must be isolated and signed,
  - unsigned plugins are forbidden.

REQ-F-051 — Signature Verification (Optional; Profile-Driven)
- When enabled, Oculus SHALL verify plugin signatures before load.
- Signature failures SHALL block plugin load and emit an audit/security event.

REQ-F-052 — Hash Pinning
- Oculus SHOULD support hash pinning for plugin artifacts in registry:
  - plugin loads only if artifact hash matches pinned value (enterprise profile).

G. Observability & Audit
REQ-F-060 — Plugin Audit Events
- Oculus SHALL emit audit events for:
  - plugin load/unload,
  - plugin capability denials,
  - plugin-triggered egress attempts,
  - plugin external process executions,
  - plugin-caused gate failures (as contributing factors).

REQ-F-061 — Diagnostics Bundle Inclusion
- Diagnostics bundles SHALL include:
  - plugin registry,
  - plugin manifests (redacted of secrets; secrets must not exist there),
  - recent plugin error summaries.

4.2 Non-Functional Requirements (REQ-NFR-###; measurable)

REQ-NFR-001 — Safety by Default
- Default profile SHALL load zero plugins unless explicitly enabled in config.

REQ-NFR-002 — Deterministic Gating
- In Gatekeeper mode for critical surfaces, only deterministic plugins SHALL be permitted unless a policy exception exists and is audited.

REQ-NFR-003 — Compatibility Stability
- Core upgrades SHALL not silently break plugins:
  - incompatible plugins must be detected pre-run with actionable messages.

REQ-NFR-004 — Performance Overhead
- Plugin host overhead for deterministic language analyzer plugins SHALL be bounded (budgets set via benchmarks; must not violate DOC-05 thresholds for standard workflows).

REQ-NFR-005 — Audit Coverage
- 100% of plugin egress/process-exec attempts SHALL be audited.

5) Deliverables
- Plugin manifest JSON schema:
  - `/ssot/schemas/plugin_manifest.schema.json`
- Core plugin host implementation (per chosen isolation strategy).
- GraphDelta schema and validator:
  - `/ssot/schemas/graph_delta.schema.json`
- Plugin contract test harness + sample plugins:
  - sample language analyzer stub,
  - sample verifier stub,
  - sample connector stub (disabled by default).
- Documentation:
  - `/ssot/docs/DOC-19-plugin-architecture.md` (this doc),
  - `/ssot/templates/PLUGIN-template.json`,
  - `/ssot/architecture/ADR-002-plugin-isolation.md` (when decided).

6) Acceptance Criteria & Verification (AC-###; testable)
AC-001 — Manifest Validation
- A plugin missing required manifest fields fails to load with a deterministic error code and message.

AC-002 — Capability Enforcement
- A plugin requesting CAP-NETWORK is denied under default profile and the denial is audited.

AC-003 — No Direct KG Writes
- A malicious test plugin attempting direct KG writes is blocked; only GraphDelta application via core is allowed.

AC-004 — Failure Containment
- A crashing plugin does not crash Oculus; no partial GraphDelta is applied; error is recorded in registry.

AC-005 — Deterministic Mode Enforcement
- In deterministic mode, a plugin with `deterministic_claim=false` is not executed for gated workflows.

AC-006 — Provenance Tagging
- KG edges produced via a plugin GraphDelta carry provenance fields including plugin_id and plugin_version.

AC-007 — Signature Enforcement (If Enabled)
- When signature enforcement is enabled, unsigned or invalidly signed plugins fail to load and emit a security event.

7) Governance (SSOT)
7.1 SSOT definition + update rules
- DOC-19 is SSOT for plugin architecture, contracts, and capability rules.
- Manifest schema and GraphDelta schema are SSOT public interfaces; changes require CR-### and schema versioning updates.

7.2 ADR process
- ADR REQUIRED for:
  - isolation strategy selection and per-profile defaults (ADR-002),
  - signature/trust model (ADR-019),
  - capability taxonomy finalization (ADR-020).

7.3 Change control
- Any change affecting:
  - capability semantics,
  - plugin loading rules,
  - deterministic mode rules,
  requires CR-###, Security review, and updated contract tests.

7.4 Roles & responsibilities (RACI if relevant)
- Accountable: Platform Architect (Plugins) + Security Lead (trust and isolation requirements).
- Responsible: Plugin host engineering team.
- Consulted: QA Lead (contract tests), SRE Lead (resource limits/observability), Product Owner (supported extension points).
- Informed: Delivery Lead, Documentation Owner.

8) Risks & mitigations (RISK-###)
RISK-001 — Plugin becomes an escape hatch for unsafe behavior
- Mitigation: capability allowlist, policy mediation, default-off, isolation, audit logs, deterministic mode.

RISK-002 — Ecosystem fragmentation (plugins pinned to core versions)
- Mitigation: clear compatibility ranges, stable contracts, deprecation windows, schema registry.

RISK-003 — Performance degradation via heavy plugins
- Mitigation: timeouts/resource limits, benchmark gates, isolation and caching strategies.

RISK-004 — Supply chain attacks through plugins
- Mitigation: signing enforcement, hash pinning, first-party-only profiles, sandboxing.

RISK-005 — Non-deterministic plugins undermine reproducibility
- Mitigation: deterministic mode; heuristic labeling; policy to exclude heuristics from gate decisions.

9) Open questions (OQ-###)
OQ-001 — Isolation strategy for MVP
- In-process with strict guards vs out-of-process from day one.

OQ-002 — WASM feasibility
- Is WASM sandbox required for enterprise trust, or can OS process sandbox suffice?

OQ-003 — Plugin signing authority
- Who signs plugins, and how are keys managed in offline enterprise environments?

OQ-004 — Supported UI extension depth
- Are PLUG-UI plugins allowed to register arbitrary panels, or only contribute data to core panels?

OQ-005 — Policy extension safety
- Should PLUG-POLICY exist at all, or should policy be core-only to prevent semantic drift?

10) Appendix

A) Plugin Manifest (Conceptual Example)
{
  "plugin_id": "oculus.lang.rust",
  "name": "Rust Language Analyzer",
  "plugin_version": "1.0.0",
  "plugin_category": "PLUG-LANG",
  "core_compatibility": {
    "min_core_version": "0.1.0",
    "max_core_version": "0.1.x",
    "required_schema_versions": {
      "kg_schema": "1.0.0",
      "graph_delta": "1.0.0"
    }
  },
  "entrypoint": {
    "type": "binary",
    "path": "bin/oculus-lang-rust"
  },
  "deterministic_claim": true,
  "capabilities": {
    "CAP-KG-READ": true,
    "CAP-KG-WRITE": true,
    "CAP-FS-READ": { "allow": ["**/*.rs", "Cargo.toml"] },
    "CAP-FS-WRITE": { "allow": [] },
    "CAP-NETWORK": false,
    "CAP-PROCESS-EXEC": { "allow": ["rustc", "cargo"] }
  }
}

B) GraphDelta (Conceptual)
- additions:
  - nodes[]
  - edges[]
- removals:
  - node_ids[]
  - edge_ids[]
- metadata:
  - plugin_id, plugin_version, repo_commit, run_id
- rules:
  - no duplicate IDs
  - canonicalization applied by core before commit to KG

C) Stable Exit Codes (Plugin-Related; baseline)
- 20: plugin manifest invalid
- 21: plugin incompatible with core
- 22: plugin capability denied by policy
- 23: plugin execution timeout/resource limit
- 24: plugin signature validation failed
(NOTE: final canonical exit code list must be unified with DOC-06 and DOC-15.)

