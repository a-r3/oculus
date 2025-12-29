# Infrastructure Scripts & Governance Control-Plane Audit

## Run Header

- **run_id**: `infra_audit_20251219_002530`
- **trace_id**: `7f3c9a2e1d8b5604`
- **time_utc**: `2025-12-19T00:25:30Z`
- **mode**: PROPOSE
- **sot_path**: `docs/oculus/DOC-01 — SSOT Charter (Single Source of Truth Governance).md`
- **sot_sha256**: `fa1653f8d7c0168415571e9e61106e45f9e1229f86f05bdaa0f5a95c1bf1cea7`
- **repo_ref**: `main`
- **policy_profile**: `base + SSOT-driven governance`

---

## SoT Extraction (Authoritative Constraints)

### Hard Constraints Enforced This Run

From **DOC-01 — SSOT Charter**:
- REQ-F-001: SSOT root at `/ssot/` with version control
- REQ-F-004: ADR process for architectural decisions
- REQ-F-005: Change control via CR for schema/API/policy changes
- REQ-F-007: Evidence stored at `/ssot/evidence/<yyyy-mm-dd>/<artifact_id>/`
- REQ-NFR-001: 100% immutability for approved artifacts except via CR
- REQ-NFR-003: Deterministic evidence retention with stable links
- REQ-NFR-005: Offline readability (plain text Markdown/YAML)
- REQ-NFR-006: CI consistency checks (ADR fields, artifact IDs, linkage)

From **QUALITY_GATES.md**:
- G-SSOT-CONFLICT: BLOCK on contradictions
- G-DETERMINISM: BLOCK on unauthorized drift
- G-SECRETS: BLOCK on secret leakage
- G-EVIDENCE: BLOCK if manifest/checksums missing
- G-SCHEMA: BLOCK on schema versioning violations

From **SECURITY_POLICY.md**:
- Secret scanning: REQUIRED, BLOCK on detection
- No-silent-egress: Default DENY ALL network
- Allowlisting: Safe readonly tools only
- Evidence redaction: Never echo secrets

From **OPERATING_RULES.md**:
- Determinism: JSON sorted keys, stable IDs, stable filenames
- Evidence: MANIFEST.json + CHECKSUMS required
- HITL gates: Approval required for destructive operations
- Stop on BLOCK: No silent progression

From **PHASES.md**:
- Phase 0: SSOT + scaffolding (no implementation)
- Sequential phases: Entry criteria → Work → Exit criteria
- Evidence bundles required for phase closeout
- Gate compliance mandatory before advancement

### SSOT Artifacts Consulted

| Artifact | Path | Purpose |
|----------|------|---------|
| DOC-01 | `docs/oculus/DOC-01 — SSOT Charter...` | Governance root |
| PHASES.md | `docs/PHASES.md` | Phase progression rules |
| QUALITY_GATES.md | `docs/QUALITY_GATES.md` | Gate definitions and evidence |
| SECURITY_POLICY.md | `docs/SECURITY_POLICY.md` | Secrets, sandbox, allowlists |
| OPERATING_RULES.md | `docs/OPERATING_RULES.md` | Modes, determinism, HITL |

---

## Gates & Verdict

| Gate ID | Description | Verdict | Evidence |
|---------|-------------|---------|----------|
| **G-SSOT-CONFLICT** | SoT contradictions detected | PASS | No contradictions found across DOC-01, PHASES.md, QUALITY_GATES.md, SECURITY_POLICY.md, OPERATING_RULES.md |
| **G-TRACEABILITY** | REQ/ADR/CR linkage | WARN | Scripts pre-date formal CR process; documenting as baseline |
| **G-SEC-NO-EGRESS** | No-egress default proven | PASS | Scripts are local-only; no network calls detected |
| **G-SECRETS** | No secret leakage | BLOCK | ❌ F-001: `check_no_secrets.sh` false positives on pattern definition files |
| **G-SCHEMA** | Schema/versioning discipline | WARN | Phase profiles exist but lack formal schema documentation |
| **G-DETERMINISM** | Stable outputs/contracts | PASS | Scripts use `set -euo pipefail`, sorted JSON outputs |
| **G-EVIDENCE** | Manifest/checksums present | BLOCK | ❌ F-002: Missing `scripts/lib/common.sh` with standardized evidence helpers |
| **G-CHANGE-CONTROL** | CR/ADR required where applicable | PASS | This is baseline establishment (Phase 0 scope) |
| **G-PROFILE-DRIVEN** | `phase_gate_audit.sh` reads profiles dynamically | BLOCK | ❌ F-003: Current implementation has hardcoded gates, not profile-driven |

**Overall Verdict**: **BLOCKED** (3 blocking gates, 2 warnings)

---

## Findings (S0–S3)

### F-001 — S1 (High) — Secret scan false positives on pattern definitions

**Title**: `check_no_secrets.sh` incorrectly flags pattern definition files

**Description**:
Current implementation scans all files including `.antigravity/definitions/secret_patterns.txt` which contains the patterns themselves (e.g., `AKIA[0-9A-Z]{16}` for AWS keys). This creates false positives that block legitimate work.

**Evidence**:
- File: `scripts/check_no_secrets.sh:4-9`
- File: `.antigravity/definitions/secret_patterns.txt` (contains pattern library)
- File: `.antigravity/definitions/secret_scan_ignore.txt:6` (already contains ignore rule but not being respected)

**Impact / Risk**:
- **Severity**: S1 (Blocking)
- **Risk**: Blocks legitimate governance work; prevents phase progression
- **Scope**: All secret scans fail with false positives

**Fix**:
1. Update `check_no_secrets.sh` to respect ignore file before pattern matching
2. Ensure `.antigravity/definitions/*.{txt,yaml}` are excluded from scans
3. Ensure `phase_profiles/*.yaml` are excluded
4. Add test case to verify ignore patterns work correctly

**SSOT Links**:
- REQ-NFR-006 (from DOC-01): CI checks must not create false failures
- SECURITY_POLICY.md: Secret scanning REQUIRED but must be accurate

**Verification**:
```bash
# Should pass without false positives
./scripts/check_no_secrets.sh
echo $?  # Expected: 0
```

---

### F-002 — S1 (High) — Missing standardized evidence helpers in `lib/common.sh`

**Title**: No centralized `scripts/lib/common.sh` for evidence manifest generation

**Description**:
Scripts currently duplicate evidence generation logic. Per SSOT requirement REQ-F-007, all evidence must follow standard format with MANIFEST.json + checksums. Need centralized helper library.

**Evidence**:
- Current: Individual scripts (`phase_gate_audit.sh:139-173`) embed evidence logic
- Expected: `scripts/lib/common.sh` with reusable helpers
- Existing: `scripts/lib.sh` has basic helpers but not evidence-specific

**Impact / Risk**:
- **Severity**: S1 (Blocking for scalability)
- **Risk**: Inconsistent evidence formats across scripts
- **Scope**: All future scripts will duplicate logic; maintenance burden

**Fix**:
Create `scripts/lib/common.sh` with:
1. `gen_run_header()` — standardized run ID + trace ID +timestamp generation
2. `gen_evidence_manifest()` — MANIFEST.json + CHECKSUMS generation
3. `add_evidence_file()` — register file for manifest
4. Standardized exit  codes: 0=PASS, 1=WARN, 2=BLOCK, 3=USAGE

**SSOT Links**:
- REQ-F-007: Evidence storage format requirements
- OPERATING_RULES.md: Evidence manifest format specification
- QUALITY_GATES.md: G-EVIDENCE gate requirements

**Verification**:
```bash
source scripts/lib/common.sh
gen_run_header "test"
echo "$RUN_ID" | grep -E '^test_[0-9]{8}_[0-9]{6}$'
```

---

### F-003 — S0 (Critical) — `phase_gate_audit.sh` not profile-driven

**Title**: Gate runner has hardcoded gates instead of reading from YAML profiles

**Description**:
Current `phase_gate_audit.sh` (lines 90-123) has hardcoded gates (G0-G4). Per SSOT requirement and user deliverable A, gate runner MUST be profile-driven: read `phase_profiles/<PHASE>.yaml`, discover gates dynamically, execute based on profile schema.

**Evidence**:
- File: `scripts/phase_gate_audit.sh:98-123` (hardcoded gates)
- File: `phase_profiles/PHASE1.yaml:16-34` (defines checks but not consumed)
- Gap: No YAML parsing logic to read `modes.entry.checks[]` or `modes.closeout.checks[]`

**Impact / Risk**:
- **Severity**: S0 (Critical architectural violation)
- **Risk**: Cannot add/modify gates without code changes; violates SSOT principle
- **Scope**: Entire phase gate system non-compliant with design

**Fix**:
1. Implement YAML profile parsing in `phase_gate_audit.sh`
2. Read `phase_profiles/<PHASE>.yaml` → `modes[entry|closeout].checks[]`
3. Dynamically execute each check based on type: `cmd`, `yaml_parse`, `json_parse`, `sot_exists`
4. Build findings from check results
5. Remove hardcoded gates G0-G4
6. Validate against profile schema

**SSOT Links**:
- User requirement: "2) `phase_gate_audit.sh` MUST be profile-driven"
- DOC-01 REQ-F-007: Evidence-based verification
- PHASES.md: Phase-specific gates from profiles

**Verification**:
```bash
# Test profile-driven execution
./scripts/phase_gate_audit.sh "$SOT_PATH" PHASE1 entry
# Should execute checks from phase_profiles/PHASE1.yaml:16-34
grep -E 'G-PHASE0-BOOTSTRAP-STILL-PASS|G-PHASE1-ENTRY-VERIFY' artifacts/audit/PHASE1/entry_audit.md
```

---

### F-004 — S2 (Medium) — Missing phase profile schema documentation

**Title**: No formal schema definition for `phase_profiles/*.yaml` structure

**Description**:
Phase profiles exist (`PHASE0.yaml` through `PHASE7.yaml`) but lack documented schema. User requirement A demands "ideal phase profile schema" in `phase_profiles/README.md`.

**Evidence**:
- Existing files: `phase_profiles/*.yaml` (9 files)
- Missing: `phase_profiles/README.md` with schema specification
- Current `base.yaml` is minimal (12 lines)

**Impact / Risk**:
- **Severity**: S2 (Non-blocking but important)
- **Risk**: Profile authors don't know valid structure; inconsistent profiles
- **Scope**: All phase profiles

**Fix**:
Create `phase_profiles/README.md` with:
1. Schema definition (required/optional fields)
2. Check types (`cmd`, `yaml_parse`, `json_parse`, `sot_exists`, `md_has_h1`)
3. Severity levels (S0-S3)
4. Example profile (annotated)
5. Validation procedure

**SSOT Links**:
- User deliverable A: "Define and document ideal phase profile schema in `phase_profiles/README.md`"
- REQ-NFR-005: Offline readability requirement

**Verification**:
```bash
# Verify README exists and is complete
test -f phase_profiles/README.md
grep -E 'Schema|required_files|checks|severity_on_fail' phase_profiles/README.md
```

---

### F-005 — S2 (Medium) — Scripts lack `--help` support

**Title**: Most scripts missing standardized `--help` flag

**Description**:
Per OPERATING_RULES.md and user requirement, all scripts should have `--help` support. Currently only a few scripts have usage messages.

**Evidence**:
- grep search shows no `--help` handling in 37 scripts
- Only usage errors on missing args in some scripts

**Impact / Risk**:
- **Severity**: S2 (Usability issue)
- **Risk**: Difficult onboarding; poor operator experience
- **Scope**: All operator-facing scripts

**Fix**:
Add standardized help function to `scripts/lib/common.sh`:
```bash
show_help() {
  local script_name="$1"
  local usage="$2"
  local description="$3"
  cat <<HELP
$script_name - $description

Usage: $usage

Options:
  --help    Show this help message
HELP
}
```

Update each script to call `show_help` on `--help` or invalid args.

**SSOT Links**:
- User requirement B: "Update all scripts in `scripts/` to: `--help` support"
- OPERATING_RULES.md: Operator experience requirements

**Verification**:
```bash
./scripts/preflight.sh --help
./scripts/phase_entry.sh --help
./scripts/check_no_secrets.sh --help
# All should show help without error
```

---

### F-006 — S2 (Medium) — Inconsistent exit codes across scripts

**Title**: Scripts use inconsistent exit codes (mixing 1, 2, exit codes)

**Description**:
User requirement specifies standard exit codes: 0=PASS, 1=WARN, 2=BLOCKED, 3=USAGE. Current scripts use inconsistent codes.

**Evidence**:
- `check_determinism_fs.sh:37` — exits with 1 on fail
- `check_no_secrets.sh:73` — exits with 1 on detection
- `verify_bootstrap.sh:290` — exits with 1 on fail
- `phase_gate_audit.sh:275-276` — exits with 2 on BLOCKED (correct!)

**Impact / Risk**:
- **Severity**: S2 (Consistency issue)
- **Risk**: Confusing CI integration; unclear semantics
- **Scope**: All verification scripts

**Fix**:
1. Define exit codes in `scripts/lib/common.sh`:
   ```bash
   readonly EXIT_PASS=0
   readonly EXIT_WARN=1
   readonly EXIT_BLOCK=2
   readonly EXIT_USAGE=3
   ```
2. Update all scripts to use named constants
3. Document in `scripts/README.md`

**SSOT Links**:
- User requirement B: "consistent exit codes: 0 PASS, 1 WARN, 2 BLOCKED, 3 USAGE"
- CI gates rely on deterministic exit codes

**Verification**:
```bash
# Test exit codes
./scripts/check_no_secrets.sh; echo "Exit: $?"  # Should be 0 (PASS) or 2 (BLOCK)
./scripts/phase_gate_audit.sh; echo "Exit: $?"  # Should be 3 (USAGE - missing args)
```

---

### F-007 — S2 (Medium) — No operator documentation for script workflows

**Title**: `scripts/README.md` exists but doesn't explain complete workflow

**Description**:
Current README (386 lines) is comprehensive but doesn't fully address user requirement D: "what each script does, how they connect, usage examples, exit codes, common failures and fixes."

**Evidence**:
- Existing: `scripts/README.md` covers mechanism and reference
- Missing: Workflow diagrams, failure troubleshooting, copy-paste examples
- User requirement D explicitly calls for "copy/paste" examples

**Impact / Risk**:
- **Severity**: S2 (Documentation gap)
- **Risk**: Operator confusion; slower onboarding
- **Scope**: All operators

**Fix**:
Enhance `scripts/README.md` with:
1. Workflow diagram (Mermaid) showing script relationships
2. Copy-paste quick-start examples
3. Common failure modes section with exact fixes
4. Exit code reference table
5. Troubleshooting decision tree

**SSOT Links**:
- User requirement D: "scripts/README.md explaining: what each script does, how they connect, usage examples, exit codes, common failures and fixes"

**Verification**:
```bash
grep -E 'Common Failures|Troubleshooting|Exit Codes.*0.*1.*2.*3' scripts/README.md
```

---

### F-008 — S3 (Low) — `base.yaml` incomplete

**Title**: `phase_profiles/base.yaml` minimal (12 lines), not useful as base

**Description**:
Current `base.yaml` only defines common roots and hash algorithm. Per user requirement A, it should be a reusable base with common checks inherited by phase profiles.

**Evidence**:
- File: `phase_profiles/base.yaml` (12 lines)
- Contains: `common.required_roots` and `common.evidence_hash`
- Missing: Baseline checks (SSOT exists, tools present, etc.)

**Impact / Risk**:
- **Severity**: S3 (Minor improvement)
- **Risk**: Duplication across phase profiles
- **Scope**: All phase profiles

**Fix**:
Enhance `base.yaml` with:
1. Common `pre_checks` (tool availability, SSOT existence)
2. Common `post_checks` (evidence manifest generation)
3. Document inheritance mechanism

**SSOT Links**:
- User requirement A: "Ensure `phase_profiles/base.yaml` exists and conforms"
- DRY principle for phase profiles

**Verification**:
```bash
# Verify enhanced base
grep -E 'pre_checks|common_checks' phase_profiles/base.yaml
```

---

## Summary Verdict + Counts

| Metric | Count |
|--------|-------|
| **Total Findings** | 8 |
| **S0 (Critical)** | 1 |
| **S1 (High)** | 2 |
| **S2 (Medium)** | 4 |
| **S3 (Low)** | 1 |
| **Gates PASS** | 5 |
| **Gates WARN** | 2 |
| **Gates BLOCK** | 3 |

**Overall Verdict**: **BLOCKED** — Must remediate F-001, F-002, F-003 before proceeding.

**Blocker Summary**:
1. **F-003 (S0)**: Critical architectural issue — gate runner not profile-driven
2. **F-001 (S1)**: Secret scan false positives blocking work
3. **F-002 (S1)**: Missing evidence infrastructure

---

## Deliverables (Sorted List)

### Proposed (Diffs Only)

| File | Type | Purpose |
|------|------|---------|
| `.antigravity/definitions/secret_scan_ignore.txt` | MODIFY | Fix: Ensure patterns ignored |
| `phase_profiles/README.md` | NEW | Schema documentation |
| `phase_profiles/base.yaml` | MODIFY | Enhanced base profile |
| `phase_profiles/PHASE1.yaml` | MODIFY | Add evidence_paths to checks |
| `scripts/check_determinism_fs.sh` | MODIFY | Standardize exit codes |
| `scripts/check_no_secrets.sh` | MODIFY | Fix false positives |
| `scripts/ensure_tools.sh` | MODIFY | Add --help, exit codes |
| `scripts/lib/common.sh` | NEW | Standardized evidence helpers |
| `scripts/phase_gate_audit.sh` | MODIFY | Make profile-driven |
| `scripts/preflight.sh` | MODIFY | Add --help, exit codes |
| `scripts/README.md` | MODIFY | Enhanced operator docs |
| `scripts/verify_bootstrap.sh` | MODIFY | Standardize exit codes |

### Evidence Pack (Created)

| File | Purpose |
|------|---------|
| `artifacts/infra/run.json` | Machine-readable run report |
| `artifacts/infra/run.md` | Human-readable audit report (this file) |
| `artifacts/infra/evidence_manifest.json` | SHA256 hashes of all referenced files |
| `artifacts/infra/commands_to_run.md` | Verification commands |

---

## Next Actions

### Immediate (Blockers Only)

1. **F-003 Remediation**: Implement profile-driven gate execution
   - Priority: P0 (Critical blocker)
   - Owner: ANTIGRAVITY INFRA ARCHITECT
   - Verification: `./scripts/phase_gate_audit.sh "$SOT" PHASE1 entry` reads YAML

2. **F-001 Remediation**: Fix secret scan ignore logic
   - Priority: P1 (High blocker)
   - Owner: ANTIGRAVITY INFRA ARCHITECT
   - Verification: `./scripts/check_no_secrets.sh` exits 0

3. **F-002 Remediation**: Create `scripts/lib/common.sh`
   - Priority: P1 (High blocker)
   - Owner: ANTIGRAVITY INFRA ARCHITECT
   - Verification: `source scripts/lib/common.sh && gen_run_header test`

### Post-Blocker (Warnings & Improvements)

4. **F-004**: Document phase profile schema in `phase_profiles/README.md`
5. **F-005**: Add `--help` support to all scripts
6. **F-006**: Standardize exit codes across scripts
7. **F-007**: Enhance `scripts/README.md` with troubleshooting
8. **F-008**: Enhance `phase_profiles/base.yaml`

---

## Recommendations

### Architectural

1. **Profile Schema Versioning**: Add `schema_version` to profiles for evolution
2. **Check Registry**: Create `.antigravity/definitions/check_types.yaml` defining all valid check types
3. **Evidence Validation**: Create `scripts/validate_evidence.sh` to verify manifest integrity
4. **Phase Templates**: Create `scripts/new_phase_profile.sh` to scaffold new phases

### Operational

1. **Pre-commit Hook**: Install `scripts/preflight.sh` as git pre-commit
2. **CI Integration**: Add `scripts/phase_gate_audit.sh` to GitHub Actions
3. **Evidence Cleanup**: Add `scripts/cleanup_evidence.sh` with retention policy
4. **Dry-run Mode**: Add `--dry-run` flag to all destructive operations

### Documentation

1. **Mermaid Diagrams**: Add workflow diagrams to `scripts/README.md`
2. **Video Walkthroughs**: Record operator screencast for onboarding
3. **Cheat Sheet**: Create `scripts/QUICKSTART.md` one-pager
4. **Runbook**: Create `docs/runbooks/PHASE_GATE_RUNBOOK.md`

---

## Appendix: SSOT Assessment

### Assessment Questions (Per User Rules)

1. **Gaps**: Any missing parts?
   - **Yes**: Profile-driven execution logic missing (F-003); evidence helpers missing (F-002)

2. **Assumptions**: Any unverified assumptions?
   - **Yes**: Assumed YAML parsing in bash via Python; not verified for all environments

3. **Complexity**: Complex logic with unknowns?
   - **Yes**: Profile-driven execution is complex; requires careful type handling

4. **Risk**: Non-trivial interactions with bug risk?
   - **Yes**: Secret scanning false positives (F-001); exit code inconsistencies (F-006)

5. **Ambiguity**: Unclear requirements forcing design choices?
   - **No**: User requirements are explicit and detailed

6. **Irreversible**: Difficult to revert?
   - **No**: All changes are to scripts; git-reversible

**Confidence Score Justification**:
- Answered **Yes** to 4 questions (Gaps, Assumptions, Complexity, Risk)
- Per scoring rules: 3+ Yes → 0.0-0.4 range
- **Confidence**: 0.35

**Justification**: Multiple unknowns exist (Python YAML handling in all envs, profile parsing complexity, false positive patterns). However, requirements are clear and changes are reversible. Medium-low confidence until implementation proven.

---

## Metadata

- **Generated by**: ANTIGRAVITY INFRA ARCHITECT (Oculus)
- **Audit Scope**: Scripts infrastructure + governance control-plane
- **Compliance**: SSOT-aligned per DOC-01, PHASES.md, QUALITY_GATES.md, SECURITY_POLICY.md, OPERATING_RULES.md
- **Evidence**: SHA256 hashes in `evidence_manifest.json`
- **Determinism**: Stable ordering (findings by ID, deliverables sorted)
