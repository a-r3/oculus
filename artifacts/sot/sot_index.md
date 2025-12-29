# SoT Index (Human-Readable)

Generated from: `docs/oculus/DOC-01 — SSOT Charter (Single Source of Truth Governance).md`

**SHA256**: `fa1653f8d7c0168415571e9e61106e45f9e1229f86f05bdaa0f5a95c1bf1cea7`

**Parsed At**: 2025-12-19T01:28:07Z

---

## Constraints

The following hard constraints are derived from the SoT and must be enforced:

1. SoT supremacy: SoT overrides everything; conflicts are defects
2. No implementation of product logic, runtime features, or business capabilities during bootstrap
3. Determinism: stable ordering, stable filenames, stable section layout; JSON keys sorted
4. Evidence-based work: cite exact paths + line ranges for claims
5. Safety: no destructive actions; no network egress; no secrets in outputs
6. Change Control ready: CR/ADR hooks and indexes must be established
7. No-silent-egress default: all network interactions disabled by default
8. Offline-first: must work without network access
9. Local-first: enterprise-friendly, privacy and auditability
10. Correctness over speed: anti-speed CLI/TUI agent

---

## Phases

| Phase ID | Name | Entry Gates | Exit Criteria |
|----------|------|-------------|---------------|
| PHASE-0 | SSOT + scaffolding | None | SSOT checks in CI, no-egress test stub exists |
| PHASE-1 | KG + core CLI | G-SSOT-CONFLICT, G-DETERMINISM | KG determinism tests passing, schema versioning in place |
| PHASE-2 | Blast radius + TUI | G-DETERMINISM, G-SCHEMA | Blast radius reproducibility, report schema stable |
| PHASE-3 | Verification (PBT) + evidence | G-DETERMINISM, G-SCHEMA | Reproducible PBT replay, evidence metadata complete |
| PHASE-4 | Gatekeeper + CI integration | G-EVIDENCE, G-DETERMINISM | Gatekeeper blocks missing evidence, no-egress proven |
| PHASE-5 | Optional integrations + archaeology hardening | G-EVIDENCE, G-SEC-NO-EGRESS | Archaeology determinism, Do Not Guess compliance |
| PHASE-6 | Hardening + packaging + release | G-DETERMINISM, G-EVIDENCE, G-SEC-NO-EGRESS | Release gate checklist passes |

---

## Gates

| Gate ID | Description | Blocking | Evidence Expected |
|---------|-------------|----------|-------------------|
| G-SSOT-CONFLICT | SoT contradictions detected | ✓ | Conflict report with artifact paths and precedence violations |
| G-TRACEABILITY | REQ/ADR/CR linkage missing | ✓ | PR-to-SSOT linkage validation report |
| G-SEC-NO-EGRESS | No-egress default proven | ✓ | Network capture showing zero outbound requests in default mode |
| G-SECRETS | No secret leakage detected | ✓ | Secret scan report showing no matches |
| G-SCHEMA | Schema/versioning discipline maintained | ✓ | Schema version validation report, migration tests passing |
| G-DETERMINISM | Determinism maintained for stable outputs/contracts | ✓ | Snapshot test results showing no drift |
| G-EVIDENCE | Evidence manifest/checksums present for verification claims | ✓ | Evidence bundle validation report |
| G-CHANGE-CONTROL | CR/ADR required where applicable | ✓ | Change classification report showing CR/ADR coverage |
| G-CI-READY | CI checks passing | — | CI pipeline results |

---

## Policies

| Policy ID | Rule | Enforcement |
|-----------|------|-------------|
| POL-001 | SoT precedence: ADR > REQ > PRD > SOW > Code | CI gate + manual review |
| POL-002 | ADR required for architectural decisions with cross-module impact | CI gate |
| POL-003 | CR required for changes to public APIs/CLIs, data schemas, persistence formats, graph schema, verification policies, security posture | CI gate |
| POL-004 | PR must reference at least one SSOT artifact (REQ/ADR/CR) unless TRIVIAL | CI gate |
| POL-005 | Verification evidence stored at /ssot/evidence/<yyyy-mm-dd>/<artifact_id>/<run_id>/ with MANIFEST.json and checksums | Storage requirement |
| POL-006 | 100% of approved SSOT artifacts immutable except via CR-### | Immutability requirement |
| POL-007 | ≥ 95% of merged PRs per release must link to at least one SSOT artifact | Automated check |
| POL-008 | No-silent-egress: default config yields zero outbound calls | Automated test |
| POL-009 | Determinism: stable ordering, stable IDs, stable section layout, JSON keys sorted | Automated test + CI gate |
| POL-010 | Schema changes require version bump, SCHEMA_REGISTRY update, snapshots/fixtures updates, CR-### | CI gate |
| POL-011 | HITL approval required for: delete/move files, apply patches, dependency major bumps, enable network egress, publish/release, modify security posture, change public contracts | Process requirement |

---

## Contracts (Public Surface)

| Contract ID | Type | Description |
|-------------|------|-------------|
| CLI-001 | cli | Stable exit codes: 0 success, non-zero for validation errors, policy blocks, runtime failures |
| OUTPUT-001 | output_format | Machine-readable reports (blast radius, gate, verify) support JSON with schema versioning |
| SCHEMA-001 | schema | KG schema versioning with migration tooling |
| TUI-001 | tui | Keyboard-first navigation with documented keybindings |

---

## Open Questions

| OQ ID | Question |
|-------|----------|
| OQ-001 | SSOT Hosting & Access Model: Will SSOT live only in-repo, or also be mirrored to an internal portal/wiki for read-only browsing? |
| OQ-002 | Evidence Storage Location for Enterprises: Should evidence be committed to git, stored as CI artifacts, or both (hybrid) for large binaries? |
| OQ-003 | Required Tooling for CI SSOT Checks: What is the minimal CI environment assumed (GitHub Actions, GitLab CI, self-hosted)? |
| OQ-004 | Compliance Targets: Are there explicit regulatory frameworks (e.g., SOC2, ISO 27001) that must shape SSOT retention and approvals? |
| OQ-005 | Authoritative Diagram Definition: Which diagrams are legally/operationally binding, and which are informational? |
| OQ-006 | MVP OS targets: Linux vs macOS primary; Windows timing (v1?)? |
| OQ-007 | MVP language ecosystem(s): Which language(s) will be first-class for parsing and PBT? |
| OQ-008 | Connector inclusion in MVP: Do we ship without connectors in MVP to reduce risk, or include one issue+PR connector? |
| OQ-009 | Distribution model: Open-source vs commercial; how this affects packaging and signing? |
| OQ-010 | Single-repo vs multi-repo SSOT: Do we keep SSOT within product repo only, or separate governance repo? |
| OQ-011 | Evidence retention default: How long evidence bundles are retained locally vs CI artifacts? |
| OQ-012 | CODEOWNERS policy: Which teams must approve changes to each SSOT subtree? |
| OQ-013 | Contribution model: Open-source contributors vs internal only; impact on review requirements and signing? |
| OQ-014 | Release cadence expectation: Is release cadence monthly, quarterly, or event-driven? |
| OQ-015 | Where diagnostics bundles are stored/shared: Local file only, or optional secure upload endpoint for enterprise support? |
| OQ-016 | Reference machine class: What is the baseline hardware/OS to bind performance requirements? |
| OQ-017 | Diagram authority scope: Are diagrams enforcement-only for module dependencies, or also data flows and service calls? |

---

## Traceability Requirements

- **REQ to Tests Expected**: Yes
- **ADR Required**: Yes (for architectural decisions with cross-module impact)
- **CR Required**: Yes (for changes to public APIs/CLIs, schemas, policies, security posture)
