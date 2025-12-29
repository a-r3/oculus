# Commands To Run — Phase 3 Closeout

**run_id**: phase3close_20251219_044605  
**trace_id**: c2f9e8b4a7d3  
**time_utc**: 2025-12-19T04:46:05Z

---

## Verification Commands

### Preflight
```bash
./scripts/preflight.sh "./docs/oculus/DOC-01 — SSOT Charter (Single Source of Truth Governance).md"
```

### Phase Gate Audit
```bash
./scripts/phase_gate_audit.sh "./docs/oculus/DOC-01 — SSOT Charter (Single Source of Truth Governance).md" PHASE3 closeout
```

### Determinism Check
```bash
./scripts/check_determinism_fs.sh
```

### Secrets Scan
```bash
./scripts/check_no_secrets.sh
```

### Verify Invariants
```bash
ls -la ssot/invariants/
cat ssot/invariants/INV_INDEX.md
find ssot/invariants -name 'INV-*.md' | wc -l
```

### Verify PBT Implementation
```bash
find pkg/pbt -name '*.go' | wc -l
ls -R pkg/pbt/
```

### Verify CLI Commands (optional)
```bash
go build -o bin/oculus ./cmd/oculus
./bin/oculus pbt --help
./bin/oculus pbt scaffold --help
./bin/oculus pbt run --help
```

---

## Expected Output Verification

**Preflight**: should show `OK: Preflight completed.`  
**Phase Gate Audit**: should show `Verdict: COMPLIANT`  
**Determinism Check**: should show `OK: determinism filesystem checks passed`  
**Secrets Scan**: should show `OK: No secret patterns detected`  
**Invariants Count**: should show `5` INV-*.md files  
**PBT Files Count**: should show `10` Go files

---

All commands executed during audit. Results stored in phase gate audit artifacts.
