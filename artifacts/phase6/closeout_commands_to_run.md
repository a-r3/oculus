# Phase 6 Closeout — Commands to Run

**Run ID**: `phase6_closeout_20251229_151315`  
**Purpose**: Reproducible command execution for Phase 6 closeout verification

---

## Baseline Verification Commands

### 1. SoT Hash Verification

```bash
sha256sum "./docs/oculus/DOC-01 — SSOT Charter (Single Source of Truth Governance).md"
```

**Expected Output**:
```
fa1653f8d7c0168415571e9e61106e45f9e1229f86f05bdaa0f5a95c1bf1cea7  ./docs/oculus/DOC-01 — SSOT Charter (Single Source of Truth Governance).md
```

---

### 2. Preflight Checks

```bash
./scripts/preflight.sh "./docs/oculus/DOC-01 — SSOT Charter (Single Source of Truth Governance).md"
```

**Expected Verdict**: `BOOTSTRAP_VERIFICATION: PASS`

---

### 3. Phase Gate Audit (Closeout Mode)

```bash
./scripts/phase_gate_audit.sh "./docs/oculus/DOC-01 — SSOT Charter (Single Source of Truth Governance).md" PHASE6 closeout
```

**Expected Verdict**: `COMPLIANT` (OK: 1, WARN: 0, ERR: 0)

---

### 4. Phase Closeout Script

```bash
./scripts/phase_closeout.sh "./docs/oculus/DOC-01 — SSOT Charter (Single Source of Truth Governance).md" PHASE6 || true
```

**Expected**: Creates closeout artifacts in `artifacts/phase6/`

---

## Phase 6 Deliverable Verification Commands

### 5. Verify Packaging Script

```bash
ls -la scripts/package.sh
head -20 scripts/package.sh | grep "TASK-060"
```

**Expected**: File exists, references TASK-060

---

### 6. Verify SBOM Generation Script

```bash
ls -la scripts/generate_sbom.sh
./scripts/generate_sbom.sh --help 2>&1 | head -5 || echo "Requires syft installation"
```

**Expected**: File exists, requires `syft` tool

---

### 7. Verify Vulnerability Scan Script

```bash
ls -la scripts/vuln_scan.sh
head -10 scripts/vuln_scan.sh | grep "TASK-062"
```

**Expected**: File exists, references TASK-062

---

### 8. Verify Migration Guide

```bash
ls -la ssot/ops/MIGRATION_GUIDE.md
grep -i "schema migration" ssot/ops/MIGRATION_GUIDE.md
```

**Expected**: File exists, contains schema migration procedures

---

### 9. Verify Release Runbook

```bash
ls -la ssot/runbooks/RB-001-release-process.md
grep -i "RB-001" ssot/runbooks/RB-001-release-process.md
```

**Expected**: File exists, properly formatted as RB-001

---

### 10. Verify Release Checklist

```bash
ls -la docs/RELEASE_CHECKLIST.md
grep -c "Phase 6" docs/RELEASE_CHECKLIST.md
```

**Expected**: File exists, contains Phase 6 references

---

## Optional Tool Verification (External Dependencies)

### 11. Check SBOM Tool (syft)

```bash
command -v syft && syft version || echo "WARN: syft not installed"
```

**Expected (if installed)**: `Version: v1.0.1` or compatible

---

### 12. Check Vulnerability Scanner (govulncheck)

```bash
command -v govulncheck && govulncheck -version || echo "WARN: govulncheck not installed"
```

**Expected (if installed)**: Version output

---

## Execution Order

Run commands in sequence (1-10 mandatory, 11-12 optional):

```bash
# Mandatory verification sequence
sha256sum "./docs/oculus/DOC-01 — SSOT Charter (Single Source of Truth Governance).md"
./scripts/preflight.sh "./docs/oculus/DOC-01 — SSOT Charter (Single Source of Truth Governance).md"
./scripts/phase_gate_audit.sh "./docs/oculus/DOC-01 — SSOT Charter (Single Source of Truth Governance).md" PHASE6 closeout
./scripts/phase_closeout.sh "./docs/oculus/DOC-01 — SSOT Charter (Single Source of Truth Governance).md" PHASE6 || true

# Deliverable verification
ls -la scripts/package.sh scripts/generate_sbom.sh scripts/vuln_scan.sh
ls -la ssot/ops/MIGRATION_GUIDE.md ssot/runbooks/RB-001-release-process.md docs/RELEASE_CHECKLIST.md

# Optional tool checks
command -v syft && syft version || echo "WARN: syft not installed"
command -v govulncheck && govulncheck -version || echo "WARN: govulncheck not installed"
```

---

## Post-Execution Validation

After running all commands, verify:

- [ ] All mandatory commands completed successfully (exit code 0 or expected)
- [ ] Audit artifacts created in `artifacts/audit/PHASE6/`
- [ ] Closeout artifacts created in `artifacts/phase6/`
- [ ] All Phase 6 deliverable files exist
- [ ] External tools identified (installed or documented as missing)
