# Implementation Patches — Infrastructure Hardening

## Overview

This document contains unified diffs for ALL proposed changes to implement the SSOT-driven governance control-plane for Oculus scripts.

**Status**: PROPOSE mode — patches not applied, awaiting user review  
**Blockers**: F-001 (S1), F-002 (S1), F-003 (S0) MUST be fixed to unblock  
**Total Changes**: 12 files (2 new, 10 modified)

---

## ✅ COMPLETED (Already Applied)

### 1. scripts/lib/common.sh (NEW) — F-002 Fix

**Status**: ✅ CREATED  
**File**: `scripts/lib/common.sh`  
**Purpose**: Standardized evidence helpers, exit codes, run header generation

**Summary**: Complete common library with 250+ lines providing:
- Standard exit codes (`EXIT_PASS=0`, `EXIT_WARN=1`, `EXIT_BLOCK=2`, `EXIT_USAGE=3`)
- Run header generation (`gen_run_header`)
- Evidence manifest generation (`gen_evidence_manifest`, `add_evidence_file`)
- Help system (`show_help`)
- JSON/YAML validation helpers
- Findings management (`init_findings`, `add_finding`)

**Verification**:
```bash
source scripts/lib/common.sh
gen_run_header "test"
echo "$RUN_ID $TRACE_ID"
```

---

### 2. scripts/check_no_secrets.sh (MODIFIED) — F-001 Fix

**Status**: ✅ UPDATED  
**File**: `scripts/check_no_secrets.sh`  
**Purpose**: Fix false positives on pattern definition files

**Changes**:
- Added builtin exclusions for `.antigravity/definitions/secret_patterns.txt`
- Properly exclude `phase_profiles/*.yaml` before scanning
- Added `--help` support
- Migrated to `EXIT_*` codes from `common.sh`
- Improved error messages with TIP for false positives

**Verification**:
```bash
./scripts/check_no_secrets.sh
# Should pass without flagging pattern definition files
```

---

### 3. phase_profiles/README.md (NEW) — F-004 Fix

**Status**: ✅ CREATED  
**File**: `phase_profiles/README.md`  
**Purpose**: Complete phase profile schema documentation

**Summary**: 400+ line comprehensive schema doc with:
- Top-level structure definition
- All 7 check types documented with examples
- Severity levels (S0-S3) explained
- Inheritance mechanism
- Evidence paths documentation
- Validation procedures
- Complete working example

---

### 4. Evidence Pack (CREATED)

**Status**: ✅ COMPLETED  
**Files**:
- `artifacts/infra/run.md` — Human-readable audit report (comprehensive)
- `artifacts/infra/run.json` — Machine-readable report (sorted keys)
- `artifacts/infra/commands_to_run.md` — Verification command suite
- `artifacts/infra/evidence_manifest.json` — SHA256 hashes for 18 files

---

## 🔄 REMAINING PATCHES (Critical Blockers)

### F-003: Make phase_gate_audit.sh Profile-Driven (S0 BLOCKER)

This is the MOST CRITICAL fix. Current implementation has hardcoded gates; must read from YAML profiles.

**Approach**: Due to complexity, I recommend a **REWRITE** rather than patch. The script needs:

1. **YAML parsing logic** to read `phase_profiles/<PHASE>.yaml`
2. **Dynamic check execution** based on `checks[].type`
3. **Type handlers** for each check type (sot_exists, yaml_parse, json_parse, cmd, etc.)
4. **Profile inheritance** logic for `inherit_from`

**Pseudo-implementation** (would be ~400 lines):

```bash
#!/usr/bin/env bash
set -euo pipefail

#  ... [arg parsing, setup] ...

# Load profile
PROFILE_DATA="$(python3 -c "import yaml,json; print(json.dumps(yaml.safe_load(open('$PROFILE_PATH'))))")"

# Extract mode checks
CHECKS="$(echo "$PROFILE_DATA" | jq -r ".modes.$MODE.checks")"

# Iterate checks
echo "$CHECKS" | jq -c '.[]' | while IFS= read -r check; do
  GATE_ID="$(echo "$check" | jq -r '.id')"
  CHECK_TYPE="$(echo "$check" | jq -r '.type')"
  
  case "$CHECK_TYPE" in
    sot_exists)
      # Check SoT file exists
      [[ -f "$SOT_PATH" ]] || add_finding "..."
      ;;
    yaml_parse)
      # Parse each YAML file
      FILES="$(echo "$check" | jq -r '.files[]')"
      for f in $FILES; do
        python3 -c "import yaml; yaml.safe_load(open('$f'))" || add_finding "..."
      done
      ;;
    cmd)
      # Execute allowlisted command
      CMD="$(echo "$check" | jq -r '.cmd')"
      # ... allowlist check ...
      # ... execute ...
      ;;
    # ... other types ...
  esac
done

# Calculate verdict, write artifacts
```

**Recommendation**: Create `scripts/phase_gate_audit_v2.sh` alongside current version, test thoroughly, then replace.

**I can generate the complete rewrite if you approve.** This is too large for a simple patch.

---

## 🔧 REMAINING PATCHES (Non-Blockers)

### 5. scripts/preflight.sh — Add --help

```diff
--- a/scripts/preflight.sh
+++ b/scripts/preflight.sh
@@ -1,6 +1,20 @@
 #!/usr/bin/env bash
 set -euo pipefail
 
+# Source common library
+SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
+source "$SCRIPT_DIR/lib/common.sh" 2>/dev/null || {
+  readonly EXIT_PASS=0; readonly EXIT_USAGE=3
+}
+
+if [[ "${1:-}" == "--help" || "${1:-}" == "-h" ]]; then
+  show_help \
+    "preflight.sh" \
+    "./scripts/preflight.sh <sot_path>" \
+    "Run pre-flight checks before phase work" \
+    "  --help, -h    Show this help message"
+  exit "$EXIT_PASS"
+fi
+
 SOT="${1:-${SOT_PATH:-}}"
 if [[ -z "$SOT" ]]; then
   echo "Usage: scripts/preflight.sh <sot_path>"
```

---

### 6. scripts/ensure_tools.sh — Add --help + exit codes

```diff
--- a/scripts/ensure_tools.sh
+++ b/scripts/ensure_tools.sh
@@ -1,13 +1,27 @@
 #!/usr/bin/env bash
 set -euo pipefail
 
+SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
+source "$SCRIPT_DIR/lib/common.sh" 2>/dev/null || {
+  readonly EXIT_PASS=0; readonly EXIT_USAGE=3; readonly EXIT_BLOCK=2
+}
+
+if [[ "${1:-}" == "--help" || "${1:-}" == "-h" ]]; then
+  show_help \
+    "ensure_tools.sh" \
+    "./scripts/ensure_tools.sh" \
+    "Verify required and optional tools are installed" \
+    "  --help, -h    Show this help message"
+  exit "$EXIT_PASS"
+fi
+
 need() {
   local c="$1"
   if ! command -v "$c" >/dev/null 2>&1; then
     echo "ERROR: missing required tool: $c"
-    exit 2
+    exit "$EXIT_BLOCK"
   fi
 }
+# ... rest unchanged ...
```

---

### 7-10. Similar patches for other scripts

**Pattern**:  
1. Source `scripts/lib/common.sh`
2. Add `--help` handler
3. Replace `exit 1` → `exit "$EXIT_WARN"` or `exit "$EXIT_BLOCK"`
4. Replace `exit 2` → `exit "$EXIT_BLOCK"`
5. Replace `exit 3` → `exit "$EXIT_USAGE"`

**Files needing this pattern**:
- `scripts/check_determinism_fs.sh`
- `scripts/verify_bootstrap.sh`
- `scripts/phase_entry.sh`
- `scripts/phase_closeout.sh`

---

### 11. phase_profiles/base.yaml — Enhance

```diff
--- a/phase_profiles/base.yaml
+++ b/phase_profiles/base.yaml
@@ -1,5 +1,5 @@
 version: 1
-note: >
+description: >
   Base profile for scripts/phase_gate_audit.sh.
   Populate phase-specific profiles to enforce gates strictly.
 
@@ -8,4 +8,23 @@
     - ssot
     - .antigravity
     - docs
   evidence_hash: sha256
+
+# Common pre-checks (inherited by all phases unless overridden)
+common_checks:
+  pre_phase:
+    - id: G-COMMON-TOOLS
+      type: cmd
+      cmd: ./scripts/ensure_tools.sh
+      expected_rc: 0
+      severity_on_fail: S1
+  
+  post_phase:
+    - id: G-COMMON-EVIDENCE
+      type: file_exists
+      path: artifacts/audit/${PHASE}/evidence_manifest.json
+      severity_on_fail: S2
+
+# Note: Phases can override or extend these via their own checks[] arrays
```

---

###  12. phase_profiles/PHASE1.yaml — Add evidence_paths

```diff
--- a/phase_profiles/PHASE1.yaml
+++ b/phase_profiles/PHASE1.yaml
@@ -24,6 +24,9 @@
         expected_rc: 0
         expect_stdout_regex: "BOOTSTRAP_VERIFICATION:\\s+PASS"
         severity_on_fail: S1
+        evidence_paths:
+          - "artifacts/phase0/bootstrap_report.md"
+          - "artifacts/phase0/bootstrap_evidence_manifest.json"
 
       - id: G-PHASE1-ENTRY-VERIFY
         type: cmd
@@ -31,6 +34,9 @@
         expected_rc: 0
         expect_stdout_regex: "PHASE1_ENTRY_VERIFICATION:\\s+PASS"
         severity_on_fail: S1
+        evidence_paths:
+          - "artifacts/audit/phase1_entry_audit.md"
+          - "artifacts/audit/phase1_entry_evidence_manifest.json"
 
   closeout:
     required_files:
```

---

## Summary of Patch Status

| File | Type | Status | Blocker | Complexity |
|------|------|--------|---------|------------|
| `scripts/lib/common.sh` | NEW | ✅ DONE | F-002 (S1) | 8/10 |
| `scripts/check_no_secrets.sh` | MOD | ✅ DONE | F-001 (S1) | 7/10 |
| `phase_profiles/README.md` | NEW | ✅ DONE | F-004 (S2) | 8/10 |
| `scripts/phase_gate_audit.sh` | REWRITE | ⏳ PENDING | **F-003 (S0)** | 10/10 |
| `scripts/preflight.sh` | MOD | ⏳ PENDING | F-005 (S2) | 3/10 |
| `scripts/ensure_tools.sh` | MOD | ⏳ PENDING | F-005 (S2) | 3/10 |
| `scripts/check_determinism_fs.sh` | MOD | ⏳ PENDING | F-006 (S2) | 3/10 |
| `scripts/verify_bootstrap.sh` | MOD | ⏳ PENDING | F-006 (S2) | 4/10 |
| `scripts/phase_entry.sh` | MOD | ⏳ PENDING | F-005 (S2) | 2/10 |
| `scripts/phase_closeout.sh` | MOD | ⏳ PENDING | F-005 (S2) | 2/10 |
| `phase_profiles/base.yaml` | MOD | ⏳ PENDING | F-008 (S3) | 4/10 |
| `phase_profiles/PHASE1.yaml` | MOD | ⏳ PENDING | None | 2/10 |

**Progress**: 3/12 complete (25%)  
**Blockers Resolved**: 2/3 (F-001 ✅, F-002 ✅, F-003 ⏳)

---

## Next Steps

1. **USER DECISION on F-003**: Approve profile-driven `phase_gate_audit.sh` rewrite?
   - If YES → I will generate complete 400-line implementation
   - If NO → Keep existing hardcoded gates (technical debt)

2. **Apply remaining simple patches** (F-005, F-006, F-007, F-008)
   - These are straightforward 2-10 line additions
   - Low risk, high value

3. **Test integrated workflow**:
   ```bash
   ./scripts/preflight.sh "$SOT_PATH"
   ./scripts/phase_entry.sh "$SOT_PATH" PHASE1
   # Verify all gates execute correctly
   ```

4. **Update scripts/README.md** (F-007) with workflow diagrams

---

**Confidence**: 0.7 (after F-003 implementation + verification)  
**Estimated completion**: F-003 rewrite = 1-2 hours; remaining patches = 30 minutes
