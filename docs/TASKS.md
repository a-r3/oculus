# Tasks

**Derived from**: SoT analysis and phase breakdowns

---

## Overview

This document provides a deterministic backlog of tasks extracted from the Single Source of Truth, mapped to phases and gates. Tasks are ordered by dependency and phase progression.

---

## Phase 0 Tasks (M0: Foundations)

### TASK-001: Create SSOT Directory Structure

**Brief**: Scaffold `/ssot/` with all required subdirectories per DOC-01 and DOC-18

**Dependencies**: None

**Acceptance Evidence**:
- All 17 subdirectories exist
- `ssot/SSOT_INDEX.md` created
- `ssot/README.md` created

**Phase**: Phase 0

**Gates**: G-SSOT-CONFLICT

---

### TASK-002: Create Artifacts Directory Structure

**Brief**: Scaffold `/artifacts/sot/` for governance artifacts

**Dependencies**: None

**Acceptance Evidence**:
- `artifacts/sot/sot_index.json` exists and is valid JSON
- `artifacts/sot/sot_index.md` exists
- JSON keys are alphabetically sorted

**Phase**: Phase 0

**Gates**: G-DETERMINISM

---

### TASK-003: Create Governance Directory Structure

**Brief**: Scaffold `.antigravity/` with rules, definitions, profiles

**Dependencies**: None

**Acceptance Evidence**:
- `.antigravity/rules.md` exists
- `.antigravity/definitions/` contains 3 YAML files
- `.antigravity/profiles/base.yaml` exists

**Phase**: Phase 0

**Gates**: G-SSOT-CONFLICT

---

### TASK-004: Generate Core Governance Documentation

**Brief**: Create OPERATING_RULES, SECURITY_POLICY, QUALITY_GATES, PHASES, ROADMAP, TASKS

**Dependencies**: TASK-001, TASK-002, TASK-003

**Acceptance Evidence**:
- All 6 docs exist in `docs/`
- All docs reference SoT source documents
- All docs pass markdown linting

**Phase**: Phase 0

**Gates**: G-SSOT-CONFLICT

---

### TASK-005: Create SSOT Templates

**Brief**: Create templates for CR, ADR, CTX, INV, SPEC, RELEASE, INCIDENT

**Dependencies**: TASK-001

**Acceptance Evidence**:
- All 7 templates exist in `ssot/templates/`
- Templates include required header fields
- Templates include example content

**Phase**: Phase 0

**Gates**: None

---

### TASK-006: Create CI Baseline Checks

**Brief**: Stub CI pipeline with SSOT lint and no-egress test

**Dependencies**: TASK-003

**Acceptance Evidence**:
- CI config file exists (.github/workflows or .gitlab-ci.yml)
- SSOT lint check runs
- No-egress test stub runs (placeholder)

**Phase**: Phase 0

**Gates**: G-CI-READY

---

## Phase 1 Tasks (M1: KG MVP)

### TASK-010: Define KG Schema v0.1

**Brief**: Document KG node/edge types in SCHEMA_REGISTRY

**Dependencies**: TASK-001

**Acceptance Evidence**:
- `ssot/schemas/SCHEMA_REGISTRY.md` created
- KG schema v0.1 documented with examples
- Migration strategy defined

**Phase**: Phase 1

**Gates**: G-SCHEMA

---

### TASK-011: Implement KG Storage Layer

**Brief**: Choose and implement embedded graph database

**Dependencies**: None (may require ADR-001)

**Acceptance Evidence**:
- ADR-001 created (storage engine decision)
- Storage layer code exists
- Unit tests pass
- Crash-resilience verified

**Phase**: Phase 1

**Gates**: None

---

### TASK-012: Implement Code Entity Extractor

**Brief**: Parse source files and extract entities for MVP language

**Dependencies**: TASK-011

**Acceptance Evidence**:
- Entity extractor for MVP language functional
- Coverage: modules, files, functions, classes
- Unit tests with fixtures

**Phase**: Phase 1

**Gates**: None

---

### TASK-013: Implement `oculus init`

**Brief**: CLI command to initialize workspace and config

**Dependencies**: None

**Acceptance Evidence**:
- Command functional
- Creates `.oculus/` directory
- Creates `oculus.yml` with defaults
- Exit codes documented

**Phase**: Phase 1

**Gates**: None

---

### TASK-014: Implement `oculus index`

**Brief**: CLI command to build KG from repository

**Dependencies**: TASK-011, TASK-012, TASK-013

**Acceptance Evidence**:
- Command functional
- Builds KG deterministically
- Fixture repo indexed successfully
- Incremental indexing works

**Phase**: Phase 1

**Gates**: G-DETERMINISM

---

### TASK-015: Implement `oculus query`

**Brief**: CLI command for dependency queries (deps/rdeps)

**Dependencies**: TASK-014

**Acceptance Evidence**:
- `oculus query deps <symbol>` works
- `oculus query rdeps <symbol>` works
- JSON output schema defined
- Snapshot tests pass

**Phase**: Phase 1

**Gates**: G-DETERMINISM, G-SCHEMA

---

## Phase 2 Tasks (M2: Blast Radius, M3: TUI)

### TASK-020: Implement Blast Radius Algorithm

**Brief**: Compute transitive dependents for change sets

**Dependencies**: TASK-015

**Acceptance Evidence**:
- Algorithm implemented
- Handles cycles gracefully
- Configurable depth
- Unit tests with fixtures

**Phase**: Phase 2

**Gates**: None

---

### TASK-021: Define Blast Radius Report Schema

**Brief**: JSON schema for blast radius output

**Dependencies**: TASK-010

**Acceptance Evidence**:
- Schema added to SCHEMA_REGISTRY
- Versioned (v0.1)
- Example outputs documented

**Phase**: Phase 2

**Gates**: G-SCHEMA

---

### TASK-022: Implement `oculus blast-radius`

**Brief**: CLI command to compute and report blast radius

**Dependencies**: TASK-020, TASK-021

**Acceptance Evidence**:
- Command functional
- JSON output matches schema
- Snapshot tests pass (deterministic)
- Explainability paths included

**Phase**: Phase 2

**Gates**: G-DETERMINISM

---

### TASK-023: Implement TUI Framework

**Brief**: Basic TUI with keyboard navigation

**Dependencies**: None (may require ADR)

**Acceptance Evidence**:
- TUI library chosen (ADR if needed)
- Basic window/panel system
- Keyboard navigation functional
- Terminal compatibility verified

**Phase**: Phase 2

**Gates**: None

---

### TASK-024: Implement Architecture View Panel

**Brief**: TUI panel showing KG visualization

**Dependencies**: TASK-023, TASK-015

**Acceptance Evidence**:
- Panel displays graph
- Interactive navigation works
- Responsive (< 200ms updates)

**Phase**: Phase 2

**Gates**: None

---

## Phase 3 Tasks (M4: Verification Baseline)

### TASK-030: Create Invariant Registry Structure

**Brief**: Directory structure and index for INV-### files

**Dependencies**: TASK-001

**Acceptance Evidence**:
- ✅ `ssot/invariants/` created with 5 invariants + INV_INDEX.md
- ✅ INV template exists in ssot/templates/
- ✅ INV-001 through INV-005 documented, all Approved (2025-12-19T04:24:00Z)
- **Evidence**: [INV_INDEX.md](file:///home/oem/Documents/Projects/Docs/Oculus/ssot/invariants/INV_INDEX.md), [Phase 3 Closeout](file:///home/oem/Documents/Projects/Docs/Oculus/artifacts/phase3/closeout_phase3.md)

**Phase**: Phase 3

**Gates**: None

**Status**: ✅ COMPLETE (2025-12-19)

---

### TASK-031: Implement PBT Scaffolding Generator

**Brief**: Generate PBT templates for MVP language

**Dependencies**: TASK-030

**Acceptance Evidence**:
- ✅ Generator creates valid PBT code (pkg/pbt/generator/scaffold.go)
- ✅ Generators/strategies included (generators.go)
- ✅ Property templates included (templates.go)
- ✅ CLI integration working: `oculus pbt scaffold --package <pkg> --function <func>`
- **Evidence**: [pbt_scaffold.go](file:///home/oem/Documents/Projects/Docs/Oculus/pkg/cli/pbt_scaffold.go), [generator/](file:///home/oem/Documents/Projects/Docs/Oculus/pkg/pbt/generator), [Phase 3 Closeout](file:///home/oem/Documents/Projects/Docs/Oculus/artifacts/phase3/closeout_phase3.md)

**Phase**: Phase 3

**Gates**: None

**Status**: ✅ COMPLETE (2025-12-19)

---

### TASK-032: Implement PBT Execution Engine

**Brief**: Run PBT suites with configurable parameters

**Dependencies**: TASK-031

**Acceptance Evidence**:
- ✅ PBT execution working (pkg/pbt/executor/runner.go)
- ✅ Seed control functional (--seed flag, executor/seed.go)
- ✅ Failure replay infrastructure implemented (seed save/load)
- ✅ Evidence capture working (executor/evidence.go with MANIFEST.json + CHECKSUMS.txt)
- ✅ CLI integration: `oculus pbt run --seed <seed> --max-count <n>`
- **Evidence**: [pbt_run.go](file:///home/oem/Documents/Projects/Docs/Oculus/pkg/cli/pbt_run.go), [executor/](file:///home/oem/Documents/Projects/Docs/Oculus/pkg/pbt/executor), [Phase 3 Closeout](file:///home/oem/Documents/Projects/Docs/Oculus/artifacts/phase3/closeout_phase3.md)

**Phase**: Phase 3

**Gates**: G-DETERMINISM

**Status**: ✅ COMPLETE (2025-12-19)

---

### TASK-033: Implement Evidence Manager

**Brief**: Create evidence bundles with MANIFEST and checksums

**Dependencies**: TASK-001

**Acceptance Evidence**:
- ✅ Evidence bundle infrastructure implemented (pkg/pbt/executor/evidence.go)
- ✅ MANIFEST.json includes all required fields (artifact_id, run_id, timestamp_utc, outputs, checksums)
- ✅ CHECKSUMS.txt generation functional
- ✅ Metadata completeness verified (EvidenceBundle struct with Manifest)
- ✅ Evidence storage structure defined (configurable --evidence-dir)
- **Evidence**: [evidence.go](file:///home/oem/Documents/Projects/Docs/Oculus/pkg/pbt/executor/evidence.go), [Phase 3 Closeout](file:///home/oem/Documents/Projects/Docs/Oculus/artifacts/phase3/closeout_phase3.md)

**Phase**: Phase 3

**Gates**: G-EVIDENCE

**Status**: ✅ COMPLETE (2025-12-19)

---

### TASK-034: Implement `oculus verify`

**Brief**: CLI command to run verification suite

**Dependencies**: TASK-032, TASK-033

**Acceptance Evidence**:
- Command functional
- Runs PBT suites
- Generates evidence bundles
- Reports results (JSON + human-readable)

**Phase**: Phase 3

**Gates**: G-EVIDENCE, G-DETERMINISM

---

## Phase 4 Tasks (M5: Gatekeeper)

### TASK-040: Implement Policy Engine

**Brief**: Load and evaluate policy profiles

**Dependencies**: TASK-003

**Acceptance Evidence**:
- Reads policy profiles from config
- Evaluates rules against change sets
- Returns PASS/WARN/BLOCK verdicts

**Phase**: Phase 4

**Gates**: None

**Status**: ✅ COMPLETE (2025-12-29)

---

### TASK-041: Implement Gate Report Generator

**Brief**: Generate structured gate reports

**Dependencies**: TASK-040

**Acceptance Evidence**:
- Reports include gate verdicts
- Remediation steps included
- Evidence paths linked
- JSON schema defined

**Phase**: Phase 4

**Gates**: G-SCHEMA

---

### TASK-042: Implement `oculus gate`

**Brief**: CLI command for gatekeeper execution

**Dependencies**: TASK-040, TASK-041, TASK-033

**Acceptance Evidence**:
- Command functional
- Runs all enabled gates
- Generates gate report
- Exit code reflects verdict

**Phase**: Phase 4

**Gates**: G-EVIDENCE

---

### TASK-043: Create CI Integration Scripts

**Brief**: Scripts to run Oculus gates in CI

**Dependencies**: TASK-042

**Acceptance Evidence**:
- CI script for at least one platform (GitHub Actions or GitLab CI)
- Runs `oculus gate`
- Fails pipeline on BLOCK verdict
- Uploads evidence artifacts

**Phase**: Phase 4

**Gates**: G-CI-READY

---

### TASK-044: Implement No-Egress Validation Test

**Brief**: Automated test proving zero network egress in default mode

**Dependencies**: TASK-013

**Acceptance Evidence**:
- Test captures network traffic
- Asserts zero outbound packets
- Runs in CI
- Test evidence stored

**Phase**: Phase 4

**Gates**: G-SEC-NO-EGRESS

**Status**: ✅ COMPLETE (2025-12-29)

---

## Phase 5 Tasks (M6/M7: Archaeology + Optional Integrations)

### TASK-050: Implement Archaeology Report Generator

**Brief**: Generate "why" reports for code entities

**Dependencies**: TASK-014

**Acceptance Evidence**:
- Analyzes commit history
- Identifies significant commits
- Generates archaeology report
- Deterministic output

**Phase**: Phase 5

**Gates**: G-DETERMINISM

---

### TASK-051: Implement CTX Note Export

**Brief**: Export archaeology to SSOT as CTX-###

**Dependencies**: TASK-050

**Acceptance Evidence**:
- Creates CTX files in `/ssot/context/`
- Links to commits/PRs/issues
- Follows CTX template
- No invented rationale ("Do Not Guess")

**Phase**: Phase 5

**Gates**: G-EVIDENCE

---

### TASK-052: Implement `oculus archaeology`

**Brief**: CLI command for archaeology reports

**Dependencies**: TASK-050, TASK-051

**Acceptance Evidence**:
- Command functional
- Generates report
- Exports CTX notes
- Evidence captured

**Phase**: Phase 5

**Gates**: G-DETERMINISM, G-EVIDENCE

---

## Phase 6 Tasks (M8: Release Hardening)

### TASK-060: Implement Packaging Pipeline

**Brief**: Create release artifacts for at least one OS

**Dependencies**: All previous phases

**Acceptance Evidence**:
- Binary/package built
- Checksums generated
- Packaging works for Linux or macOS
- Installation instructions documented

**Phase**: Phase 6

**Gates**: None

---

### TASK-061: Implement SBOM Generation

**Brief**: Generate Software Bill of Materials for releases

**Dependencies**: None

**Acceptance Evidence**:
- SBOM generated in SPDX or CycloneDX format
- Includes all dependencies
- Attached to release artifacts

**Phase**: Phase 6

**Gates**: None

---

### TASK-062: Implement Vulnerability Scanning

**Brief**: CI gate for dependency vulnerabilities

**Dependencies**: TASK-061

**Acceptance Evidence**:
- Vulnerability scan runs in CI
- Blocks on critical CVEs
- Scan results stored as evidence

**Phase**: Phase 6

**Gates**: G-SECRETS (extended)

---

### TASK-063: Create Migration Documentation

**Brief**: Document upgrade and migration procedures

**Dependencies**: All schemas defined

**Acceptance Evidence**:
- Migration docs in `/ssot/ops/`
- Covers KG schema migrations
- Covers config schema migrations
- Rollback procedures documented

**Phase**: Phase 6

**Gates**: None

---

### TASK-064: Create Release Runbooks

**Brief**: Operational runbooks for releases

**Dependencies**: TASK-060

**Acceptance Evidence**:
- Runbooks in `/ssot/runbooks/`
- Covers release process
- Covers incident response
- Covers backup/restore

**Phase**: Phase 6

**Gates**: None

---

### TASK-065: Execute Release Gate Checklist

**Brief**: Final verification before MVP release

**Dependencies**: ALL previous tasks

**Acceptance Evidence**:
- All 9 gates PASS
- Release checklist completed
- Evidence bundles archived
- SSOT updated with release

notes

**Phase**: Phase 6

**Gates**: ALL

---

## Task Dependencies Graph

```
PHASE 0:
001 → 002 → 003 → 004
001 → 005
003 → 006

PHASE 1:
001 → 010
011 → 012 → 014 → 015
013 → 014

PHASE 2:
015 → 020 → 022
010 → 021 → 022
023 → 024

PHASE 3:
001 → 030 → 031 → 032
001 → 033
032,033 → 034

PHASE 4:
003 → 040 → 041
040,041,033 → 042 → 043
013 → 044

PHASE 5:
014 → 050 → 051
050,051 → 052

PHASE 6:
ALL → 060 → 061 → 062
ALL → 063
060 → 064
ALL → 065
```

| Task ID | Title | Phase | Priority | Owner | Link |
|---|---|---|---|---|---|
