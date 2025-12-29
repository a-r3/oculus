# Verification Commands — Infrastructure Audit

**run_id**: `infra_audit_20251219_002530`  
**trace_id**: `7f3c9a2e1d8b5604`  
**time_utc**: `2025-12-19T00:25:30Z`

---

## Pre-Remediation State Validation

### 1. Confirm SSOT hash

```bash
sha256sum "docs/oculus/DOC-01 — SSOT Charter (Single Source of Truth Governance).md"
# Expected: fa1653f8d7c0168415571e9e61106e45f9e1229f86f05bdaa0f5a95c1bf1cea7
```

### 2. Verify secret scan currently fails (false positives)

```bash
./scripts/check_no_secrets.sh
# Expected: Exit 1 (false positives on .antigravity/definitions/secret_patterns.txt)
echo "Exit code: $?"
```

### 3. Verify phase_gate_audit has hardcoded gates

```bash
grep -n "# G[0-9]:" scripts/phase_gate_audit.sh
# Expected: Lines 90-123 show hardcoded G0-G4
```

### 4. Verify lib/common.sh does not exist

```bash
test -f scripts/lib/common.sh && echo "EXISTS" || echo "MISSING"
# Expected: MISSING
```

---

## Post-Remediation Verification

### F-001 Fix Verification (Secret scan false positives)

```bash
# Should pass without false positives on pattern files
./scripts/check_no_secrets.sh
echo  "Exit code: $?"
# Expected: Exit 0 (PASS)

# Verify ignore patterns are respected
grep -E "secret_patterns.txt|phase_profiles" .antigravity/definitions/secret_scan_ignore.txt
# Expected: Both patterns present
```

### F-002 Fix Verification (Evidence helpers)

```bash
# Verify common.sh exists and has required functions
test -f scripts/lib/common.sh && echo "OK: common.sh exists"

# Source and test functions
source scripts/lib/common.sh
gen_run_header "test"
echo "RUN_ID: $RUN_ID"
echo "TRACE_ID: $TRACE_ID"
echo "RUN_UTC: $RUN_UTC"
# Expected: All three variables populated with correct format

# Test exit code constants
echo "EXIT_PASS=$EXIT_PASS, EXIT_WARN=$EXIT_WARN, EXIT_BLOCK=$EXIT_BLOCK, EXIT_USAGE=$EXIT_USAGE"
# Expected: 0, 1, 2, 3
```

### F-003 Fix Verification (Profile-driven execution)

```bash
# Verify profile parsing logic exists
grep -n "parse.*yaml\|python.*yaml" scripts/phase_gate_audit.sh
# Expected: YAML parsing code present

# Run entry audit with PHASE1 profile
./scripts/phase_entry.sh "docs/oculus/DOC-01 — SSOT Charter (Single Source of Truth Governance).md" PHASE1

# Verify it executed checks from profile
grep -E "G-PHASE0-BOOTSTRAP-STILL-PASS|G-PHASE1-ENTRY-VERIFY" artifacts/audit/PHASE1/entry_audit.md
# Expected: Both gate IDs present in output

# Verify commands_ran includes profile-driven checks
cat artifacts/audit/PHASE1/entry_commands_ran.md
# Expected: Commands from PHASE1.yaml checks[] executed
```

### F-004 Fix Verification (Profile schema docs)

```bash
# Verify README exists
test -f phase_profiles/README.md && echo "OK: README exists"

# Verify it documents schema
grep -E "Schema|required_files|checks|severity_on_fail|evidence_paths" phase_profiles/README.md
# Expected: All schema elements documented
```

### F-005 Fix Verification (--help support)

```bash
# Test --help on key scripts
./scripts/preflight.sh --help
./scripts/check_no_secrets.sh --help
./scripts/phase_entry.sh --help
# Expected: All show help without errors
```

### F-006 Fix Verification (Exit codes)

```bash
# Test usage error (missing args)
./scripts/phase_entry.sh; echo "Exit: $?"
# Expected: Exit 3 (USAGE)

# Test secret scan pass
./scripts/check_no_secrets.sh; echo "Exit: $?"
# Expected: Exit 0 (PASS) or 2 (BLOCK if secrets found)

# Test determinism check
./scripts/check_determinism_fs.sh; echo "Exit: $?"
# Expected: Exit 0 (PASS) or 1 (WARN if whitespace) or 2 (BLOCK if CRLF)
```

### F-007 Fix Verification (Enhanced README)

```bash
# Verify enhanced sections exist
grep -E "Common Failures|Troubleshooting|workflow|Mermaid|Exit Code" scripts/README.md
# Expected: New sections present
```

### F-008 Fix Verification (Enhanced base.yaml)

```bash
# Verify base.yaml has more than 12 lines
wc -l phase_profiles/base.yaml
# Expected: > 12 lines

# Verify common checks defined
grep -E "common_checks|pre_checks" phase_profiles/base.yaml
# Expected: Common check definitions present
```

---

## Integration Testing

### End-to-End Phase Entry Audit

```bash
# Set SoT path
export SOT_PATH="docs/oculus/DOC-01 — SSOT Charter (Single Source of Truth Governance).md"

# Run preflight
./scripts/preflight.sh "$SOT_PATH"
# Expected: Exit 0 (all checks pass)

# Run Phase 1 entry audit
./scripts/phase_entry.sh "$SOT_PATH" PHASE1
# Expected: Exit 0 or 1 (COMPLIANT or PASS_WITH_WARNINGS)

# Verify artifacts were created
ls -lh artifacts/audit/PHASE1/
# Expected: entry_audit.md, entry_audit.json, entry_commands_ran.md, entry_evidence_manifest.json

# Verify JSON is valid and sorted
python3 -c "import json; data=json.load(open('artifacts/audit/PHASE1/entry_audit.json')); print('Valid JSON')"
# Expected: Valid JSON

jq -S . artifacts/audit/PHASE1/entry_audit.json | diff - artifacts/audit/PHASE1/entry_audit.json
# Expected: No diff (already sorted)
```

### Evidence Manifest Validation

```bash
# Verify evidence manifest structure
python3 <<'PY'
import json
manifest = json.load(open('artifacts/audit/PHASE1/entry_evidence_manifest.json'))
assert 'files' in manifest
assert all('path' in f and 'sha256' in f for f in manifest['files'])
print("OK: Evidence manifest valid")
PY
# Expected: OK: Evidence manifest valid
```

### Determinism Test (Re-run should produce identical artifacts)

```bash
# Capture first run hashes
sha256sum artifacts/audit/PHASE1/entry_audit.json > /tmp/first_run.sha

# Re-run entry audit
./scripts/phase_entry.sh "$SOT_PATH" PHASE1

# Compare hashes (timestamps will differ, but structure should be stable)
# Note: If timestamps are in output, this will differ; focus on JSON structure
python3 <<'PY'
import json
run1 = json.load(open('/tmp/backup_entry_audit.json'))  # Would need to back this up first
run2 = json.load(open('artifacts/audit/PHASE1/entry_audit.json'))
# Compare structure (remove timestamps for comparison)
print("Determinism check would compare normalized structures")
PY
```

---

## Expected "Good" Outputs

### Successful preflight.sh output

```
== Preflight ==
== Tool Preflight ==
OK: required tools present.

== Bootstrap verify ==
== Bootstrap Verification ==
run_id:   bootverify_20251219_002530
trace_id: 7f3c9a2e1d8b5604
...
BOOTSTRAP_VERIFICATION: PASS

== Determinism FS checks ==
== Determinism FS Check ==
OK: determinism filesystem checks passed (CRLF clean).

== Secrets scan ==
== Secret Scan ==
OK: No secret patterns detected.

OK: Preflight completed.
```

### Successful phase entry audit output

```
OK  Wrote artifacts/audit/PHASE1/entry_audit.md
OK  Wrote artifacts/audit/PHASE1/entry_audit.json
OK  Wrote artifacts/audit/PHASE1/entry_commands_ran.md
OK  Wrote artifacts/audit/PHASE1/entry_evidence_manifest.json
```

### Help output example (preflight.sh --help)

```
preflight.sh - Run pre-flight checks before phase work

Usage: ./scripts/preflight.sh <sot_path>

Options:
  --help    Show this help message

Environment:
  SOT_PATH  Path to Single Source of Truth document

Exit Codes:
  0  PASS     - All checks passed
  1  WARN     - Warnings present but non-blocking
  2  BLOCK    - Critical issues, cannot proceed
  3  USAGE    - Usage error (missing arguments)
```

---

## Regression Prevention

### Ensure no hardcoded gates remain

```bash
# After F-003 fix, hardcoded gates should be removed
grep -E "^# G[0-9]:" scripts/phase_gate_audit.sh
# Expected: No matches (or only comments about profile-driven design)
```

### Ensure false positive patterns are excluded

```bash
# Verify pattern files are never scanned
rg "AKIA\[0-9A-Z\]\{16\}" .antigravity/definitions/secret_patterns.txt 2>&1 | grep -v "secret_scan_ignore"
# Expected: No output from excluded files
```

### Verify all scripts have set -euo pipefail

```bash
# Count scripts with strict mode
grep -l "set -euo pipefail" scripts/*.sh | wc -l
# Expected: 37 (all shell scripts)
```

---

## CI Integration Commands

```bash
# Minimal CI check (add to .github/workflows/*.yml or similar)
export SOT_PATH="docs/oculus/DOC-01 — SSOT Charter (Single Source of Truth Governance).md"

# 1. Tool check
./scripts/ensure_tools.sh || exit $?

# 2. Bootstrap verification
./scripts/verify_bootstrap.sh "$SOT_PATH" || exit $?

# 3. Determinism check
./scripts/check_determinism_fs.sh || exit $?

# 4. Secret scan
./scripts/check_no_secrets.sh || exit $?

echo "✓ All CI gates passed"
```
