# SSOT (Single Source of Truth)

## Purpose

This directory contains the authoritative set of project artifacts that define intent, constraints, decisions, and verification evidence for the Oculus project.

**See**: [DOC-01 — SSOT Charter](../docs/oculus/DOC-01%20—%20SSOT%20Charter%20(Single%20Source%20of%20Truth%20Governance).md)

---

## Directory Structure

```
/ssot/
├── README.md                  # This file
├── SSOT_INDEX.md             # Master artifact registry
├── docs/                      # DoC++ documents (symlink to ../docs/oculus/)
├── architecture/              # Architecture Decision Records (ADR-###)
│   ├── ADR_INDEX.md
│   └── ADR-###-<slug>.md
├── change_control/            # Change Requests (CR-###)
│   ├── CR_INDEX.md
│   ├── CHANGE-CLASSIFICATION.md
│   └── CR-###-<slug>.md
├── security/                  # Threat model, egress policy
│   ├── THREAT-MODEL.md
│   ├── EGRESS-POLICY.md
│   └── SECRET-SCANNING.md
├── compliance/                # Control maps (if applicable)
├── invariants/                # Invariants (INV-###)
│   └── INV-###-<slug>.md
├── specs/                     # Specifications (SPEC-###)
│   └── SPEC-###-<slug>.<ext>
├── context/                   # Institutional memory (CTX-###)
│   └── CTX-###-<slug>.md
├── diagrams/                  # Authoritative diagrams (Mermaid)
│   └── <name>.mmd
├── evidence/                  # Verification evidence store
│   └── <YYYY-MM-DD>/
│       └── <artifact_id>/
│           └── <run_id>/
│               ├── MANIFEST.json
│               └── CHECKSUMS.txt
├── schemas/                   # JSON schemas
│   ├── SCHEMA_REGISTRY.md
│   └── <schema_name>.schema.json
├── templates/                 # Artifact templates
│   ├── CR-template.md
│   ├── ADR-template.md
│   ├── CTX-template.md
│   ├── INV-template.md
│   ├── SPEC-template.md
│   ├── RELEASE-CHECKLIST.md
│   └── INCIDENT-REPORT.md
├── ops/                       # Operating model
│   ├── OPERATING-MODEL.md
│   ├── TRIAGE.md
│   └── DIAGNOSTICS-BUNDLE.md
├── runbooks/                  # Operational runbooks (RB-###)
│   └── RB-###-<slug>.md
├── risks/                     # RISK register (optional)
│   └── RISK-###-<slug>.md
├── open_questions/            # Open questions register (optional)
│   └── OQ-###-<slug>.md
└── tests/                     # Test inventory
    └── TEST_INDEX.md
```

---

## Operating Rules

### Precedence (Conflict Resolution)

When artifacts disagree, apply this precedence order (highest to lowest):

1. **Approved ADRs (ADR-###)** — architectural decisions and constraints
2. **Approved Requirements (REQ-F/REQ-NFR)** — product/system requirements
3. **Approved PRD (DOC-04)** — product intent and user outcomes
4. **Approved SOW/Charter (DOC-02)** — contractual scope and deliverables
5. **Code and tests** — implementation evidence, constrained by ADRs/REQs

Any conflict SHALL produce a "Delta Note" in the lower-precedence artifact.

### Update Rules

- **Draft**: Anyone may propose via PR
- **Review**: Requires designated reviewers per artifact owner
- **Approved**: Requires approval + CI checks passing
- **Modifying Approved**: Requires CR-### + version bump + re-approval

### Required Artifacts

- Every ADR/CR/CTX/INV SHALL have:
  - Unique ID (monotonic)
  - Version (vX.Y)
  - Status (Draft/Review/Approved/Deprecated/Closed)
  - Owner
  - Last updated timestamp (ISO-8601)

---

## Quick Navigation

| I need... | Go to... |
|-----------|----------|
| Architecture decisions | [architecture/ADR_INDEX.md](architecture/ADR_INDEX.md) |
| Change requests | [change_control/CR_INDEX.md](change_control/CR_INDEX.md) |
| All artifacts list | [SSOT_INDEX.md](SSOT_INDEX.md) |
| JSON schemas | [schemas/SCHEMA_REGISTRY.md](schemas/SCHEMA_REGISTRY.md) |
| Templates | [templates/](templates/) |
| Evidence bundles | [evidence/](evidence/) |
| Governance rules | [../.antigravity/rules.md](../.antigravity/rules.md) |

---

## Traceability Requirements

- **Every PR** must reference at least one SSOT artifact (REQ/ADR/CR) unless labeled TRIVIAL
- **Every REQ/ADR/CR** must reference implementing PR(s) and evidence location(s)
- **Verification evidence** stored at `/ssot/evidence/<YYYY-MM-DD>/<artifact_id>/<run_id>/`

---

## CI Enforcement

The following are enforced by CI:

- SSOT lint (header fields, ID format, uniqueness, timestamps)
- Traceability gate (PR ↔ SSOT linkage ≥ 95%)
- Index completeness (all artifacts listed in SSOT_INDEX)
- Evidence validation (manifest + checksums present)

---

## Getting Started

### For New Contributors

1. Read [DOC-01](../docs/oculus/DOC-01%20—%20SSOT%20Charter%20(Single%20Source%20of%20Truth%20Governance).md)
2. Review [SSOT_INDEX.md](SSOT_INDEX.md) to understand existing artifacts
3. Use templates from [templates/](templates/) for new artifacts
4. Follow naming conventions in [../.antigravity/rules.md](../.antigravity/rules.md)

### For Implementers

1. Check [SSOT_INDEX.md](SSOT_INDEX.md) for relevant REQ/ADR
2. Link your PR to at least one SSOT artifact
3. Generate evidence for verification claims
4. Update relevant indexes when adding new artifacts

### For Auditors

1. Start with [SSOT_INDEX.md](SSOT_INDEX.md)
2. Review gate runs in [evidence/](evidence/)
3. Trace decisions: REQ → ADR → CR → PR → Evidence
4. Verify precedence rules are followed
