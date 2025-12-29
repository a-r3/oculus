# GATE-REPORT-SCHEMA-0.1

**Version:** v0.1  
**Phase:** Phase 4  
**Status:** ACTIVE  
**Last Updated:** 2025-12-19

---

## Purpose

Defines the structure of the JSON output produced by the `oculus gate` command. This report serves as the authoritative record of a gate execution run, including verdicts, findings, and evidence.

## Schema Structure

The root object contains the following sections:

### 1. Metadata (`metadata`)

Details about the execution context.

| Field | Type | Description |
|---|---|---|
| `run_id` | string | Unique identifier for the run |
| `timestamp` | string (ISO8601) | Time of execution (UTC) |
| `phase_id` | string | Phase ID evaluated (e.g., "PHASE4") |
| `mode` | string | Execution mode ("entry" or "closeout") |
| `profile_path` | string | Path to the policy profile used |

### 2. Summary (`summary`)

High-level results.

| Field | Type | Description |
|---|---|---|
| `verdict` | string | Overall verdict (PASS, PASS_WITH_WARNINGS, BLOCKED, CRITICAL_VIOLATIONS) |
| `checks_total` | integer | Total checks executed |
| `checks_passed` | integer | Number of passing checks |
| `checks_failed` | integer | Number of failing checks |

### 3. Gates (`gates`)

Array of individual check results.

| Field | Type | Description |
|---|---|---|
| `check_id` | string | Unique Gate ID (e.g., "G-SSOT-EXISTS") |
| `check_type` | string | Type of check (e.g., "sot_exists") |
| `passed` | boolean | True if check passed |
| `severity` | string | Severity level (S0-S3) |
| `evidence` | string | Output or reason for result |
| `error_msg` | string (optional) | Internal error details if applicable |

### 4. Findings (`findings`)

Array of detailed findings for failed checks.

| Field | Type | Description |
|---|---|---|
| `id` | string | Check ID associated with finding |
| `severity` | string | Severity level |
| `title` | string | Descriptive title |
| `impact` | string | Impact description |
| `evidence` | string | Evidence snippet |
| `fix_steps` | array[string] | Steps to fix the issue |
| `remediation_steps` | array[string] | Enhanced remediation instructions |
| `evidence_paths` | array[string] (optional) | Paths to evidence files |
| `ssot_links` | array[string] (optional) | Links to SSOT requirements |

---

## Example Report

```json
{
  "metadata": {
    "run_id": "gate-PHASE4-entry-1734599999",
    "timestamp": "2025-12-19T09:16:23Z",
    "phase_id": "PHASE4",
    "mode": "entry",
    "profile_path": "phase_profiles/PHASE4.yaml"
  },
  "summary": {
    "verdict": "PASS_WITH_WARNINGS",
    "checks_total": 5,
    "checks_passed": 4,
    "checks_failed": 1
  },
  "gates": [
    {
      "check_id": "G-SSOT-EXISTS",
      "check_type": "sot_exists",
      "passed": true,
      "severity": "S0",
      "evidence": "SOT file exists: docs/DOC-01.md"
    },
    {
      "check_id": "G-OPTIONAL-FILE",
      "check_type": "file_exists",
      "passed": false,
      "severity": "S2",
      "evidence": "File not found: docs/OPTIONAL.md"
    }
  ],
  "findings": [
    {
      "id": "G-OPTIONAL-FILE",
      "severity": "S2",
      "title": "Check G-OPTIONAL-FILE failed",
      "impact": "Severity S2 violation",
      "evidence": "File not found: docs/OPTIONAL.md",
      "fix_steps": ["Create the optional file"],
      "remediation_steps": [
        "Create the optional file", 
        "Run ./scripts/phase_gate_audit.sh to verify fix"
      ]
    }
  ]
}
```
