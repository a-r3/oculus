# Phase 4 Closeout — Commands To Run

**Purpose**: Copy-paste verification commands for independent audit.

**Run from**: Repository root (`/home/oem/Documents/Projects/Docs/Oculus`)

---

## Command 1: Verify SoT Hash

```bash
sha256sum "./docs/oculus/DOC-01 — SSOT Charter (Single Source of Truth Governance).md"
```

**Expected Output**:
```
fa1653f8d7c0168415571e9e61106e45f9e1229f86f05bdaa0f5a95c1bf1cea7  ./docs/oculus/DOC-01 — SSOT Charter (Single Source of Truth Governance).md
```

---

## Command 2: Run Preflight

```bash
./scripts/preflight.sh "./docs/oculus/DOC-01 — SSOT Charter (Single Source of Truth Governance).md"
```

**Expected Output** (key lines):
```
== Preflight ==
...
== Verdict ==
BOOTSTRAP_VERIFICATION: PASS
...
OK: Preflight completed.
```

---

## Command 3: Run Phase Gate Audit

```bash
./scripts/phase_gate_audit.sh "./docs/oculus/DOC-01 — SSOT Charter (Single Source of Truth Governance).md" PHASE4 closeout
```

**Expected Output** (key lines):
```
== Loading Profile: .../PHASE4.yaml ==
...
== Verdict ==
OK: 1, WARN: 0, ERR: 0
Verdict: COMPLIANT
```

**Note**: Ignore JSON parsing error at end (script robustness issue, not a blocker).

---

## Command 4: Verify CLI Functionality

```bash
./oculus --help
```

**Expected Output** (key lines):
```
NAME:
   oculus - Anti-speed CLI/TUI agent for code understanding and verification

USAGE:
   oculus [global options] command [command options]

COMMANDS:
   ...
   gate          Evaluate policy gates and generate reports
```

```bash
./oculus gate --help
```

**Expected Output** (key lines):
```
NAME:
   oculus gate - Evaluate policy gates and generate reports

USAGE:
   oculus gate [command options]

OPTIONS:
   --policy value, -p value    Path to policy profile YAML
   --mode value, -m value      Validation mode to run
   --json-out value, -j value  Path to write JSON report
   --summary, -s               Show markdown summary
```

---

## Command 5: Run No-Egress Test

```bash
go test -v ./tests -run NoEgress
```

**Expected Output**:
```
=== RUN   TestNoEgressPolicy
    no_egress_test.go:46: PASS: Base profile explicitly disables network access.
--- PASS: TestNoEgressPolicy (0.00s)
PASS
ok      github.com/oculus-project/oculus/tests  0.008s
```

---

## Command 6: Verify File Hashes

```bash
sha256sum \
  .github/workflows/oculus-gate.yml \
  pkg/policy/*.go \
  pkg/report/*.go \
  tests/no_egress_test.go \
  scripts/preflight.sh \
  scripts/phase_gate_audit.sh \
  scripts/check_no_secrets.sh \
  scripts/check_determinism_fs.sh \
  2>/dev/null | sort
```

**Expected Output** (18 hashes, alphabetically sorted):
```
01c6d7d08742d2df31b64318ee91ec6dc0b172ba40ba45a5f29ec700c626f58a  pkg/policy/verdict.go
0f92b9737eb541ddd184bc3b04a798488ab013ae6e32a9ce79db3ef6361f1625  pkg/report/markdown.go
...
fa79be945dd12d5abb691144f42756267e5ac6acf8b932a779a3510896e1b2cc  tests/no_egress_test.go
```

**Verification**: Compare against `artifacts/phase4/closeout_evidence_manifest.json`

---

## All-In-One Verification Script

```bash
#!/usr/bin/env bash
set -euo pipefail

echo "=== Phase 4 Closeout Verification ==="
echo ""

echo "1. SoT Hash"
sha256sum "./docs/oculus/DOC-01 — SSOT Charter (Single Source of Truth Governance).md"
echo ""

echo "2. Preflight"
./scripts/preflight.sh "./docs/oculus/DOC-01 — SSOT Charter (Single Source of Truth Governance).md" | grep -E "(Verdict|PASS|OK:)"
echo ""

echo "3. Phase Gate Audit"
./scripts/phase_gate_audit.sh "./docs/oculus/DOC-01 — SSOT Charter (Single Source of Truth Governance).md" PHASE4 closeout 2>&1 | grep -E "(Verdict|COMPLIANT)"
echo ""

echo "4. CLI Verification"
./oculus gate --help | grep -E "(NAME:|USAGE:|OPTIONS:)"
echo ""

echo "5. No-Egress Test"
go test -v ./tests -run NoEgress
echo ""

echo "=== All Verifications Complete ==="
```

Save as `scripts/verify_phase4_closeout.sh` and run with `bash scripts/verify_phase4_closeout.sh`

---

**End of Commands**
