# Phases

**Derived from**: [DOC-13 — Delivery Plan & Roadmap](../docs/oculus/DOC-13%20—%20Delivery%20Plan%20&%20Roadmap%20(Milestones,%20Release%20Gates,%20Packaging).md)

---

## Overview

Oculus development is structured into 7 phases (Phase 0-6) with explicit entry/exit criteria and quality gates. This document defines each phase's scope, allowed actions, and completion requirements.

---

## Phase 0: SSOT + Scaffolding

### Objective
Establish governance control-plane before any product implementation

### Entry Criteria
- None (bootstrap phase)

### Allowed Actions
- Create SSOT directory structure (`/ssot/`)
- Create artifacts directory (`/artifacts/sot/`)
- Create governance directory (`.antigravity/`)
- Generate SSOT indexes and documentation
- Create templates for CR/ADR/CTX/INV/SPEC
- Define policies, gates, and rules

### Deliverables
- `/ssot/SSOT_INDEX.md` with all DOC-XX artifacts listed
- `/artifacts/sot/sot_index.json` (deterministic)
- `.antigravity/rules.md`
- `.antigravity/definitions/` (tool allowlists, finding taxonomy, audit requirements)
- `.antigravity/profiles/base.yaml`
- `docs/OPERATING_RULES.md`
- `docs/SECURITY_POLICY.md`
- `docs/QUALITY_GATES.md`
- `docs/PHASES.md` (this document)
- `docs/ROADMAP.md`
- `docs/TASKS.md`

### Exit Criteria
- G-SSOT-CONFLICT: PASS
- G-DETERMINISM: PASS (for sot_index.json)
- SSOT checks baseline in CI (stub)
- Default no-egress test harness stub exists

### Duration Estimate
1-2 days

---

## Phase 1: KG + Core CLI

### Objective
Build Knowledge Graph indexer and basic query capabilities

### Entry Criteria
- Phase 0 complete (G-SSOT-CONFLICT, G-DETERMINISM PASS)

### Allowed Actions
- Implement KG indexer (code entity extraction)
- Implement KG storage layer
- Implement CLI commands: `init`, `index`, `query`
- Create fixture repos for testing
- Define KG schema v0.1

### Deliverables
- `oculus init` creates workspace and config
- `oculus index` builds KG from local repo (no network)
- `oculus query deps/rdeps` works on fixture
- KG schema documentation in `/ssot/schemas/SCHEMA_REGISTRY.md`
- Golden outputs for fixture repos

### Exit Criteria
- G-DETERMINISM: PASS (KG determinism tests)
- G-SCHEMA: PASS (schema versioning in place)
- Incremental indexing working
- Fixture repo indexed successfully

### Duration Estimate
2-3 weeks

---

## Phase 2: Blast Radius + TUI

### Objective
Implement blast radius computation and TUI visualization

### Entry Criteria
- Phase 1 complete (KG determinism, schema versioning)

### Allowed Actions
- Implement blast radius algorithm
- Define blast radius JSON schema
- Implement TUI basic navigation
- Create snapshot tests for blast radius outputs

### Deliverables
- `oculus blast-radius` command with JSON output
- Blast radius report schema in SCHEMA_REGISTRY
- `oculus view` TUI with architecture panel (stub)
- Snapshot test suite for blast radius reproducibility

### Exit Criteria
- G-DETERMINISM: PASS (blast radius outputs stable)
- G-SCHEMA: PASS (report schema versioned)
- Blast radius reproducible across runs

### Status
✅ **COMPLETE** (2025-12-19)  
Closeout: [artifacts/phase2/closeout_phase2.json](file:///home/oem/Documents/Projects/Docs/Oculus/artifacts/phase2/closeout_phase2.json)  
Verdict: COMPLIANT — All deliverables met, all exit criteria satisfied

### Duration Estimate
2 weeks

---

## Phase 3: Verification (PBT) + Evidence

### Objective
Add Property-Based Testing generation and evidence capture

### Entry Criteria
- Phase 2 complete (determinism, schema discipline)

### Allowed Actions
- Implement invariant registry (INV-###)
- Implement PBT scaffolding generation
- Implement evidence manager
- Create evidence bundle format

### Deliverables
- Invariant registry (`/ssot/invariants/`)
- `oculus verify` command
- PBT generator for MVP language
- Evidence bundles with MANIFEST.json + CHECKSUMS
- Evidence storage under `/ssot/evidence/`

### Exit Criteria
- G-EVIDENCE: PASS (evidence bundles valid)
- G-DETERMINISM: PASS (PBT reproducibility)
- Reproducible PBT failure replay demonstrated
- Evidence metadata completeness verified

### Status
✅ **COMPLETE** (2025-12-19)  
Closeout: [artifacts/phase3/closeout_phase3.json](file:///home/oem/Documents/Projects/Docs/Oculus/artifacts/phase3/closeout_phase3.json)  
Verdict: PASS_WITH_WARNINGS — All deliverables met, all exit criteria satisfied, 1 S2 finding (documentation staleness, resolved)

### Duration Estimate
3 weeks

---

## Phase 4: Gatekeeper + CI Integration

### Objective
Implement gatekeeper policy engine and CI integration

### Entry Criteria
- Phase 3 complete (evidence bundles, PBT working)

### Allowed Actions
- Implement gatekeeper policy engine
- Implement policy profiles
- Create CI integration scripts
- Implement gate reports

### Deliverables
- `oculus gate` command with PASS/WARN/BLOCK verdicts
- Policy profiles system
- Gate reports (JSON + human-readable)
- CI scripts for at least one platform (GitHub Actions or GitLab CI)

### Exit Criteria
- G-EVIDENCE: PASS (gatekeeper requires evidence)
- G-SEC-NO-EGRESS: PASS (default no-egress proven)
- G-CI-READY: PASS (CI integration working)
- Gatekeeper blocks changes missing evidence

### Duration Estimate
2-3 weeks

---

## Phase 5: Optional Integrations + Archaeology Hardening

### Objective
Add software archaeology features and optional connectors

### Entry Criteria
- Phase 4 complete (gatekeeper, no-egress proven)

### Allowed Actions
- Implement archaeology report generation
- Implement CTX note export
- Implement chronoscope (history visualization)
- (Optional) Implement one issue tracker connector
- (Optional) Implement one PR connector

### Deliverables
- `oculus archaeology` command
- CTX-### export to `/ssot/context/`
- Chronoscope panel in TUI
- (Optional) Connector framework with one implementation

### Exit Criteria
- G-DETERMINISM: PASS (archaeology reports stable)
- G-EVIDENCE: PASS (archaeology evidence captured)
- "Do Not Guess" compliance verified (no invented rationale)
- (If connectors added) G-SEC-NO-EGRESS still PASS with connectors disabled by default

### Duration Estimate
2-3 weeks

---

## Phase 6: Hardening + Packaging + Release

### Objective
Production readiness, packaging, security hardening, release preparation

### Entry Criteria
- Phase 5 complete (all core features working, determinism proven)

### Allowed Actions
- Implement packaging pipeline (at least one OS/package manager)
- Implement SBOM generation
- Implement vulnerability scanning
- Create migration docs and runbooks
- Perform comprehensive security audit
- Create release checklist

### Deliverables
- Packaging for at least one OS (Linux or macOS)
- SBOM generation for releases
- Vulnerability scan integration
- Migration documentation
- Release runbooks in `/ssot/runbooks/`
- Release checklist (`.ssot/templates/RELEASE-CHECKLIST.md`)

### Exit Criteria
- **ALL GATES PASS**:
  - G-SSOT-CONFLICT: PASS
  - G-TRACEABILITY: PASS (≥95% coverage)
  - G-SEC-NO-EGRESS: PASS
  - G-SECRETS: PASS
  - G-SCHEMA: PASS
  - G-DETERMINISM: PASS
  - G-EVIDENCE: PASS
  - G-CHANGE-CONTROL: PASS
  - G-CI-READY: PASS
- Release checklist completed
- Security audit passed
- MVP functionality verified end-to-end

### Duration Estimate
3-4 weeks

---

## Phase Progression Rules

### Advancement

- **Cannot skip phases**: Must complete phases sequentially
- **Exit criteria mandatory**: All exit criteria must be met before advancing
- **Gate compliance**: All blocking gates must PASS
- **Evidence required**: Evidence bundles for phase completion

### Regression

- **Backtracking allowed**: Can return to earlier phase if blocking issue discovered
- **Re-verification required**: Must re-pass exit criteria if changes made
- **CR required**: Significant phase scope changes require CR-###

### Phase Closeout

Each phase MUST produce:
- Phase closeout report (`PHASE_X_CLOSEOUT.md`)
- Evidence bundle index
- Updated SSOT artifacts (ADRs, CRs, schemas as applicable)
- Gate run report showing all PASS for required gates

---

## Phase Status Tracking

Current phase status SHALL be maintained in:
- `docs/STATUS.md` (if exists)
- Git tags: `phase-0-complete`, `phase-1-complete`, etc.
- SSOT_INDEX.md header section

---

## Scope Protection

### Non-Goals per Phase

**Phase 0**: No product implementation whatsoever

**Phase 1-2**: No external connectors, no LLM integration

**Phase 3-4**: No formal methods (optional feature for later)

**Phase 5**: No plugin system (deferred to v1)

### Scope Creep Prevention

- Any feature not in phase deliverables requires CR-###
- Scope additions during phase require re-approval of phase plan
- Phase timelines are estimates; quality gates are mandatory
