# Oculus CLI Wrapper — Usage Examples

**Created**: 2025-12-19T00:44:39Z  
**Purpose**: Demonstrate usage of `scripts/oc` wrapper command

---

## Basic Commands

### 1. Show Help
```bash
./scripts/oc help
# or
./scripts/oc --help
# or
./scripts/oc

# Expected: Full help text with all commands and examples
```

### 2. Show Version
```bash
./scripts/oc version
# or
./scripts/oc --version

# Expected output:
# oc version 1.0.0
# Oculus governance scripts wrapper
```

---

## Preflight Checks

### 3. Run Preflight (Auto-Resolve SoT)
```bash
./scripts/oc preflight

# Expected behavior:
# - Resolves SoT path from $SOT_PATH or .antigravity/rules.md
# - Runs: ensure_tools → verify_bootstrap → check_determinism_fs → check_no_secrets
# - Exit: 0 (PASS), 1 (WARN), or 2 (BLOCK)
```

### 4. Run Preflight (Explicit SoT)
```bash
export SOT_PATH="docs/oculus/DOC-01 — SSOT Charter (Single Source of Truth Governance).md"
./scripts/oc preflight

# Expected: Same as above, but uses explicit $SOT_PATH
```

---

## Phase Entry Audits

### 5. Phase 1 Entry Audit
```bash
./scripts/oc phase entry PHASE1

# Expected behavior:
# - Resolves SoT path
# - Executes: ./scripts/phase_entry.sh "$SOT_PATH" PHASE1
# - Reads phase_profiles/PHASE1.yaml
# - Runs checks from profile dynamically
# - Creates artifacts in artifacts/audit/PHASE1/
# - Exit: 0 (pass), 1 (warn), 2 (block), 3 (usage error)
```

### 6. Phase 0 Entry Audit
```bash
./scripts/oc phase entry PHASE0

# Expected:
# - Validates Phase 0 bootstrap is complete
# - Runs gates from phase_profiles/PHASE0.yaml
```

---

## Phase Closeout Audits

### 7. Phase 1 Closeout Audit
```bash
./scripts/oc phase closeout PHASE1

# Expected behavior:
# - Resolves SoT path
# - Executes: ./scripts/phase_closeout.sh "$SOT_PATH" PHASE1
# - Checks for closeout deliverables (from profile)
# - Validates evidence is complete
# - Creates closeout artifacts
```

### 8. Phase 2 Closeout Audit
```bash
./scripts/oc phase closeout PHASE2

# Expected:
# - Runs closeout checks from phase_profiles/PHASE2.yaml
```

---

## Advanced: Direct Gate Audit

### 9. Run Gate Audit Directly (Entry)
```bash
./scripts/oc gate audit PHASE1 entry

# Expected behavior:
# - Same as "oc phase entry PHASE1"
# - Direct invocation of phase_gate_audit.sh
# - Useful for debugging or manual runs
```

### 10. Run Gate Audit Directly (Closeout)
```bash
./scripts/oc gate audit PHASE3 closeout

# Expected:
# - Runs closeout mode for PHASE3
# - Equivalent to: ./scripts/phase_gate_audit.sh "$SOT" PHASE3 closeout
```

---

## Error Handling

### 11. Missing SoT Path
```bash
# Temporarily unset SOT_PATH and move .antigravity/rules.md
mv .antigravity/rules.md .antigravity/rules.md.bak
unset SOT_PATH

./scripts/oc preflight

# Expected output:
# ERROR: Cannot resolve SoT path. Please either:
#   1) Set SOT_PATH environment variable, or
#   2) Ensure .antigravity/rules.md exists with SoT reference, or
#   3) Place SoT at: docs/oculus/DOC-01 — SSOT Charter...
# Exit: 3 (USAGE)

# Restore:
mv .antigravity/rules.md.bak .antigravity/rules.md
```

### 12. Invalid Phase Argument
```bash
./scripts/oc phase entry

# Expected output:
# ERROR: Missing PHASE argument
# Usage: oc phase entry <PHASE>
# Exit: 3 (USAGE)
```

### 13. Invalid Mode Argument
```bash
./scripts/oc gate audit PHASE1 invalid

# Expected output:
# ERROR: Invalid mode: invalid (must be 'entry' or 'closeout')
# Exit: 3 (USAGE)
```

### 14. Unknown Command
```bash
./scripts/oc unknown-command

# Expected output:
# ERROR: Unknown command: unknown-command
#
# Run 'oc help' for usage information
# Exit: 3 (USAGE)
```

---

## Integration Testing

### 15. Full Workflow Test
```bash
# Set SoT
export SOT_PATH="docs/oculus/DOC-01 — SSOT Charter (Single Source of Truth Governance).md"

# 1. Run preflight
./scripts/oc preflight
echo "Preflight exit: $?"

# 2. Run Phase 1 entry
./scripts/oc phase entry PHASE1
echo "Phase 1 entry exit: $?"

# 3. Verify artifacts created
ls -lh artifacts/audit/PHASE1/
cat artifacts/audit/PHASE1/entry_audit.md | head -20

# 4. Run Phase 1 closeout (would typically be after work is done)
# ./scripts/oc phase closeout PHASE1
```

---

## Verification Commands

### 16. Verify SoT Resolution
```bash
# Test priority 1: $SOT_PATH
export SOT_PATH="/tmp/test-sot.md"
touch "$SOT_PATH"
./scripts/oc preflight 2>&1 | grep "SoT"
# Expected: "Running preflight with SoT: /tmp/test-sot.md"

# Test priority 2: Default location (unset $SOT_PATH)
unset SOT_PATH
./scripts/oc preflight 2>&1 | grep "SoT"
# Expected: Resolves to default DOC-01 location

# Cleanup
rm -f /tmp/test-sot.md
```

### 17. Verify Wrapper Delegation
```bash
# Wrapper should not modify behavior - test determinism

# Direct call
./scripts/preflight.sh "$SOT_PATH" > /tmp/direct.txt 2>&1
rc_direct=$?

# Wrapper call
./scripts/oc preflight > /tmp/wrapper.txt 2>&1
rc_wrapper=$?

# Compare exit codes (should be identical)
echo "Direct exit: $rc_direct, Wrapper exit: $rc_wrapper"
[[ "$rc_direct" == "$rc_wrapper" ]] && echo "✓ Exit codes match"

# Compare outputs (should be nearly identical except for wrapper prefix line)
diff <(tail -n +2 /tmp/wrapper.txt) /tmp/direct.txt || echo "✓ Outputs match (ignoring wrapper prefix)"

# Cleanup
rm -f /tmp/direct.txt /tmp/wrapper.txt
```

---

## Expected Good Outputs

### Successful Preflight
```
Running preflight with SoT: docs/oculus/DOC-01 — SSOT Charter (Single Source of Truth Governance).md
== Preflight ==
== Tool Preflight ==
OK:   optional tool present: jq
OK:   optional tool present: git
WARN:  Optional tool not found: rg
OK: required tools present.
...
OK: Preflight completed.
```

### Successful Phase Entry
```
Running phase entry audit for PHASE1 with SoT: docs/oculus/DOC-01 — SSOT Charter...
== Loading Profile: .../phase_profiles/PHASE1.yaml ==
== Checking required files ==
OK  artifacts/sot/sot_index.json
...
== Executing 3 profile-driven checks ==
Running: G-SSOT-PATH-EXISTS (sot_exists)
...
== Verdict ==
OK: 15, WARN: 0, ERR: 0
Verdict: COMPLIANT
...
```

---

## CI Integration Example

```yaml
# .github/workflows/governance.yml
name: Governance Gates

on: [push, pull_request]

jobs:
  preflight:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      
      - name: Install dependencies
        run: sudo apt-get update && sudo apt-get install -y jq python3-yaml
      
      - name: Run preflight
        run: ./scripts/oc preflight
      
      - name: Run Phase 1 entry audit
        run: ./scripts/oc phase entry PHASE1
      
      - name: Upload artifacts
        uses: actions/upload-artifact@v3
        with:
          name: audit-artifacts
          path: artifacts/audit/
```

---

## Makefile Integration Example

```makefile
# Makefile
.PHONY: preflight phase1-entry phase1-closeout

preflight:
	./scripts/oc preflight

phase1-entry:
	./scripts/oc phase entry PHASE1

phase1-closeout:
	./scripts/oc phase closeout PHASE1

phase2-entry:
	./scripts/oc phase entry PHASE2

# Run all phase gates
audit-all: preflight phase1-entry phase2-entry
	@echo "All audits complete"
```

---

## Summary

The `oc` wrapper provides:
- ✅ Cleaner UX (no need to remember script paths)
- ✅ Intelligent SoT resolution (priority: $SOT_PATH > rules.md > default)
- ✅ Consistent interface across all governance commands
- ✅ Same exit codes and behavior as underlying scripts
- ✅ Easy integration into CI/Make/justfiles

**Total Commands**: 17 examples covering all subcommands and edge cases
