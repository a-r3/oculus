# Quality Gates

**Derived from**: [DOC-14 — Operating Model](../docs/oculus/DOC-14%20—%20Operating%20Model%20(Org,%20Workflow,%20Quality%20Gates).md)

---

## Gate System Overview

Quality gates are automated and manual checks that must PASS before progressing to next phase or releasing. Each gate produces a verdict: **PASS**, **WARN**, or **BLOCK**.

---

## Gate Table

| Gate ID | Description | Verdict | Evidence Required |
|---------|-------------|---------|-------------------|
| **G-SSOT-CONFLICT** | SoT contradictions detected | BLOCK | Conflict report with artifact paths and precedence violations |
| **G-TRACEABILITY** | REQ/ADR/CR linkage missing | BLOCK | PR-to-SSOT linkage validation report showing ≥95% coverage |
| **G-SEC-NO-EGRESS** | No-egress default proven | BLOCK | Network capture showing zero outbound requests in default mode |
| **G-SECRETS** | No secret leakage detected | BLOCK | Secret scan report showing no matches across all artifacts |
| **G-SCHEMA** | Schema/versioning discipline maintained | BLOCK | Schema version validation report, migration tests passing |
| **G-DETERMINISM** | Determinism maintained for stable outputs/contracts | BLOCK | Snapshot test results showing no unauthorized drift |
| **G-EVIDENCE** | Evidence manifest/checksums present for verification claims | BLOCK | Evidence bundle validation report for all gated features |
| **G-CHANGE-CONTROL** | CR/ADR required where applicable | BLOCK | Change classification report showing CR/ADR coverage for governed changes |
| **G-CI-READY** | CI checks passing | WARN | CI pipeline results (lint, build, unit tests) |

---

## Required Evidence Artifacts

### Per-Gate Evidence

#### G-SSOT-CONFLICT

- **Artifact**: `ssot_conflict_report.json`
- **Contents**:
  - List of conflicting artifacts (path, ID, conflicting claim)
  - Precedence analysis (which artifact should win)
  - Resolution recommendations

#### G-TRACEABILITY

- **Artifact**: `traceability_matrix.csv`
- **Contents**:
  - PR ID | SSOT Artifact ID | Evidence Path | Status
  - Coverage percentage calculation
  - List of non-TRIVIAL PRs without SSOT links

#### G-SEC-NO-EGRESS

- **Artifact**: `no_egress_proof.json`
- **Contents**:
  - Network capture log (tcpdump/wireshark)  
  - Assertion: zero outbound packets
  - Test configuration snapshot

#### G-SECRETS

- **Artifact**: `secret_scan.json`
- **Contents**:
  - Scanner version and rule set version
  - Files scanned count
  - Matches found (if any, gate BLOCKS)
  - Scan timestamp

#### G-SCHEMA

- **Artifact**: `schema_validation.json`
- **Contents**:
  - Schema registry snapshot
  - Version validation results per schema
  - Migration test results (up/down)
  - Backward compatibility check results

#### G-DETERMINISM

- **Artifact**: `snapshot_test.json`
- **Contents**:
  - Snapshot test pass/fail per output type
  - Diff report for any drift
  - CR references for approved drift

#### G-EVIDENCE

- **Artifact**: `evidence_bundle_validation.json`
- **Contents**:
  - Bundle paths audited
  - MANIFEST.json completeness check
  - Checksum verification results
  - Missing metadata flagged

#### G-CHANGE-CONTROL

- **Artifact**: `change_classification.json`
- **Contents**:
  - Changes list with classification (TRIVIAL vs governed)
  - CR/ADR references for governed changes
  - Missing CR/ADR flagged

---

## Minimum Gate Set

**Phase 0 (Bootstrap)**: G-SSOT-CONFLICT, G-DETERMINISM

**Phase 1-3 (Development)**: All gates in WARN mode, G-SECRETS in BLOCK mode

**Phase 4+ (Hardening)**: All gates in BLOCK mode

**Release**: ALL gates MUST PASS (no BLOCK verdicts allowed)

---

## CI Integration

### Pre-Commit Hooks (Optional)

- G-SECRETS (local secret scan)
- G-DETERMINISM (local snapshot check)

### PR Checks (Required)

- G-SSOT-CONFLICT
- G-TRACEABILITY
- G-SECRETS
- G-CI-READY

### Release Checks (Required)

ALL gates MUST PASS:
- G-SSOT-CONFLICT
- G-TRACEABILITY
- G-SEC-NO-EGRESS
- G-SECRETS
- G-SCHEMA
- G-DETERMINISM
- G-EVIDENCE
- G-CHANGE-CONTROL
- G-CI-READY

---

## Gate Execution

### Automated Gates

Can run in CI automatically:
- G-SECRETS (secret scanner)
- G-DETERMINISM (snapshot tests)
- G-SCHEMA (schema validation)
- G-CI-READY (lint/build/test)

### Manual/Assisted Gates

Require human review or approval:
- G-SSOT-CONFLICT (conflict resolution)
- G-TRACEABILITY (audit coverage)
- G-CHANGE-CONTROL (CR/ADR review)

### Semi-Automated Gates

Automated check + manual sign-off:
- G-SEC-NO-EGRESS (automated test + security review)
- G-EVIDENCE (automated validation + QA review)

---

## Gate Overrides

### Override Policy

- **Allowed**: Only with explicit justification + audit trail
- **Who can override**: Per RACI (typically Security Lead or Tech Lead)
- **Required**: CR-### documenting override reason and remediation plan
- **Logged**: Audit entry with user identity, timestamp, gate ID, reason

### Override Process

1. Gate returns BLOCK verdict
2. Reviewer assesses: Is override justified?
3. If yes: Create CR-### with override justification
4. Approve CR with required sign-offs
5. Record override in audit log
6. Apply override flag to gate run
7. Proceed (with warning in evidence)

---

## Gate Reporting

### Standard Gate Report Format

```json
{
  "gate_run_id": "<stable-id>",
  "timestamp_utc": "<ISO-8601>",
  "repo_commit": "<git-sha>",
  "gates": [
    {
      "gate_id": "G-SSOT-CONFLICT",
      "verdict": "PASS|WARN|BLOCK",
      "message": "No conflicts detected",
      "evidence_path": "/ssot/evidence/.../ssot_conflict_report.json",
      "checks": [
        {
          "check_id": "precedence_validation",
          "status": "PASS",
          "details": "All artifacts adhere to precedence rules"
        }
      ]
    }
  ],
  "overall_verdict": "PASS|WARN|BLOCK",
  "blockers": []
}
```

### Gate Summary

For phase closeout/release:

```
GATE SUMMARY
============
Total Gates: 9
PASS: 8
WARN: 1 (G-CI-READY: flaky test in non-critical module)
BLOCK: 0

Overall Verdict: PASS (with warnings)
Blockers: None
```

---

## Evidence Storage per Gate

Gate evidence MUST be stored under:

```
/ssot/evidence/<YYYY-MM-DD>/<gate_run_id>/
  ├── MANIFEST.json
  ├── CHECKSUMS.txt
  ├── GATE_REPORT.json
  ├── G-SSOT-CONFLICT/
  │   └── ssot_conflict_report.json
  ├── G-TRACEABILITY/
  │   └── traceability_matrix.csv
  ├── G-SEC-NO-EGRESS/
  │   └── no_egress_proof.json
  └── ...
```

---

## Gate Evolution

### Adding New Gates

Requires:
- ADR-### for gate definition and rationale
- CR-### for CI integration
- Template for evidence format
- Documentation in this file
- Test suite for gate logic

### Modifying Existing Gates

Requires:
- CR-### with impact analysis
- Security review if security gate
- QA review if evidence gate
- Update to gate documentation
- Version bump if evidence schema changes

### Deprecating Gates

Requires:
- CR-### with deprecation plan
- Replacement gate (if applicable)
- Migration period (WARN → removed)
- Archive gate definition for traceability
