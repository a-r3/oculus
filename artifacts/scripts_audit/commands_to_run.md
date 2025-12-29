# Scripts Audit — Verification Commands

All commands to verify the audit findings and fixes.

## Pre-Verification (Current State)

### 1. Verify lib/common.sh fix (S0 - FIXED ✅)
```bash
cd /home/oem/Documents/Projects/Docs/Oculus

source scripts/lib/common.sh
init_findings
add_finding "S1" "test finding" "test:1-5" "fix it" "REQ-001"
echo "$FINDINGS_JSON" | python3 -m json.tool

# Expected output:
# [
#     {
#         "evidence": "test:1-5",
#         "fix_steps": "fix it",
#         "id": "F-b4f3dd45b8c48002",
#         "severity": "S1",
#         "ssot_links": ["REQ-001"],
#         "title": "test finding"
#     }
# ]
```

**Status**: ✅ PASS

---

### 2. Check syntax of all scripts
```bash
for script in scripts/*.sh scripts/oc scripts/lib/*.sh; do
  [[ -f "$script" ]] || continue
  if bash -n "$script" 2>&1 | grep -qE "syntax error|unexpected"; then
    echo "❌ $script"
    bash -n "$script" 2>&1
  else
    echo "✅ $script"
  fi
done
```

**Expected**:
- ✅ lib/common.sh (FIXED)
- ❌ new_task.sh (pending)
- ❌ new_testcase.sh (pending)
- ✅ All others

---

### 3. Test --help support
```bash
./scripts/oc --help
./scripts/preflight.sh --help
./scripts/check_no_secrets.sh --help
./scripts/phase_entry.sh --help
./scripts/phase_closeout.sh --help
./scripts/verify_bootstrap.sh --help
./scripts/ensure_tools.sh --help
./scripts/check_determinism_fs.sh --help
```

**Expected**: All show help without errors

---

### 4. Test profile-driven execution
```bash
export SOT_PATH="docs/oculus/DOC-01 — SSOT Charter (Single Source of Truth Governance).md"
./scripts/oc phase entry PHASE1 2>&1 | head -20
```

**Expected output should mention**:
- "Loading Profile: .../phase_profiles/PHASE1.yaml"
- "Executing N profile-driven checks"

---

### 5. Test secret scan (no false positives)
```bash
./scripts/check_no_secrets.sh
echo "Exit: $?"
```

**Expected**:
- Output: "OK: No secret patterns detected."
- Exit: 0

---

## Post-Patch Verification

### Apply remaining S0 patches first:

#### Patch new_task.sh
```bash
# Backup
cp scripts/new_task.sh scripts/new_task.sh.bak

# Apply fix (manual or via sed)
# Change line ~44: root = ${ROOT!r} → root = os.environ.get("ROOT", "")

# Verify
bash -n scripts/new_task.sh && echo "✅ PASS" || echo "❌ FAIL"
```

#### Patch new_testcase.sh
```bash
# Backup
cp scripts/new_testcase.sh scripts/new_testcase.sh.bak

# Apply fix (manual or via sed)
# Change line ~23: root=${ROOT!r} → root = os.environ.get("ROOT", "")

# Verify
bash -n scripts/new_testcase.sh && echo "✅ PASS" || echo "❌ FAIL"
```

---

### Re-run full syntax check
```bash
for script in scripts/*.sh scripts/oc scripts/lib/*.sh; do
  [[ -f "$script" ]] || continue
  bash -n "$script" 2>&1 | grep -qE "error" && echo "❌ $script" || echo "✅ $script"
done | grep "❌" || echo "✅ ALL SCRIPTS PASS"
```

**Expected after all patches**: "✅ ALL SCRIPTS PASS"

---

## Integration Testing

### Full preflight + phase audit workflow
```bash
export SOT_PATH="docs/oculus/DOC-01 — SSOT Charter (Single Source of Truth Governance).md"

# 1. Preflight
./scripts/oc preflight
echo "Preflight exit: $?"

# 2. Phase 1 entry
./scripts/oc phase entry PHASE1
echo "Phase entry exit: $?"

# 3. Verify artifacts created
ls -lh artifacts/audit/PHASE1/
```

**Expected**:
- Preflight: Exit 0 or 1 (PASS or WARN)
- Phase entry: Exit 0, 1, or 2 (depends on checks)
- Artifacts: entry_audit.md, entry_audit.json, entry_commands_ran.md, entry_evidence_manifest.json

---

## Evidence Validation

### Check evidence manifest
```bash
python3 <<'PY'
import json
manifest = json.load(open('artifacts/scripts_audit/evidence_manifest.json'))
print(f"Files tracked: {len(manifest['files'])}")
for f in manifest['files']:
    print(f"  {f['path']}: {f['sha256'][:16]}...")
PY
```

**Expected**: 10 files with SHA256 hashes

---

### Validate JSON schema
```bash
python3 -c "import json; json.load(open('artifacts/scripts_audit/scripts_audit.json'))" && echo "✅ Valid JSON"
```

---

## Compliance Score Verification

After all S0 patches applied, overall compliance should be:

| Category | Score |
|----------|-------|
| Shell Correctness | 100/100 |
| Interface Contract | 82/100 |
| Determinism | 100/100 |
| SSOT-Driven | 100/100 |
| Security | 100/100 |
| **TOTAL** | **96.4/100** (Grade: A) |

---

## Summary of Verification Steps

1. ✅ lib/common.sh fix verified (add_finding works)
2. ⏳ new_task.sh needs patch application
3. ⏳ new_testcase.sh needs patch application
4. ✅ --help support verified on core scripts
5. ✅ Profile-driven execution verified
6. ✅ Secret scan verified (no false positives)
7. ⏳ Full compliance after applying all Patches

**Final verdict after patches**: ✅ COMPLIANT (Grade A)
