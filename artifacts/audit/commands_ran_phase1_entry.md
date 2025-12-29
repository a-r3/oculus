# Phase 1 Entry Proof Pack

- run_id: proofpack_phase1_entry_20251218_224018
- trace_id: f5be56c52cb0c052
- time_utc: 2025-12-18T22:40:18Z
- sot_path: ./docs/oculus/DOC-01 — SSOT Charter (Single Source of Truth Governance).md
- sot_sha256: fa1653f8d7c0168415571e9e61106e45f9e1229f86f05bdaa0f5a95c1bf1cea7

## Commands + Outputs

```bash
./scripts/verify_phase1_entry.sh "./docs/oculus/DOC-01 — SSOT Charter (Single Source of Truth Governance).md"
```
```
== Phase 1 Entry Audit Verification ==
run_id:   phase1entryverify_20251218_224018
trace_id: 2ccbc740bb3f7be9
time_utc: 2025-12-18T22:40:18Z
mode:     SAFE
sot_path: ./docs/oculus/DOC-01 — SSOT Charter (Single Source of Truth Governance).md
sot_sha256: fa1653f8d7c0168415571e9e61106e45f9e1229f86f05bdaa0f5a95c1bf1cea7

== Check required files exist ==
OK  artifacts/audit/phase1_entry_audit.md
OK  artifacts/audit/phase1_entry_audit.json
OK  artifacts/audit/phase1_entry_evidence_manifest.json
OK  docs/PHASE1_ENTRY_CHECKLIST.md

== Validate JSON parse ==
OK  JSON parse artifacts/audit/phase1_entry_audit.json
OK  JSON parse artifacts/audit/phase1_entry_evidence_manifest.json

== Semantic checks ==

== Verify evidence manifest hashes match filesystem ==
OK  Evidence manifest hashes match

== Re-run bootstrap verifier (recommended) ==
== Bootstrap Verification ==
run_id:   bootverify_20251218_224018
trace_id: 630bd952533bc301
time_utc: 2025-12-18T22:40:18Z
sot_path: ./docs/oculus/DOC-01 — SSOT Charter (Single Source of Truth Governance).md
sot_sha256: fa1653f8d7c0168415571e9e61106e45f9e1229f86f05bdaa0f5a95c1bf1cea7

== Check required files exist ==
OK  artifacts/sot/sot_index.json
OK  artifacts/sot/sot_index.md
OK  docs/ROADMAP.md
OK  docs/PHASES.md
OK  docs/TASKS.md
OK  docs/QUALITY_GATES.md
OK  docs/SECURITY_POLICY.md
OK  docs/OPERATING_RULES.md
OK  .antigravity/rules.md
OK  .antigravity/definitions/tool_allowlists.yaml
OK  .antigravity/definitions/finding_taxonomy.yaml
OK  .antigravity/definitions/audit_requirements.yaml

== Check docs have at least one H1 ==
OK  artifacts/sot/sot_index.md
OK  docs/ROADMAP.md
OK  docs/PHASES.md
OK  docs/TASKS.md
OK  docs/QUALITY_GATES.md
OK  docs/SECURITY_POLICY.md
OK  docs/OPERATING_RULES.md

== Validate sot_index.json ==
OK  JSON parse
OK  Required keys + SoT hash/path match
OK  Canonical JSON formatting (jq -S)

== Validate YAML files (basic) ==
OK  YAML parse .antigravity/definitions/tool_allowlists.yaml
OK  YAML parse .antigravity/definitions/finding_taxonomy.yaml
OK  YAML parse .antigravity/definitions/audit_requirements.yaml

== Check bootstrap scope (git optional) ==
WARN:  Not a git repo (or git missing); skipped bootstrap-scope diff checks.

== Verdict ==
WARN:  BOOTSTRAP_VERIFICATION: PASS_WITH_WARNINGS (warnings=1)

== Verdict ==
```
