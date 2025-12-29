# INV-002 — Determinism

**Status:** Approved  
**Date (UTC):** 2025-12-19T04:24:00Z

## Statement

All stable outputs SHALL be deterministic and reproducible across runs with identical inputs.

## Rationale

Determinism enables snapshot testing, diff-based verification, and trust in correctness. Non-deterministic outputs make it impossible to detect regressions, track changes, or prove correctness. Determinism is a prerequisite for evidence-based verification and audit-readiness.

## Scope

- **JSON artifacts**: Alphabetically sorted keys, stable array ordering
- **Reports**: Consistent section layout, sorted lists
- **Evidence manifests**: Deterministic file order, stable IDs
- **KG outputs**: Stable node/edge ordering
- **Blast radius**: Reproducible traversal order

## Enforcement

- **Gate**: G-DETERMINISM (BLOCK verdict on failure)
- **Script**: `./scripts/check_determinism_fs.sh`
- **Tests**: Snapshot tests for all stable outputs
- **CI**: Required check before merge

## Evidence

Compliance proven by:
- Snapshot test results (no unauthorized drift)
- Determinism FS check logs
- Before/after diffs showing stable ordering
- jq canonical JSON validation

## Failure Modes

**How it can be violated**:
- Unsorted JSON keys
- Non-deterministic array ordering (e.g., using map iteration order)
- Timestamps in filenames
- UUIDs or random IDs in stable outputs
- Non-stable sort algorithms

**Expected behavior when violated**:
- G-DETERMINISM gate returns BLOCK verdict
- Snapshot tests fail with diff
- CI pipeline fails
- Cannot proceed to release without CR-### approval for intentional drift

## Verification Commands

```bash
# Run determinism filesystem check
./scripts/check_determinism_fs.sh
# Expected output: "OK: determinism filesystem checks passed (CRLF clean, no trailing whitespace)."

# Verify JSON canonical formatting
find artifacts/sot -name "*.json" -exec ./scripts/canon_json.sh {} \;
# Expected: No changes (files already canonical)

# Run snapshot tests
go test ./pkg/blast/ -run TestBlastRadiusSnapshot
# Expected: PASS (outputs match golden files)

# Verify stable ordering in evidence manifest
jq -S '.referenced_files | sort_by(.path)' artifacts/audit/PHASE3/entry_evidence_manifest.json > /tmp/sorted.json
diff <(jq -S . artifacts/audit/PHASE3/entry_evidence_manifest.json) /tmp/sorted.json
# Expected: No differences (already sorted)
```
