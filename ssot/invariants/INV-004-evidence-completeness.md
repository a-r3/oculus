# INV-004 — Evidence Completeness

**Status:** Approved  
**Date (UTC):** 2025-12-19T04:24:00Z

## Statement

All evidence bundles SHALL include MANIFEST.json with metadata and checksums for all referenced files.

## Rationale

Evidence completeness enables verification reproducibility, audit trail integrity, and tamper detection. Incomplete evidence makes it impossible to validate correctness claims, reproduce verification runs, or trust audit results. Evidence is the foundation of "productive friction" philosophy.

## Scope

- **Verification runs**: All PBT executions, gate runs, test suites
- **Gate decisions**: PASS/WARN/BLOCK verdicts with evidence
- **Audit artifacts**: Phase entry/closeout, compliance checks
- **Evidence bundles**: Stored under `/ssot/evidence/YYYY-MM-DD/artifact_id/run_id/`

## Enforcement

- **Gate**: G-EVIDENCE (BLOCK verdict on failure)
- **Script**: Evidence bundle validation (checks MANIFEST.json structure)
- **CI**: Required gate before release
- **Template**: MANIFEST.json template enforced

## Evidence

Compliance proven by:
- MANIFEST.json presence in all evidence bundles
- Checksum files (CHECKSUMS.txt or checksums.json)
- Metadata completeness (run_id, timestamp, tool_versions, config_snapshot)
- Checksum validation passing

## Failure Modes

**How it can be violated**:
- Missing MANIFEST.json in evidence bundle
- Incomplete metadata (missing tool_versions, config_snapshot)
- Missing checksums for referenced files
- Checksum mismatch (file modification after manifest generation)
- Evidence bundle outside standard directory structure

**Expected behavior when violated**:
- G-EVIDENCE gate returns BLOCK verdict
- Evidence bundle validation fails
- Cannot claim verification without evidence
- Must regenerate evidence bundle with complete metadata

## Verification Commands

```bash
# Find all evidence bundles and verify MANIFEST.json exists
find ssot/evidence -name "MANIFEST.json" | wc -l
# Expected: >= number of evidence bundles

# Validate MANIFEST.json structure
for manifest in $(find ssot/evidence -name "MANIFEST.json"); do
  jq -e '.artifact_id, .run_id, .timestamp_utc, .outputs' "$manifest" > /dev/null || echo "INCOMPLETE: $manifest"
done
# Expected: No "INCOMPLETE" output

# Verify checksums exist
find ssot/evidence -name "CHECKSUMS.txt" -o -name "checksums.json" | wc -l
# Expected: >= number of evidence bundles

# Validate checksums match
for manifest in $(find ssot/evidence -name "MANIFEST.json"); do
  dir=$(dirname "$manifest")  
  if [ -f "$dir/CHECKSUMS.txt" ]; then
    (cd "$dir" && sha256sum -c CHECKSUMS.txt) || echo "CHECKSUM FAIL: $dir"
  fi
done
# Expected: All checksums valid
```
