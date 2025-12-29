DoC++: User Experience & Command Surface — Oculus (CLI/TUI Spec, Report Contracts, UX Gates)

doc_id: DOC-20

version: v0.1

status: Draft

owner: Product Owner + UX/CLI Architect

audience: Engineering, Product, QA/Verification, Security, SRE/Operations

last_updated_utc: 2025-12-18T00:00:00Z

1) Purpose
Specify the user-facing interface of Oculus in implementation-grade detail:
- CLI command surface (commands, flags, exit codes, output modes),
- TUI interaction model (views, navigation, keybindings, panels),
- report contracts (human + JSON), and
- UX behavior rules that enforce “Correctness-First” and “No Silent Egress”.

2) Scope
2.1 In-Scope
- CLI UX: command names, argument grammar, defaults, error messages, exit codes (baseline), JSON outputs.
- TUI UX: layout, panels, navigation model, keyboard-first bindings, accessibility considerations.
- User workflows: init → index → view → archaeology → blast-radius → verify → gate.
- UX enforcement of policy (egress confirmation, previews, warnings).
- Help system, documentation hooks, and diagnostics UX hooks.

2.2 Out-of-Scope
- Implementation details of KG internals (DOC-08).
- Detailed security policy definitions (DOC-12).
- Operational runbooks (DOC-15) and incident playbooks (DOC-16).

3) Context & Background
Oculus’s interface must introduce “productive friction”:
- refuse unsafe operations,
- require explicit scoping,
- show blast radius and invariants before changes,
- preserve determinism and evidence trails.
The CLI/TUI is therefore not a chatty assistant—it is a cockpit with contracts.

4) Requirements
4.1 Functional Requirements (REQ-F-###)

A. Global CLI Rules
REQ-F-001 — Global Flags
- Oculus SHALL support global flags for all commands:
  - `--repo <path>` (default: current directory)
  - `--config <path>` (default: `oculus.yml`)
  - `--profile <name>` (default: `default`)
  - `--at <commit>` (KG snapshot commit; optional)
  - `--json` (machine-readable output)
  - `--quiet` (suppress non-essential output)
  - `--verbose` (include diagnostic details; never include secrets)
  - `--no-color` (disable ANSI color)

REQ-F-002 — Stable Exit Codes (Baseline)
- Oculus SHALL implement stable exit codes at minimum:
  - 0 success
  - 2 configuration/schema validation error
  - 3 policy block (gate/egress)
  - 4 KG store error / corruption detected
  - 5 connector error (when enabled)
  - 6 verification failed (checks failed)
  - 10 unexpected internal error (bug)
(NOTE: Any additional codes must be added to SSOT and kept consistent with DOC-06/15.)

REQ-F-003 — Deterministic Output Ordering
- All CLI outputs listing multiple items SHALL have stable ordering:
  - primary: risk/score where applicable,
  - tie-breaker: stable lexical by id/symbol_id/path.

REQ-F-004 — JSON Schema Versioning
- Every JSON output MUST include:
  - `schema_version`
  - `repo_commit`
  - `profile`
  - `command`
  - `generated_at_utc`

REQ-F-005 — Help & Examples
- Every command SHALL provide `--help` including:
  - synopsis,
  - options,
  - examples,
  - exit code semantics,
  - privacy notes if the command can trigger egress.

B. Command Surface Specification (Minimum)
REQ-F-010 — `oculus init`
- Behavior:
  - creates `.oculus/` workspace,
  - creates default `oculus.yml` if absent,
  - initializes plugin registry directory (empty),
  - writes initial SSOT pointers if configured.
- Options:
  - `--force` overwrite existing initialization artifacts (must prompt unless `--yes`)
  - `--yes` non-interactive (dangerous actions allowed only if policy permits)

REQ-F-011 — `oculus config`
- Subcommands:
  - `validate`
  - `print` (effective config after merges)
  - `set <key>=<value>` (writes to config; controlled keys may require CR in enterprise profile)
  - `export --redacted`
- Requirements:
  - `validate` returns exit code 2 on failure with pinpointed path and expected type.

REQ-F-012 — `oculus index`
- Modes:
  - `--full`
  - `--incremental`
- Options:
  - `--at <commit>` index at specific commit (detached analysis)
  - `--max-files <n>` safety cap (policy override)
- Output:
  - summary: nodes/edges added/updated, time spent, schema version.

REQ-F-013 — `oculus query`
- Subcommands (minimum):
  - `deps --symbol <symbol_id> [--depth n] [--edge-types <list>]`
  - `rdeps --symbol <symbol_id> [--depth n] [--edge-types <list>]`
  - `hotspots [--window <days>] [--scope <path|module>]`
- Output:
  - deterministic ordered results; JSON includes rationale paths where applicable.

REQ-F-014 — `oculus blast-radius`
- Inputs (one required):
  - `--diff <range>` (e.g., `HEAD~1..HEAD`)
  - `--files <list>`
  - `--symbols <list>`
- Options:
  - `--include-heuristics` (default policy-dependent; default true with confidence)
  - `--max-depth <n>`
- Output:
  - summary + findings list with rationale paths and confidence.
- MUST NOT modify repo; analysis-only.

REQ-F-015 — `oculus archaeology`
- Inputs:
  - `--symbol <symbol_id>` OR `--file <path>`
- Options:
  - `--top <n>` key commits
  - `--window <days>` hotspot window
  - `--export-ctx` create CTX artifact (requires SSOT write permission)
- Output:
  - “facts vs inference” separation; JSON includes labeled inference blocks.

REQ-F-016 — `oculus verify`
- Inputs:
  - `--change <diff|files|symbols>` (same forms as blast radius)
- Options:
  - `--plan-only` (emit plan without executing)
  - `--backend <pbt|spec|all>` (policy constrained)
  - `--iterations <n>` PBT
  - `--seed <s>` fixed seed (optional)
- Output:
  - per-check results + evidence links; exit code 6 on failure.

REQ-F-017 — `oculus gate`
- Inputs:
  - `--change <diff|files|symbols>`
- Options:
  - `--boundary <ci|pre-commit|manual>` (default: manual)
  - `--override` (only if policy allows; must require reason)
  - `--reason "<text>"` required with override
- Output:
  - PASS/WARN/BLOCK; exit code 3 on BLOCK; includes rule IDs and remediation.

REQ-F-018 — `oculus view` (TUI)
- Modes:
  - `--mode architecture` (default)
  - `--mode chronoscope`
  - `--mode invariants`
- Behavior:
  - reads KG snapshot; does not modify repo.
  - may export reports/CTX via explicit user action if SSOT write allowed and confirmed.

REQ-F-019 — `oculus privacy`
- Subcommands:
  - `status` (shows whether connectors/LLM enabled; current egress mode; allowlist status)
  - `preflight --payload <file|stdin> --dest <connector|llm>` (dry-run decision)
- Output:
  - always safe; must never print secrets.

REQ-F-020 — `oculus audit`
- Subcommands:
  - `tail --last <n>`
  - `export --from <date> --to <date> --out <path>`
  - `verify` (tamper-evidence verification if enabled)
- Output:
  - redacted; does not include raw restricted payloads.

REQ-F-021 — `oculus diag`
- Subcommands:
  - `bundle --out <path> [--include-audit] [--include-kg-metadata]`
- Default:
  - excludes source code; includes redacted config and schema versions.

C. TUI Specification
REQ-F-030 — Layout (Minimum)
- TUI SHALL provide a three-region layout:
  - Main Canvas: architecture graph / selected view
  - Side Panel: invariants/spec/policy surface warnings
  - Bottom Panel: chronoscope timeline + status bar

REQ-F-031 — Node Interaction
- Users SHALL be able to:
  - navigate graph nodes (arrow keys / vim keys),
  - open details pane (Enter),
  - jump to file/symbol view,
  - open “blast radius preview” for a selected node.

REQ-F-032 — Keybindings (Baseline)
- `?` help overlay
- `q` quit
- `g` open graph/architecture view
- `c` open chronoscope
- `i` open invariants panel focus
- `/` search (symbol/path)
- `b` blast radius preview
- `v` verify plan preview
- `p` privacy status overlay
- `r` refresh view (reload KG snapshot)

REQ-F-033 — Policy-Driven Visual Alerts
- If a proposed action would violate policy (e.g., egress disallowed, invariant BLOCK risk), TUI SHALL:
  - show a clear blocking banner with rule ID and remediation,
  - refuse action unless override allowed and user provides reason.

REQ-F-034 — Accessibility & Degraded Mode
- On small terminal sizes, TUI SHALL degrade gracefully:
  - collapse side/bottom panels into tabs,
  - never crash; show message “terminal too small” with minimum size requirement.

D. UX Rules for “Productive Friction”
REQ-F-040 — No Implementation Without Scope (UX)
- For any command that would propose changes (future: refactor/move), Oculus SHALL require:
  - explicit scope selection,
  - blast radius preview,
  - verification plan preview,
  prior to applying changes.
(MVP may be analysis-only; this rule is forward-compatible.)

REQ-F-041 — Evidence-First Defaults
- `gate` SHALL, by default, require evidence where policy dictates and present:
  - exact missing artifacts and how to generate them (`verify` command lines).

REQ-F-042 — “Do Not Guess” Presentation
- Archaeology outputs MUST present:
  - Observed facts (sources)
  - Inferences (clearly labeled)
  with no mixing.

E. UX Rules for Privacy
REQ-F-050 — Egress Requires Explicit Enablement
- Any UX path that could send content externally SHALL:
  - require connectors/LLM enabled,
  - pass preflight,
  - write an audit record,
  or be blocked with exit code 3.

REQ-F-051 — Redacted Preview (When Confirmation Required)
- If policy requires confirmation, Oculus SHALL show:
  - redacted preview,
  - payload classification,
  - destination,
  - allowlist match explanation,
  before accepting user confirmation.

4.2 Non-Functional Requirements (REQ-NFR-###; measurable)

REQ-NFR-001 — UX Determinism
- Given same repo commit + config, JSON outputs SHALL be identical (normalized timestamps excluded).

REQ-NFR-002 — Operator Safety
- Dangerous operations (overwrites, cache purges, enabling external calls) SHALL require either:
  - interactive confirmation, OR
  - `--yes` plus policy permission.

REQ-NFR-003 — TUI Responsiveness
- TUI navigation events SHALL render within DOC-05 budgets (baseline ≤ 200ms typical).

REQ-NFR-004 — Documentation Completeness
- `--help` content SHALL be comprehensive and kept in sync with implementation via tests (doc-to-code parity tests).

5) Deliverables
- CLI spec implemented as:
  - command parser definitions,
  - help text fixtures,
  - exit code catalog.
- JSON schemas for:
  - blast radius report,
  - archaeology report,
  - verify report,
  - gate report,
  - audit log record.
- TUI keybindings help overlay spec.
- UX regression tests:
  - command help snapshots,
  - deterministic JSON snapshots,
  - policy block UX tests.

6) Acceptance Criteria & Verification (AC-###; testable)
AC-001 — Command Coverage
- All commands in Section 4.1(B) exist and have `--help`.

AC-002 — Exit Codes Stable
- Commands return the documented exit codes under controlled error scenarios (config invalid, policy blocked, kg corruption, verify fail).

AC-003 — JSON Schema Conformance
- `--json` outputs validate against committed schemas.

AC-004 — Deterministic Ordering
- Running `blast-radius --json` twice on same fixture commit produces identical findings ordering and content (timestamps normalized).

AC-005 — Privacy UX Enforcement
- Attempting any egress-relevant operation when disabled returns exit code 3 with a clear message and rule ID.

AC-006 — TUI Help Overlay
- Pressing `?` shows keybindings and essential commands; TUI does not crash on small terminal sizes and provides a degraded mode message.

7) Governance (SSOT)
7.1 SSOT definition + update rules
- DOC-20 is SSOT for user-facing interfaces (CLI/TUI) and report contract expectations.
- Any breaking change requires CR-### and schema/version updates.

7.2 ADR process
- ADR REQUIRED for:
  - command naming and compatibility strategy changes,
  - TUI framework selection and constraints,
  - any addition of mutation/refactoring capabilities.

7.3 Change control
- CLI/report schema changes are CC-1 under DOC-17 and require:
  - CR-###,
  - snapshot updates,
  - explicit version bumps.

7.4 Roles & responsibilities (RACI if relevant)
- Accountable: Product Owner (UX) + Architect (contract integrity).
- Responsible: CLI/TUI engineering owners implementing contracts.
- Consulted: QA Lead (contract tests), Security Lead (privacy UX), SRE Lead (diagnostics UX), Documentation Owner (SSOT coherence).
- Informed: Delivery Lead and stakeholders.

8) Risks & mitigations (RISK-###)
RISK-001 — CLI bloat confuses users
- Mitigation: keep core commands minimal; subcommands; consistent naming; strong `--help` and examples.

RISK-002 — Too much friction reduces adoption
- Mitigation: profiles (warn-first vs strict); clear remediation; fast plan previews; good defaults.

RISK-003 — UX drift from implementation
- Mitigation: help snapshots, schema validation, contract tests in CI.

RISK-004 — TUI complexity and instability
- Mitigation: minimal MVP panels; degrade gracefully; automated TUI smoke tests; performance budgets.

9) Open questions (OQ-###)
OQ-001 — Mutation/refactoring commands
- Do we ship any code-moving/refactoring actions in v1, or remain analysis-only?

OQ-002 — Minimum supported terminals
- Which terminal emulators and minimum sizes are guaranteed for TUI?

OQ-003 — Exact exit code catalog finalization
- Are additional codes needed for plugin isolation, signature failures, or migration dry-run warnings?

10) Appendix

A) Example CLI Usage Flows (Conceptual)
1) Initialize + index:
- `oculus init`
- `oculus index --full`
2) Investigate:
- `oculus view`
- `oculus archaeology --symbol <id> --top 8`
3) Plan change:
- `oculus blast-radius --diff HEAD~1..HEAD --json`
- `oculus verify --change diff:HEAD~1..HEAD --plan-only`
4) Enforce:
- `oculus verify --change diff:HEAD~1..HEAD`
- `oculus gate --change diff:HEAD~1..HEAD --boundary ci`

B) Minimum JSON Fields (All Reports)
- schema_version
- repo_commit
- profile
- command
- generated_at_utc
- findings[] or checks[] depending on report type
- remediation[] where applicable

