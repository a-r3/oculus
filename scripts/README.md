# Oculus — Scripts Handbook

This document is the operational reference for the `./scripts/` toolchain in **Oculus**.  
It explains **what each script does**, **how to run it**, and the **mechanism** behind phase entry/closeout audits.

Design goals:
- Deterministic outputs (stable ordering, stable file paths, stable IDs where applicable)
- Evidence-first (commands + artifacts + hashes)
- Safe-by-default (no destructive actions; command allowlist)
- Phase-gated workflow (Entry → Work → Closeout)

---

## 🆕 Quick Start (NEW: `oc` Wrapper)

The **easiest way** to use Oculus scripts is via the `oc` wrapper command:

```bash
# Show help
./scripts/oc help

# Run preflight checks (auto-resolves SoT path)
./scripts/oc preflight

# Run Phase 1 entry audit
./scripts/oc phase entry PHASE1

# Run Phase 1 closeout audit
./scripts/oc phase closeout PHASE1
```

**Benefits**:
- ✅ No need to remember script paths
- ✅ Automatic SoT path resolution
- ✅ Consistent interface
- ✅ Same exit codes as underlying scripts

**For advanced usage**, continue reading or call scripts directly.

---

## 0) Scripts Overview

### The `oc` Wrapper (Recommended)

**Location**: `./scripts/oc`  
**Purpose**: Thin wrapper for improved developer experience

**Commands**:
```bash
oc preflight                     # Run all preflight checks
oc phase entry <PHASE>          # Run phase entry audit
oc phase closeout <PHASE>       # Run phase closeout audit
oc gate audit <PHASE> <mode>    # Advanced: direct gate audit
oc help                          # Show help
oc version                       # Show version
```

**SoT Resolution** (priority order):
1. `$SOT_PATH` environment variable
2. Extract from `.antigravity/rules.md`
3. Default: `docs/oculus/DOC-01 — SSOT Charter...`

**Exit Codes**: 0 (PASS), 1 (WARN), 2 (BLOCK), 3 (USAGE)

### Direct Script Usage (Advanced)

All functionality is available via direct script calls:
```bash
./scripts/preflight.sh "$SOT_PATH"
./scripts/phase_entry.sh "$SOT_PATH" PHASE1
./scripts/phase_gate_audit.sh "$SOT_PATH" PHASE1 entry
```

---

## 0) Conventions and Terminology

### SoT
**SoT = Single Source of Truth**. In this repo it is a *specific Markdown file* (e.g. `docs/oculus/DOC-01 — SSOT Charter...`).  
All audits/verification scripts treat SoT as authoritative.

You will pass SoT as an argument, or via environment variable:

```bash
export SOT_PATH="./docs/oculus/DOC-01 — SSOT Charter (Single Source of Truth Governance).md"

Phase IDs

Phases are referenced as strings:

PHASE0, PHASE1, ..., PHASE7

Audit Modes

entry — verifies the repo is ready to enter a phase (gates satisfied)

closeout — verifies the phase deliverables and evidence exist (exit readiness)

Severity model (S0–S3)

S0: critical contradiction/security/data loss

S1: blocking (cannot proceed)

S2: non-blocking but important

S3: informational/minor

Output locations

Most generated evidence goes under:

artifacts/audit/<PHASE>/

artifacts/phase0/ (bootstrap proofpack)

artifacts/sot/ (SoT index artifacts)

1) Quickstart
A) Verify Phase 0 bootstrap (existing script)
./scripts/verify_bootstrap.sh "$SOT_PATH"

B) Run a phase Entry audit (universal)
./scripts/phase_entry.sh "$SOT_PATH" PHASE2

C) Run a phase Closeout audit (universal)
./scripts/phase_closeout.sh "$SOT_PATH" PHASE2

D) Run the universal phase gate runner directly
./scripts/phase_gate_audit.sh "$SOT_PATH" PHASE2 entry
./scripts/phase_gate_audit.sh "$SOT_PATH" PHASE2 closeout

2) The Mechanism (How Phase Audits Work)
2.1 Runner + Profiles pattern

Phase audits are implemented as:

One universal runner: scripts/phase_gate_audit.sh

Phase-specific profiles: phase_profiles/PHASEX.yaml

The runner reads the profile, then executes:

required_dirs / required_files presence checks

checks[] list (typed checks like YAML parse, JSON parse, command checks)

Verdict calculation (CRITICAL/BLOCKED/COMPLIANT)

Deterministic artifact emission (MD + JSON + manifest + commands)

2.2 Profile resolution

By default, the runner looks for:

phase_profiles/<PHASE>.yaml
If missing, it falls back to:

phase_profiles/base.yaml

You can force a profile:

./scripts/phase_gate_audit.sh "$SOT_PATH" PHASE2 entry phase_profiles/PHASE2.yaml

2.3 Command execution policy (safety)

The runner can execute some commands from profiles, but only if they are allowlisted inside scripts/phase_gate_audit.sh.
This prevents accidental destructive operations.

Allowed examples:

bash, sh, python3, jq, sha256sum, find, grep, wc, head, sed, awk, cat, ls, git

local scripts: ./scripts/*

Non-allowlisted commands are blocked and create findings.

This is intentionally strict. If you need more commands, update allowlist (HITL).

2.4 Deterministic outputs

For each phase audit run, the runner generates:

artifacts/audit/<PHASE>/<mode>_audit.md

artifacts/audit/<PHASE>/<mode>_audit.json

artifacts/audit/<PHASE>/<mode>_commands_ran.md

artifacts/audit/<PHASE>/<mode>_evidence_manifest.json

docs/<PHASE>_<mode>_CHECKLIST.md

JSON is emitted with sort_keys=true; lists are sorted where possible.

2.5 Verdict rules

The runner computes verdict based on findings:

Any S0 → CRITICAL_VIOLATIONS

Else any S1 → BLOCKED

Else → COMPLIANT

3) Script-by-Script Reference

Note: Some scripts listed here may exist already (from earlier setup) or may be added later as you standardize your toolchain.
The “core” scripts for phase gating are phase_gate_audit.sh, phase_entry.sh, phase_closeout.sh, and verify_bootstrap.sh.

3.1 scripts/lib.sh

Purpose: common utilities shared by other scripts.

Provides:

mk_run_ids <prefix>: sets RUN_ID, TRACE_ID, RUN_UTC

sha256_file <path>: sha256 helper

need_cmd <tool>: pre-flight check for required tools

You typically do not run this directly.

3.2 scripts/verify_bootstrap.sh

Purpose: verify Phase 0 bootstrap deliverables exist and are parseable.

Usage:

./scripts/verify_bootstrap.sh "$SOT_PATH"


Mechanism (high-level):

Validates required governance files exist

Validates SoT hash + path consistency in artifacts/sot/sot_index.json

Validates YAML parse for .antigravity/definitions/*.yaml

Emits verdict string:

BOOTSTRAP_VERIFICATION: PASS / PASS_WITH_WARNINGS / FAIL

3.3 scripts/canon_json.sh

Purpose: enforce canonical JSON formatting using jq -S.

Usage:

./scripts/canon_json.sh artifacts/sot/sot_index.json


Mechanism:

Rewrites file to canonical stable key ordering (jq -S .)

Requires jq

3.4 scripts/phase_gate_audit.sh (Core Engine)

Purpose: universal enforced Entry/Closeout audit runner for any phase.

Usage:

./scripts/phase_gate_audit.sh "$SOT_PATH" PHASE2 entry
./scripts/phase_gate_audit.sh "$SOT_PATH" PHASE2 closeout


Outputs:

artifacts/audit/<PHASE>/<mode>_audit.md

artifacts/audit/<PHASE>/<mode>_audit.json

artifacts/audit/<PHASE>/<mode>_commands_ran.md

artifacts/audit/<PHASE>/<mode>_evidence_manifest.json

docs/<PHASE>_<mode>_CHECKLIST.md

Mechanism (in order):

Load phase profile YAML (phase_profiles/<PHASE>.yaml)

Apply inherit_from (optional) to reuse checks between entry/closeout

Validate required_dirs and required_files

Execute typed checks:

sot_exists

yaml_parse

json_parse

json_canonical_jq

md_has_h1

optional_files_exist

cmd (allowlisted only)

Build findings list, compute verdict

Write audit artifacts + evidence manifest

Safety:

Commands not allowlisted are blocked and become findings.

3.5 scripts/phase_entry.sh

Purpose: convenience wrapper for entry audits.

Usage:

./scripts/phase_entry.sh "$SOT_PATH" PHASE3


Equivalent to:

./scripts/phase_gate_audit.sh "$SOT_PATH" PHASE3 entry

3.6 scripts/phase_closeout.sh

Purpose: convenience wrapper for closeout audits.

Usage:

./scripts/phase_closeout.sh "$SOT_PATH" PHASE3


Equivalent to:

./scripts/phase_gate_audit.sh "$SOT_PATH" PHASE3 closeout

4) Phase Profiles Reference

Profiles live under phase_profiles/:

PHASE0.yaml — Bootstrap gates

PHASE1.yaml — Phase 1 entry/closeout gates

PHASE2.yaml — Architecture + schema + ADR gates

PHASE3.yaml — Verification/correctness governance gates

PHASE4.yaml — CI + packaging readiness gates (stubs allowed early)

PHASE5.yaml — Security hardening governance gates

PHASE6.yaml — Integrations/offline/migration governance gates

PHASE7.yaml — UI/UX gates for CLI/TUI contracts

Profile schema (practical)
version: 1
phase_id: PHASEX
description: "..."
modes:
  entry:
    required_dirs: [...]
    required_files: [...]
    checks:
      - id: G-...
        type: yaml_parse|json_parse|cmd|...
        severity_on_fail: S0|S1|S2|S3
  closeout:
    inherit_from: entry   # optional
    required_files: [...]
    checks: [...]

5) Common Workflows
5.1 Before starting work today

Run entry audit for the phase you’re in:

./scripts/phase_entry.sh "$SOT_PATH" PHASE2

5.2 After finishing phase deliverables

Run closeout audit:

./scripts/phase_closeout.sh "$SOT_PATH" PHASE2

5.3 After changing YAML/JSON
python3 -c "import yaml; yaml.safe_load(open('.antigravity/definitions/tool_allowlists.yaml','r',encoding='utf-8'))"
python3 -c "import yaml; yaml.safe_load(open('.antigravity/definitions/finding_taxonomy.yaml','r',encoding='utf-8'))"
python3 -c "import yaml; yaml.safe_load(open('.antigravity/definitions/audit_requirements.yaml','r',encoding='utf-8'))"

python3 -c "import json; json.load(open('artifacts/sot/sot_index.json','r',encoding='utf-8'))"
jq -S . artifacts/sot/sot_index.json | diff - artifacts/sot/sot_index.json

6) Notes and Known Limitations (Current)

The runner does not parse SoT content to infer phase requirements automatically.
Requirements are encoded in phase_profiles/*.

Command allowlist is intentionally strict.
If a profile’s command is blocked, the audit records a finding.
Expand allowlist only with HITL discipline.

Some phase profiles reference deliverables that may not exist yet.
This is intentional: closeout becomes a real gate rather than a reminder.

7) Troubleshooting
SoT not found

Use a relative path from repo root:

./scripts/phase_entry.sh "./docs/oculus/DOC-01 — SSOT Charter (Single Source of Truth Governance).md" PHASE0

jq not found

Canonical JSON checks may warn/fail depending on the profile. Install jq:

sudo apt-get update && sudo apt-get install -y jq

Command blocked by allowlist

You’ll see a finding in:

artifacts/audit/<PHASE>/<mode>_audit.json

Fix options:

Replace the profile’s cmd with a safe allowlisted command, or

Extend allowlist in scripts/phase_gate_audit.sh (HITL), then re-run.

8) Minimal Setup Convenience

Recommended:

export SOT_PATH="./docs/oculus/DOC-01 — SSOT Charter (Single Source of Truth Governance).md"


Then:

./scripts/phase_entry.sh "$SOT_PATH" PHASE0
./scripts/phase_closeout.sh "$SOT_PATH" PHASE0

