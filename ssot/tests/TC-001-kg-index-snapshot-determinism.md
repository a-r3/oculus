# TC-001 — KG Index Snapshot Determinism

**Status:** Draft  
**Date (UTC):** 2025-12-18T23:50:56Z  
**Phase:** PHASE-1  
**Type:** Integration / Snapshot Test

## Purpose

Verify that the KG indexer produces deterministic, byte-identical output when run multiple times on the same repository state. This testcase validates the core determinism requirement (NFR-001) from [SPEC-001-kg-indexer-mvp-spec](file:///home/oem/Documents/Projects/Docs/Oculus/ssot/specs/SPEC-001-kg-indexer-mvp-spec.md).

## Scope

**In scope:**
- Deterministic KG output (nodes, edges, metadata)
- Stable ID generation
- Canonical JSON formatting
- Idempotent indexing

**Out of scope:**
- Performance benchmarking (separate test)
- Multi-language indexing (Phase 1 MVP is single-language)
- Incremental indexing (not in Phase 1 scope)

## Preconditions

1. Reference repository exists at `./fixtures/reference_repo/`
2. Reference repo contains representative code samples (classes, functions, imports)
3. KG indexer binary is built and available
4. Output directory `artifacts/kg/` exists

## Test Steps

### Step 1: Clean Output Directory

```bash
rm -rf artifacts/kg/
mkdir -p artifacts/kg/
```

**Expected:** Directory is empty and ready for first run

### Step 2: Index Reference Repository (Run 1)

```bash
oculus index ./fixtures/reference_repo/ \
  --output artifacts/kg/run1_kg.json \
  --language python
```

**Expected:**
- Exit code: 0
- Output file created: `artifacts/kg/run1_kg.json`
- No errors in stderr

### Step 3: Compute SHA256 Hash (Run 1)

```bash
sha256sum artifacts/kg/run1_kg.json > artifacts/kg/run1_kg.json.sha256
```

**Expected:** Hash file created with format: `<hash> <space> <filepath>`

### Step 4: Index Reference Repository (Run 2)

```bash
oculus index ./fixtures/reference_repo/ \
  --output artifacts/kg/run2_kg.json \
  --language python
```

**Expected:**
- Exit code: 0
- Output file created: `artifacts/kg/run2_kg.json`
- No errors in stderr

### Step 5: Compute SHA256 Hash (Run 2)

```bash
sha256sum artifacts/kg/run2_kg.json > artifacts/kg/run2_kg.json.sha256
```

**Expected:** Hash file created

### Step 6: Compare Hashes

```bash
diff artifacts/kg/run1_kg.json.sha256 artifacts/kg/run2_kg.json.sha256
```

**Expected:** No diff (hashes are identical)

### Step 7: Byte-Level Comparison

```bash
diff artifacts/kg/run1_kg.json artifacts/kg/run2_kg.json
```

**Expected:** No diff (files are byte-identical)

### Step 8: Canonical JSON Verification

```bash
diff <(jq -S . artifacts/kg/run1_kg.json) artifacts/kg/run1_kg.json
```

**Expected:** No diff (file is already in canonical `jq -S` format)

### Step 9: Validate Against Schema

```bash
./scripts/validate_kg_schema.sh artifacts/kg/run1_kg.json
```

**Expected:**
- Exit code: 0
- All schema constraints validated
- No warnings or errors

### Step 10: Check Invariants

```bash
./scripts/check_kg_invariants.sh artifacts/kg/run1_kg.json
```

**Expected:**
- Exit code: 0
- No duplicate node IDs
- Referential integrity holds (all edge from/to point to existing nodes)
- Line numbers valid (start ≤ end)

## Acceptance Criteria

- [ ] **AC-T001-01:** Both index runs exit with code 0
- [ ] **AC-T001-02:** SHA256 hashes are identical between runs
- [ ] **AC-T001-03:** Byte-level file comparison shows no diff
- [ ] **AC-T001-04:** Output JSON is in canonical `jq -S` format
- [ ] **AC-T001-05:** Schema validation passes
- [ ] **AC-T001-06:** Invariant checks pass (no duplicate IDs, referential integrity)
- [ ] **AC-T001-07:** Nodes array is sorted by ID (lexicographic)
- [ ] **AC-T001-08:** Edges array is sorted by (from, to, type) tuple

## Evidence Artifacts

On successful test execution, the following artifacts MUST be created:

- `artifacts/kg/run1_kg.json` — First run KG output
- `artifacts/kg/run2_kg.json` — Second run KG output
- `artifacts/kg/run1_kg.json.sha256` — First run hash
- `artifacts/kg/run2_kg.json.sha256` — Second run hash
- `artifacts/kg/tc001_test_log.json` — Structured test execution log

**Test log format:**
```json
{
  "testcase_id": "TC-001",
  "run_id": "tc001_<timestamp>",
  "pass": true,
  "duration_ms": 5432,
  "steps": [
    {
      "step_id": "01",
      "description": "Clean output directory",
      "pass": true
    }
  ],
  "evidence": {
    "run1_sha256": "<hash>",
    "run2_sha256": "<hash>",
    "byte_identical": true
  }
}
```

## Failure Modes

| Failure | Diagnostic | Remediation |
|---------|-----------|-------------|
| Hashes differ | Run 1 and Run 2 produce different output | Check for non-deterministic ID generation, timestamp insertion, or unsorted arrays |
| Schema validation fails | KG does not conform to KG-SCHEMA-0.1 | Fix indexer to match schema requirements |
| Invariant violation | Duplicate IDs or broken references | Fix indexer ID generation and edge validation logic |
| Not canonical JSON | File format differs from `jq -S` output | Ensure JSON serialization uses sorted keys and stable formatting |

## Related Artifacts

- **Schema:** [KG-SCHEMA-0.1](file:///home/oem/Documents/Projects/Docs/Oculus/ssot/schemas/KG-SCHEMA-0.1.md)
- **Spec:** [SPEC-001-kg-indexer-mvp-spec](file:///home/oem/Documents/Projects/Docs/Oculus/ssot/specs/SPEC-001-kg-indexer-mvp-spec.md)
- **Phase:** [PHASE1.yaml](file:///home/oem/Documents/Projects/Docs/Oculus/phase_profiles/PHASE1.yaml)
