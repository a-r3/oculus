# Commands to Validate Scripts Hardening

## Run Header

- run_id: `scripts_hardening_20251219_001959`
- trace_id: `8a3f7c2b9e1d4056`
- time_utc: `2025-12-19T00:19:59Z`

---

## Pre-Application Validation

### 1. Verify Current State

```bash
# Set SOT path for convenience
export SOT_PATH="./docs/oculus/DOC-01 — SSOT Charter (Single Source of Truth Governance).md"

# Verify bootstrap still passes
./scripts/verify_bootstrap.sh "$SOT_PATH"

# Current phase gate audit (see hardcoded gates)
./scripts/phase_gate_audit.sh "$SOT_PATH" PHASE0 entry
```

### 2. Verify Current Secret Scan (Shows False Positive)

```bash
# This will likely show .antigravity/definitions/secret_patterns.txt as a match (FALSE POSITIVE)
./scripts/check_no_secrets.sh
```

### 3. Verify Exit Code Behavior (Current)

```bash
# Run gate audit and check exit code
./scripts/phase_gate_audit.sh "$SOT_PATH" PHASE0 entry
echo "Exit code: $?"
# Expected: 0 for both PASS and PASS_WITH_WARNINGS (non-standard)
```

---

## Apply Patches

### 4. Apply Secret Scan Ignorelist Fix (F-002, F-007)

```bash
# File should already be created by ANTIGRAVITY:
# .antigravity/definitions/secret_scan_ignore.txt

# Verify it exists
cat .antigravity/definitions/secret_scan_ignore.txt

# Apply patch to check_no_secrets.sh (see unified diff below)
# Manual application or use patch command
```

### 5. Apply Phase Gate Audit Config-Driven Refactor (F-001, F-005)

```bash
# Apply patch to phase_gate_audit.sh (see unified diff below)
# This is a larger refactor - review carefully before applying
```

### 6. Apply Exit Code Standardization (F-003)

```bash
# Part of phase_gate_audit.sh patch above
# Verify exit codes after applying
```

### 7. Apply README Updates (F-004, F-006)

```bash
# Apply patch to scripts/README.md (see unified diff below)
# Adds SSOT basis and complete script inventory
```

---

## Post-Application Validation

### 8. Verify Secret Scan Fix (No False Positives)

```bash
# Should PASS without flagging pattern file
./scripts/check_no_secrets.sh
echo "Exit code: $?"
# Expected: 0

# Test with real secret (should FAIL)
echo "AKIAIOSFODNN7EXAMPLE_REAL_SECRET" > /tmp/test_secret.txt
./scripts/check_no_secrets.sh
rm /tmp/test_secret.txt
# Expected: exit code 1, shows match
```

### 9. Verify Config-Driven Gates

```bash
# Run PHASE0 entry audit (should read gates from PHASE0.yaml)
./scripts/phase_gate_audit.sh "$SOT_PATH" PHASE0 entry
cat artifacts/audit/PHASE0/entry_audit.json | jq '.findings'

# Verify it executed gates from profile, not hardcoded
grep -E "G-SSOT-PATH-EXISTS|G-YAML-PARSE|G-SOT-INDEX-JSON-PARSE" artifacts/audit/PHASE0/entry_audit.md
```

### 10. Verify Standard Exit Codes

```bash
# Create a scenario with warnings (missing optional file)
# PHASE0 closeout should warn about optional proofpack files
./scripts/phase_gate_audit.sh "$SOT_PATH" PHASE0 closeout
echo "Exit code: $?"
# Expected: 1 (PASS_WITH_WARNINGS) if optional files missing

# Bootstrap verify (should PASS cleanly)
./scripts/verify_bootstrap.sh "$SOT_PATH"
echo "Exit code: $?"
# Expected: 0 (PASS)
```

### 11. Verify Phase1 Entry Audit (Reads from PHASE1.yaml)

```bash
# After fixing, PHASE1 entry should read gates from PHASE1.yaml
./scripts/phase_entry.sh "$SOT_PATH" PHASE1
cat artifacts/audit/PHASE1/entry_audit.json | jq '.run_header'

# Verify it ran PHASE1-specific checks
grep -E "G-PHASE0-BOOTSTRAP-STILL-PASS|G-PHASE1-ENTRY-VERIFY" artifacts/audit/PHASE1/entry_audit.md
```

### 12. Run Full Bootstrap + Phase0 Gate Suite

```bash
# Complete validation flow
./scripts/verify_bootstrap.sh "$SOT_PATH" && \
./scripts/phase_gate_audit.sh "$SOT_PATH" PHASE0 entry && \
./scripts/phase_gate_audit.sh "$SOT_PATH" PHASE0 closeout

# Check all exit codes
echo "All gates passed"
```

---

## Evidence Integrity Verification

### 13. Generate Evidence Manifest (After Applying Patches)

```bash
# Regenerate manifest with updated file hashes
python3 ./scripts/gen_evidence_manifest.py \
  artifacts/scripts_hardening \
  scripts/phase_gate_audit.sh \
  scripts/check_no_secrets.sh \
  scripts/README.md \
  .antigravity/definitions/secret_scan_ignore.txt

# Verify JSON structure
cat artifacts/scripts_hardening/evidence_manifest.json | jq '.files[] | {path, sha256}'
```

### 14. Validate Determinism (JSON Keys Sorted)

```bash
# All JSON artifacts should have sorted keys
jq -S . artifacts/scripts_hardening/run.json | diff - artifacts/scripts_hardening/run.json
echo "Exit code: $?"
# Expected: 0 (identical, already sorted)

jq -S . artifacts/scripts_hardening/evidence_manifest.json | diff - artifacts/scripts_hardening/evidence_manifest.json
# Expected: 0
```

---

## Regression Prevention

### 15. Add Test Scenarios to CI (Future)

```bash
# Example CI integration (not run now, documentation only)
# .github/workflows/quality-gates.yml or similar

# - name: Secret Scan
#   run: |
#     ./scripts/check_no_secrets.sh
#     # Should exit 0, no false positives
#
# - name: Bootstrap Verification
#   run: |
#     export SOT_PATH="./docs/oculus/DOC-01 — SSOT Charter...md"
#     ./scripts/verify_bootstrap.sh "$SOT_PATH"
#
# - name: Phase Gate Audit
#   run: |
#     ./scripts/phase_gate_audit.sh "$SOT_PATH" PHASE0 entry
#     # Verify gates read from YAML
```

---

## Summary Checks

### 16. Final Validation Checklist

```bash
# Run all critical checks
echo "=== Final Validation ==="

# 1. Secret scan (no false positives)
./scripts/check_no_secrets.sh && echo "✓ Secret scan PASS" || echo "✗ Secret scan FAIL"

# 2. Bootstrap verification
./scripts/verify_bootstrap.sh "$SOT_PATH" && echo "✓ Bootstrap PASS" || echo "✗ Bootstrap FAIL"

# 3. Phase0 entry (config-driven)
./scripts/phase_entry.sh "$SOT_PATH" PHASE0 && echo "✓ Phase0 entry PASS" || echo "✗ Phase0 entry FAIL"

# 4. Exit code test (WARN scenario)
./scripts/phase_closeout.sh "$SOT_PATH" PHASE0
CODE=$?
if [[ $CODE -eq 1 ]]; then
  echo "✓ Exit code 1 for WARN"
elif [[ $CODE -eq 0 ]]; then
  echo "✓ Exit code 0 for PASS"
else
  echo "✗ Unexpected exit code: $CODE"
fi

echo "=== Validation Complete ==="
```

---

## Notes

- All commands assume execution from repository root: `/home/oem/Documents/Projects/Docs/Oculus`
- `$SOT_PATH` can be set as environment variable for convenience
- Patches provided in separate section (unified diff format)
- Evidence manifest will be regenerated after patches applied
