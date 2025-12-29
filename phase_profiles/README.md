# Phase Profiles — Schema Documentation

## Overview

Phase profiles define the entry and exit criteria for each development phase in Oculus. They are consumed by `scripts/phase_gate_audit.sh` to dynamically execute governance checks without hardcoding gate logic.

**Location**: `phase_profiles/`  
**Format**: YAML  
**Naming**: `PHASE<N>.yaml` (e.g., `PHASE0.yaml`, `PHASE1.yaml`)  
**Base**: `base.yaml` contains common configuration inherited by all phases

---

## Schema Definition

### Top-Level Structure

```yaml
version: 1                    # REQUIRED. Schema version (currently always 1)
phase_id: PHASE1              # REQUIRED. Phase identifier matching filename
description: "..."            # REQUIRED. Human-readable phase purpose

common:                       # OPTIONAL. Common configuration
  required_roots: [...]       # List of required repository root directories
  evidence_hash: sha256       # Hash algorithm for evidence (default: sha256)

modes:                        # REQUIRED. Entry and/or closeout mode definitions
  entry:                      # OPTIONAL. Entry audit configuration
    ...                       # See "Mode Structure" below
  closeout:                   # OPTIONAL. Closeout audit configuration
    ...                       # See "Mode Structure" below
```

### Mode Structure

Each mode (`entry` or `closeout`) has:

```yaml
mode_name:                    # "entry" or "closeout"
  inherit_from: entry         # OPTIONAL. Inherit checks from another mode
  
  required_dirs:              # OPTIONAL. Directories that MUST exist
    - ssot
    - .antigravity
  
  required_files:             # OPTIONAL. Files that MUST exist
    - artifacts/sot/sot_index.json
    - docs/PHASES.md
  
  optional_files_exist:       # OPTIONAL. Files checked but not required
    - docs/STATUS.md
  
  checks:                     # REQUIRED. List of typed checks to execute
    - id: G-UNIQUE-ID             # REQUIRED. Gate ID (e.g., G-SSOT-EXISTS)
      type: check_type            # REQUIRED. See "Check Types" below
      severity_on_fail: S0|S1|S2|S3  # REQUIRED. Severity if check fails
      ssot_basis: "REQ-F-001"     # OPTIONAL. SSOT reference justifying this gate
      evidence_paths:             # OPTIONAL. Expected evidence outputs
        - "artifacts/audit/.../some_report.json"
      # Type-specific fields (see "Check Types")
```

---

## Check Types

### 1. `sot_exists`

Verifies Single Source of Truth file exists and is readable.

**Fields**:
- None (uses `$SOT_PATH` from script arguments)

**Example**:
```yaml
- id: G-SSOT-PATH-EXISTS
  type: sot_exists
  severity_on_fail: S0
  ssot_basis: "REQ-F-001 from DOC-01"
```

---

### 2. `yaml_parse`

Validates YAML files are parseable.

**Fields**:
- `files`: List of YAML file paths (relative to repo root)

**Example**:
```yaml
- id: G-YAML-PARSE
  type: yaml_parse
  files:
    - .antigravity/definitions/tool_allowlists.yaml
    - phase_profiles/base.yaml
  severity_on_fail: S1
```

---

### 3. `json_parse`

Validates JSON files are parseable.

**Fields**:
- `files`: List of JSON file paths

**Example**:
```yaml
- id: G-JSON-PARSE
  type: json_parse
  files:
    - artifacts/sot/sot_index.json
  severity_on_fail: S1
```

---

### 4. `json_canonical_jq`

Ensures JSON files are canonically formatted (sorted keys via `jq -S`).

**Fields**:
- `files`: List of JSON file paths

**Example**:
```yaml
- id: G-JSON-CANONICAL
  type: json_canonical_jq
  files:
    - artifacts/sot/sot_index.json
  severity_on_fail: S2
```

---

### 5. `md_has_h1`

Checks Markdown files have at least one H1 header (`# ...`).

**Fields**:
- `files`: List of Markdown file paths

**Example**:
```yaml
- id: G-MD-HAS-H1
  type: md_has_h1
  files:
    - docs/PHASES.md
    - docs/QUALITY_GATES.md
  severity_on_fail: S2
```

---

### 6. `cmd`

Executes an external command and checks its exit code and/or output.

**Fields**:
- `cmd`: Command string to execute (must be allowlisted in `phase_gate_audit.sh`)
- `expected_rc`: Expected exit code (default: 0)
- `expect_stdout_regex`: Optional regex to match against stdout
- `expect_stderr_regex`: Optional regex to match against stderr

**Example**:
```yaml
- id: G-BOOTSTRAP-VERIFY
  type: cmd
  cmd: ./scripts/verify_bootstrap.sh "$SOT"
  expected_rc: 0
  expect_stdout_regex: "BOOTSTRAP_VERIFICATION:\\s+PASS"
  severity_on_fail: S1
  ssot_basis: "Phase 0 exit criteria from PHASES.md"
```

**Security Note**: Commands are allowlisted to prevent arbitrary code execution. Safe commands include:
- Local scripts: `./scripts/*.sh`
- Safe tools: `bash`, `python3`, `jq`, `sha256sum`, `grep`, `find`, `wc`, `cat`, etc.

---

### 7. `file_exists`

Simple check for file/directory existence (non-required; logs finding if missing).

**Fields**:
- `path`: File or directory path

**Example**:
```yaml
- id: G-STATUS-FILE-EXISTS
  type: file_exists
  path: docs/STATUS.md
  severity_on_fail: S3
```

---

## Severity Levels

| Severity | Meaning | Impact |
|----------|---------|--------|
| **S0** | Critical | SoT contradiction, security risk, data loss risk; BLOCKS phase |
| **S1** | High | Missing required deliverable, broken CI, unreproducible evidence; BLOCKS phase |
| **S2** | Medium | Partial gap, non-blocking policy issue, missing optional docs; WARNS but allows progression |
| **S3** | Low | Style, minor docs, informational; minimal impact |

**Verdict Calculation**:
- Any S0 → `CRITICAL_VIOLATIONS` (exit 2)
- Any S1 → `BLOCKED` (exit 2)
- Only S2/S3 → `COMPLIANT` or `PASS_WITH_WARNINGS` (exit 0 or 1)

---

## Inheritance

Use `inherit_from: <mode_name>` to reuse checks from another mode within the same profile.

**Example**:
```yaml
modes:
  entry:
    required_files:
      - artifacts/sot/sot_index.json
    checks:
      - id: G-SSOT-EXISTS
        type: sot_exists
        severity_on_fail: S0
  
  closeout:
    inherit_from: entry       # Inherit entry's files + checks
    required_files:
      - artifacts/audit/PHASE0/closeout_report.md  # Add closeout-specific file
    checks:
      - id: G-CLOSEOUT-JSON
  
        type: json_parse
        files: [artifacts/audit/PHASE0/closeout_report.json]
        severity_on_fail: S1
```

**Behavior**:
- `required_files` are merged (union)
- `checks` are appended (closeout gets entry checks + closeout-specific checks)

---

## Evidence Paths

Each check can specify `evidence_paths` to document expected evidence outputs. This helps with:
1. Audit trail documentation
2. Automated evidence collection
3. G-EVIDENCE gate validation

**Example**:
```yaml
- id: G-PHASE0-BOOTSTRAP
  type: cmd
  cmd: ./scripts/verify_bootstrap.sh "$SOT"
  expected_rc: 0
  severity_on_fail: S1
  evidence_paths:
    - "artifacts/phase0/bootstrap_report.md"
    - "artifacts/phase0/bootstrap_evidence_manifest.json"
```

---

## Validation

### Validating a Profile

```bash
# Parse YAML to ensure it's valid
python3 -c "import yaml; yaml.safe_load(open('phase_profiles/PHASE1.yaml'))"

# Validate against schema (future: formal JSON Schema validation)
./scripts/validate_phase_profile.sh phase_profiles/PHASE1.yaml
```

### Common Errors

1. **Missing required fields**: `version`, `phase_id`, `description`, `modes`
2. **Invalid check type**: Unknown type in `checks[].type`
3. **Missing severity**: `severity_on_fail` not specified
4. **Duplicate gate IDs**: Multiple checks with same `id` value

---

## Complete Example

```yaml
version: 1
phase_id: PHASE1
description: "Phase 1: KG + Core CLI entry and closeout gates"

common:
  required_roots:
    - ssot
    - .antigravity
    - docs
  evidence_hash: sha256

modes:
  entry:
    required_files:
      - artifacts/sot/sot_index.json
      - .antigravity/rules.md
      - docs/PHASE1_ENTRY_CHECKLIST.md
    
    checks:
      - id: G-SSOT-PATH-EXISTS
        type: sot_exists
        severity_on_fail: S0
        ssot_basis: "REQ-F-001 from DOC-01"
      
      - id: G-PHASE0-BOOTSTRAP-STILL-PASS
        type: cmd
        cmd: ./scripts/verify_bootstrap.sh "$SOT"
        expected_rc: 0
        expect_stdout_regex: "BOOTSTRAP_VERIFICATION:\\s+PASS"
        severity_on_fail: S1
        ssot_basis: "Phase 0 must remain valid (PHASES.md)"
        evidence_paths:
          - "artifacts/phase0/bootstrap_report.md"
      
      - id: G-YAML-DEFINITIONS
        type: yaml_parse
        files:
          - .antigravity/definitions/tool_allowlists.yaml
          - .antigravity/definitions/finding_taxonomy.yaml
        severity_on_fail: S1
  
  closeout:
    inherit_from: entry
    required_files:
      - artifacts/audit/PHASE1/closeout_audit.md
      - artifacts/audit/PHASE1/closeout_audit.json
      - ssot/schemas/kg_schema_v0.1.md
    
    checks:
      - id: G-KG-SCHEMA-EXISTS
        type: file_exists
        path: ssot/schemas/kg_schema_v0.1.md
        severity_on_fail: S1
        ssot_basis: "Phase 1 KG schema deliverable (PHASES.md)"
      
      - id: G-CLOSEOUT-JSON-VALID
        type: json_parse
        files:
          - artifacts/audit/PHASE1/closeout_audit.json
          - artifacts/audit/PHASE1/closeout_evidence_manifest.json
        severity_on_fail: S1
```

---

## Future Enhancements

1. **JSON Schema**: Formal validation via `.schema/phase_profile.schema.json`
2. **Custom check types**: Extensible check type registry
3. **Parameterized checks**: Variable substitution in check fields
4. **Conditional checks**: Execute checks based on environment/profile flags
5. **Check dependencies**: Define execution order and dependencies between checks

---

## References

- **SSOT**: [DOC-01 — SSOT Charter](../docs/oculus/DOC-01%20—%20SSOT%20Charter%20(Single%20Source%20of%20Truth%20Governance).md)
- **Phases**: [PHASES.md](../docs/PHASES.md)
- **Quality Gates**: [QUALITY_GATES.md](../docs/QUALITY_GATES.md)
- **Phase Gate Runner**: [scripts/phase_gate_audit.sh](../scripts/phase_gate_audit.sh)

---

**Last Updated**: 2025-12-19  
**Schema Version**: 1  
**Maintainer**: Infrastructure Team
