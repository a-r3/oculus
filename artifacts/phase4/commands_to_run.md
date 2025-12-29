# Commands to Run — Phase 4 (TASK-041)

**Task:** TASK-041: Gate Report Generator  
**Generated:** 2025-12-29T16:55:47Z

---

## Build & Test

### Run Report Package Tests

```bash
go test -v ./pkg/report/
```

**Expected:**
```
=== RUN   TestGenerateReport
--- PASS: TestGenerateReport (0.00s)
=== RUN   TestReportToJSON
--- PASS: TestReportToJSON (0.00s)
=== RUN   TestReportToMarkdown
--- PASS: TestReportToMarkdown (0.00s)
PASS
ok      github.com/oculus-project/oculus/pkg/report     0.005s
```

### Verify Dependencies

```bash
go mod verify
```

**Expected:** Success (all modules verified)

---

## Verification Scripts

### Secrets Scan

```bash
./scripts/check_no_secrets.sh
```

**Expected:**
```
== Secret Scan ==
OK: No secret patterns detected.
```

### Determinism Check

```bash
./scripts/check_determinism_fs.sh
```

**Expected:**
```
== Determinism FS Check ==
OK: determinism filesystem checks passed (CRLF clean, no trailing whitespace).
```

---

## Acceptance Criteria Verification

### 1. Reports include gate verdicts

```bash
# Check test output for verdict validation
go test -v -run TestGenerateReport ./pkg/report/
```

**Expected:** PASS ✅

### 2. Remediation steps included

```bash
# Check test output for remediation validation
go test -v -run TestGenerateReport ./pkg/report/
```

**Expected:** PASS ✅

### 3. Evidence paths linked

```bash
# Inspect types.go source for EvidencePaths field
grep "EvidencePaths" pkg/report/types.go
```

**Expected:** `EvidencePaths    []string        `json:"evidence_paths,omitempty"`

### 4. JSON schema defined

```bash
ls -l ssot/schemas/GATE-REPORT-SCHEMA-0.1.md
grep "GATE-REPORT-SCHEMA-0.1" ssot/schemas/SCHEMA_REGISTRY.md
```

**Expected:** File exists and is registered.
