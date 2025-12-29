# .antigravity Governance Rules

## Overview

This document defines the governance framework for the Oculus project, establishing the Single Source of Truth (SoT) location, precedence rules, change control triggers, naming conventions, and required artifact structures.

## SoT Location & Precedence

### Single Source of Truth

**Primary SoT Document**: `/home/oem/Documents/Projects/Docs/Oculus/docs/oculus/DOC-01 — SSOT Charter (Single Source of Truth Governance).md`

**SHA256 Hash**: `fa1653f8d7c0168415571e9e61106e45f9e1229f86f05bdaa0f5a95c1bf1cea7`

### Precedence Rules (Conflict Resolution)

When artifacts disagree, apply the following precedence order from highest to lowest:

1. **Approved ADRs (ADR-###)** — architectural decisions and constraints
2. **Approved Requirements (REQ-F/REQ-NFR)** — product/system requirements  
3. **Approved PRD (DOC-04)** — product intent and user outcomes
4. **Approved SOW/Charter (DOC-02)** — contractual scope and deliverables
5. **Code and tests** — implementation evidence, constrained by ADRs/REQs

Any detected conflict SHALL produce a "Delta Note" section in the lower-precedence artifact, referencing the higher-precedence artifact and requiring a Change Request (CR-###).

---

## Change Control Triggers

### ADR REQUIRED when:

- Introducing or changing:
  - Core architecture boundaries
  - Storage engines (e.g., embedded graph DB)
  - Graph schema strategy
  - Verification policy (PBT/formal methods)
  - LLM gateway privacy policy
  - Plugin/extension model

### CR REQUIRED when changing:

- **Public CLI commands/flags**
- **TUI keybindings** (documented as stable)
- **Output formats** (JSON schemas, report formats)
- **Graph schema** (nodes/edges)
- **Evidence retention policy**
- **Privacy policy** for LLM calls or data export behavior
- **Gatekeeper behavior** (blocking thresholds, required checks)
- **Data schemas** (persistence formats)
- **Security posture** (egress/policy/secret scanning defaults)

### Emergency Changes

- Allowed only for security/availability incidents
- MUST be followed by a retroactive CR within 2 business days

---

## Naming Conventions

### Artifact IDs (Stable & Immutable)

| Type | Pattern | Example |
|------|---------|---------|
| Documents | `DOC-XX` | DOC-01 |
| Architecture Decisions | `ADR-###` | ADR-001 |
| Change Requests | `CR-###` | CR-001 |
| Context Notes | `CTX-###` | CTX-001 |
| Requirements (Functional) | `REQ-F-###` | REQ-F-001 |
| Requirements (Non-Functional) | `REQ-NFR-###` | `REQ-NFR-001 |
| Acceptance Criteria | `AC-###` | AC-001 |
| Invariants | `INV-###` | INV-001 |
| Specifications | `SPEC-###` | SPEC-001 |
| Risks | `RISK-###` | RISK-001 |
| Open Questions | `OQ-###` | OQ-001 |
| Runbooks | `RB-###` | RB-001 |

### File Naming Convention

- Documents: `DOC-XX-<slug>.md`
- ADRs: `ADR-###-<slug>.md`
- CRs: `CR-###-<slug>.md`
- CTX: `CTX-###-<slug>.md`
- INV: `INV-###-<slug>.md`
- SPEC: `SPEC-###-<slug>.<ext>`
- Runbooks: `RB-###-<slug>.md`

---

## Required Artifact Directories & Indexes

### SSOT Directory Structure (`/ssot/`)

```
/ssot/
  ├── README.md              # SSOT overview and operating rules
  ├── SSOT_INDEX.md          # Master artifact registry
  ├── docs/                  # DoC++ documents (DOC-XX)
  ├── architecture/          # ADRs
  │   └── ADR_INDEX.md
  ├── change_control/        # CRs
  │   ├── CR_INDEX.md
  │   └── CHANGE-CLASSIFICATION.md
  ├── security/              # Threat model, egress policy, secret scanning
  ├── compliance/            # Control maps
  ├── invariants/            # INV-### files
  ├── specs/                 # SPEC-### files
  ├── context/               # CTX-### institutional memory
  ├── diagrams/              # Authoritative diagrams (Mermaid)
  ├── evidence/              # Verification evidence store
  │   └── <YYYY-MM-DD>/
  │       └── <artifact_id>/
  │           └── <run_id>/
  │               ├── MANIFEST.json
  │               └── CHECKSUMS.txt
  ├── schemas/               # JSON schemas for reports/config
  │   └── SCHEMA_REGISTRY.md
  ├── templates/             # Artifact templates
  ├── ops/                   # Operating model, triage SOP
  ├── runbooks/              # RB-### operational runbooks
  ├── risks/                 # RISK register
  ├── open_questions/        # OQ register
  └── tests/                 # Test inventory
      └── TEST_INDEX.md
```

### Artifacts Directory Structure (`/artifacts/`)

```
/artifacts/
  └── sot/
      ├── sot_index.json    # Deterministic JSON index (sorted keys)
      └── sot_index.md      # Human-readable markdown version
```

### Required Indexes

All indexes MUST be kept up-to-date when new artifacts are created:

1. `/ssot/SSOT_INDEX.md` - Master index of all SSOT artifacts
2. `/ssot/architecture/ADR_INDEX.md` - ADR log
3. `/ssot/change_control/CR_INDEX.md` - CR log
4. `/ssot/schemas/SCHEMA_REGISTRY.md` - Schema versions
5. `/ssot/tests/TEST_INDEX.md` - Test inventory

---

## Standard Header Fields

Every SSOT artifact MUST include:

```yaml
doc_id: <ID>           # or adr_id, cr_id, etc.
version: vX.Y
status: Draft|Review|Approved|Deprecated|Closed
owner: <Role or Name>
audience: <Target readers>
last_updated_utc: <ISO-8601 timestamp>
```

---

## Lifecycle & Update Rules

### Status Semantics

- **Draft**: Working copy; not enforceable for gates
- **Review**: Awaiting approval; not enforceable unless policy explicitly allows
- **Approved**: Enforceable (e.g., INV ACTIVE/BLOCK; policies)
- **Deprecated**: Retained for traceability; not enforced
- **Closed**: (CR) Implemented or rejected; retained

### Updating Approved Artifacts

Requires:
1. A CR-### (unless TRIVIAL metadata correction defined as typo/formatting)
2. Version bump (minor for substantive changes)
3. Changelog section noting what changed and why
4. Reviewer re-approval per RACI

---

## ID Allocation Rules

- IDs SHALL be unique and monotonically increasing per category
- IDs are **immutable**: if a requirement is removed, mark as "Deprecated" and keep ID reserved
- ID allocation SHALL be recorded in the relevant index file to prevent collisions

---

## Versioning

- SSOT documents SHALL include `version` field
- SHALL increment minor version on substantive changes (v0.1 → v0.2)
- Major version bump for breaking changes to public contracts
- Release tags SHALL snapshot SSOT state; evidence for the release SHALL be linked from release notes
