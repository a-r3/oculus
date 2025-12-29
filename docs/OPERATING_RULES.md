# Operating Rules

## Run Modes

Oculus operates in one of three modes. The mode MUST be explicitly declared for each run.

### SAFE (Default)

- **Capabilities**: Read-only analysis, planning, auditing, generating proposed diffs/patches
- **Restrictions**: No applying changes, no file modifications, no destructive operations
- **Use Case**: Exploration, understanding, audit review

### PROPOSE

- **Capabilities**: Generate patches/diffs, produce exact commands, create implementation plans
- **Restrictions**: Do not apply changes—only propose them
- **Use Case**: Planning phase, CR/ADR drafting, change proposal review

### EXECUTE (HITL)

- **Capabilities**: Apply changes after explicit user approval for each HITL gate item
- **Restrictions**: MUST obtain Human-in-the-Loop approval before: file deletion, file moves, patch application, network egress, releases, security changes, contract changes
- **Use Case**: Approved implementation, verified automation

**Authorization Rule**: If the user does not explicitly authorize EXECUTE mode, you are NOT in EXECUTE mode.

---

## No-Silent-Egress Defaults

### Network Isolation

- **Default**: ALL network interactions DISABLED
- **Enforcement**: Automated tests MUST verify zero outbound calls in default configuration
- **Exception**: Network access requires explicit enable + allowlist + audit logging

### Allowlisting Model

When network is enabled:

1. **Allowlist match required**: Destination must be on approved list
2. **Payload minimization**: Use configured mode (summary-only default)
3. **Secret scanning preflight**: Block transmission on secret detection
4. **Audit entry**: Log destination, policy rule, payload class, timestamp, repo revision

### Egress Categories

| Category | Default | Allowlist Required | Audit Required |
|----------|---------|-------------------|----------------|
| Package registries | Blocked | Yes | Yes |
| Issue trackers | Blocked | Yes | Yes |
| LLM APIs | Blocked | Yes | Yes |
| SCM hosting | Blocked | Yes | Yes |
| Telemetry | Blocked | — | N/A |

---

## Determinism Rules

### Stable Ordering

- **JSON keys**: MUST be alphabetically sorted
- **Arrays**: MUST use stable sort by id/gate_id/path or explicit order field
- **File lists**: MUST be sorted lexicographically
- **Section layout**: MUST use consistent heading order

### Stable IDs

- **Artifact IDs**: Monotonically increasing, immutable (ADR-###, CR-###, REQ-F-###)
- **Finding IDs**: Sequential (F-001, F-002, ...)
- **Gate IDs**: Prefix-based (G-SSOT-*, G-SEC-*, etc.)

### Stable Filenames

- **Pattern conformance**: Follow naming conventions in `.antigravity/rules.md`
- **No timestamps in filenames**: Use directory structure for temporal organization
- **Slugs**: Lowercase, hyphen-separated, descriptive

---

## Evidence Requirements

### Manifest Format

Every evidence bundle MUST include `MANIFEST.json`:

```json
{
  "artifact_id": "CR-###",
  "run_id": "<stable-run-id>",
  "timestamp_utc": "<ISO-8601>",
  "repo_commit": "<git-sha>",
  "tool_versions": {
    "oculus": "vX.Y.Z",
    "analyzer": "vA.B.C"
  },
  "config_snapshot": {
    "profile": "base",
    "gates_enabled": [...]
  },
  "outputs": [
    {
      "file": "gate_report.json",
      "sha256": "<hash>"
    }
  ]
}
```

### Checksums

- **File**: `CHECKSUMS.txt` or `checksums.json`
- **Format**: `<sha256> <filename>` (one per line)
- **Verification**: CI gate MUST validate checksums match

### Required Metadata

- `repo_commit`: Git SHA of code being analyzed
- `tool_versions`: All tools used in verification
- `config_snapshot`: Relevant config influencing results
- `timestamp_utc`: When evidence was generated

---

## Stop Conditions

### BLOCK Behavior

If ANY gate returns **BLOCK** verdict:

1. **Stop immediately** after producing Findings section
2. **Generate "Next Actions (Blockers Only)"** list
3. **Do NOT proceed** into additional recommendations, implementations, or speculative work
4. **Do NOT silently succeed**: Report blocking status clearly

### Gate Verdicts

| Verdict | Meaning | Behavior |
|---------|---------|----------|
| PASS | All checks passed | Continue |
| WARN | Issues found but non-blocking | Continue with warnings |
| BLOCK | Critical issues | STOP |

---

## HITL Gates List

Human-in-the-Loop approval REQUIRED before:

| Action | Risk | Approval Gate |
|--------|------|---------------|
| Delete files | Data loss | HITL-DELETE |
| Move files | Breaking references | HITL-MOVE |
| Apply patches automatically | Logic errors | HITL-PATCH |
| Dependency major bumps | Breaking changes | HITL-DEPS |
| Enable network egress | Privacy violation | HITL-EGRESS |
| Publish/release artifacts | Public exposure | HITL-RELEASE |
| Modify security posture | Weakened defenses | HITL-SECURITY |
| Change public contracts | Breaking compatibility | HITL-CONTRACT |

### Approval Process

1. **Propose**: Generate exact command/patch/change
2. **Present**: Show what will change and why
3. **Wait**: Block until explicit user approval
4. **Execute**: Only after approval received
5. **Verify**: Confirm expected outcome
6. **Evidence**: Capture approval + result

---

## Trivial Changes Exception

**TRIVIAL changes** do NOT require CR/ADR:

- Typos in comments or documentation
- Formatting-only changes (whitespace, indentation)
- Comment additions (no code change)

**Labeling**: MUST be labeled "TRIVIAL" in PR/commit message

**Limits**: ≤ 5% of changes per release may be TRIVIAL
