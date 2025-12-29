# Phase 1 Validation Commands

**Purpose:** Commands to validate Phase 1 kickoff artifacts and verify baseline compliance.

---

## Baseline Verification

### 1. Verify Bootstrap (Phase 0 still valid)

```bash
bash scripts/verify_bootstrap.sh "docs/oculus/DOC-01 — SSOT Charter (Single Source of Truth Governance).md"
```

**Expected:**
- Exit code: 0
- Output contains: `BOOTSTRAP_VERIFICATION: PASS` (or `PASS_WITH_WARNINGS`)

### 2. Check No Secrets

```bash
bash scripts/check_no_secrets.sh
```

**Expected:**
- Exit code: 0
- Output: `OK: No secret patterns detected.`

### 3. Check Determinism (Filesystem)

```bash
bash scripts/check_determinism_fs.sh
```

**Expected:**
- Exit code: 0
- Output: `OK: determinism filesystem checks passed (CRLF clean).`

---

## Artifact Validation

### 4. Verify SHA256 Hashes

```bash
cd /home/oem/Documents/Projects/Docs/Oculus
sha256sum -c - <<EOF
f5d416dae0da436b3c44a1659d16a12e3a184048a01c58173d1a711363757676  ssot/schemas/KG-SCHEMA-0.1.md
53faf890ee5d27fb863b65f4d9731f9512dce9ec566673f03896e56199043a53  ssot/specs/SPEC-001-kg-indexer-mvp-spec.md
454e9e244bed29b05411f7e3a9d03cde56cb40cf73ea5649e8656fc28c0572cd  ssot/tests/TC-001-kg-index-snapshot-determinism.md
8cde77ab8084073a6a5b14b031b6faa685ac1b7d0b4349b91aa04002c9050f24  ssot/tasks/TASK-001-define-kg-schema-v0-1.md
c2bfc7c6fb13096acea56199bc2380846a4f7cf17610d9514e2e8cbda08f5367  ssot/tasks/TASK-002-write-kg-indexer-mvp-spec.md
6ea0ceb3c095e9aad2be2c6928b3ad09d5260b0ea8710d682d5a10cd9642a07f  ssot/tasks/TASK-003-add-determinism-testcase.md
3cd436927e4fe5d2360a71a18cd0945868a9d23a2ee89744cae1aeffe3b48123  ssot/schemas/SCHEMA_REGISTRY.md
1d12a994284572cc9ae5249608e812633bc42c6bb67e70f102c907d581d42cb1  ssot/specs/SPEC_INDEX.md
d904c09128dd327ce6a2fac9dc09574e0d51f353c90474b40209a4cd506e23bd  ssot/tasks/TASK_INDEX.md
116c52c8b251cd62b8ec59ec74679eff9ebd1ded095a3958c699cd8677a57c7a  ssot/tests/TEST_INDEX.md
EOF
```

**Expected:**
- All files: `OK`
- No files marked `FAILED`

### 5. Validate JSON Files

```bash
jq empty artifacts/phase1/kickoff_phase1.json && echo "✓ kickoff_phase1.json valid"
jq empty artifacts/phase1/evidence_manifest.json && echo "✓ evidence_manifest.json valid"
```

**Expected:**
- Both commands output `✓ ... valid`
- Exit code: 0

### 6. Check JSON Key Ordering (Determinism)

```bash
diff <(jq -S . artifacts/phase1/kickoff_phase1.json) artifacts/phase1/kickoff_phase1.json
diff <(jq -S . artifacts/phase1/evidence_manifest.json) artifacts/phase1/evidence_manifest.json
```

**Expected:**
- No diff output (files already in canonical format)
- Exit code: 0

---

## Phase 1 Entry Audit (Optional)

### 7. Run Phase 1 Entry Verification

```bash
bash scripts/verify_phase1_entry.sh "docs/oculus/DOC-01 — SSOT Charter (Single Source of Truth Governance).md"
```

**Expected:**
- Exit code: 0
- Output contains: `PHASE1_ENTRY_VERIFICATION: PASS`

### 8. Run Full Phase 1 Entry Audit

```bash
bash scripts/phase_entry.sh "docs/oculus/DOC-01 — SSOT Charter (Single Source of Truth Governance).md" PHASE1
```

**Expected:**
- Exit code: 0
- Audit artifacts generated in `artifacts/audit/`
- Verdict: PASS or PASS_WITH_WARNINGS

---

## Artifact Existence Checks

### 9. Verify All Expected Files Exist

```bash
test -f ssot/schemas/KG-SCHEMA-0.1.md && \
test -f ssot/specs/SPEC-001-kg-indexer-mvp-spec.md && \
test -f ssot/tests/TC-001-kg-index-snapshot-determinism.md && \
test -f ssot/tasks/TASK-001-define-kg-schema-v0-1.md && \
test -f ssot/tasks/TASK-002-write-kg-indexer-mvp-spec.md && \
test -f ssot/tasks/TASK-003-add-determinism-testcase.md && \
test -f artifacts/phase1/kickoff_phase1.md && \
test -f artifacts/phase1/kickoff_phase1.json && \
test -f artifacts/phase1/evidence_manifest.json && \
echo "✓ All Phase 1 kickoff artifacts exist"
```

**Expected:**
- Output: `✓ All Phase 1 kickoff artifacts exist`
- Exit code: 0

---

## Registry Validation

### 10. Check Registry Updates

```bash
grep -q "KG-SCHEMA-0.1" ssot/schemas/SCHEMA_REGISTRY.md && echo "✓ Schema registered"
grep -q "SPEC-001" ssot/specs/SPEC_INDEX.md && echo "✓ Spec registered"
grep -q "TC-001" ssot/tests/TEST_INDEX.md && echo "✓ Testcase registered"
grep -q "TASK-001" ssot/tasks/TASK_INDEX.md && echo "✓ Tasks registered"
```

**Expected:**
- 4 lines of output with `✓` markers
- Exit code: 0

---

## Summary

Run all commands in order. All should pass with exit code 0.

**Quick validation:**
```bash
cd /home/oem/Documents/Projects/Docs/Oculus
bash scripts/verify_bootstrap.sh "docs/oculus/DOC-01 — SSOT Charter (Single Source of Truth Governance).md" && \
bash scripts/check_no_secrets.sh && \
bash scripts/check_determinism_fs.sh && \
jq empty artifacts/phase1/kickoff_phase1.json && \
jq empty artifacts/phase1/evidence_manifest.json && \
echo "✅ Phase 1 Kickoff: ALL CHECKS PASS"
```
