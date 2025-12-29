# Phase 0 Proof Pack

- run_id: proofpack_bootstrap_20251218_224017
- trace_id: 0ffc17e409468e6d
- time_utc: 2025-12-18T22:40:17Z
- sot_path: ./docs/oculus/DOC-01 — SSOT Charter (Single Source of Truth Governance).md
- sot_sha256: fa1653f8d7c0168415571e9e61106e45f9e1229f86f05bdaa0f5a95c1bf1cea7

## Commands + Outputs

```bash
./scripts/verify_bootstrap.sh "./docs/oculus/DOC-01 — SSOT Charter (Single Source of Truth Governance).md"
```
```
== Bootstrap Verification ==
run_id:   bootverify_20251218_224017
trace_id: 85e63c3a9ca7a364
time_utc: 2025-12-18T22:40:17Z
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

== Verdict ==
```

```bash
sha256sum "./docs/oculus/DOC-01 — SSOT Charter (Single Source of Truth Governance).md"
sha256sum artifacts/sot/sot_index.json
jq -S . artifacts/sot/sot_index.json | sha256sum
```
```
fa1653f8d7c0168415571e9e61106e45f9e1229f86f05bdaa0f5a95c1bf1cea7  ./docs/oculus/DOC-01 — SSOT Charter (Single Source of Truth Governance).md
a4956ae0f2cc793e8687d4559fb604c8d72c30aa6c18cc11c9d08025b6a9ea54  artifacts/sot/sot_index.json
a4956ae0f2cc793e8687d4559fb604c8d72c30aa6c18cc11c9d08025b6a9ea54  -
```

