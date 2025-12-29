# SSOT Index

**Purpose**: Master registry of all Single Source of Truth artifacts for the Oculus project.

**Last Updated**: 2025-12-19T01:10:00Z

---

## Document Catalog (DOC-XX)

All 20 foundational documents are located in `/docs/oculus/`:

| ID | Title | Status | Owner | Last Updated (UTC) | Path |
|----|-------|--------|-------|-------------------|------|
| DOC-01 | SSOT Charter (Single Source of Truth Governance) | Draft | Documentation Architect | 2025-12-18T00:00:00Z | [docs/oculus/DOC-01](../docs/oculus/DOC-01%20—%20SSOT%20Charter%20(Single%20Source%20of%20Truth%20Governance).md) |
| DOC-02 | Statement of Work (SOW) | Draft | Program Manager | 2025-12-18T00:00:00Z | [docs/oculus/DOC-02](../docs/oculus/DOC-02%20—%20Statement%20of%20Work%20(SOW).md) |
| DOC-03 | SSOT Structure & Lifecycle | Draft | Documentation Architect | 2025-12-18T00:00:00Z | [docs/oculus/DOC-03](../docs/oculus/DOC-03%20—%20SSOT%20Structure%20&%20Lifecycle%20(Artifact%20Types,%20Statuses,%20Update%20Rules).md) |
| DOC-04 | Product Requirements Document (PRD) | Draft | Product Owner | 2025-12-18T00:00:00Z | [docs/oculus/DOC-04](../docs/oculus/DOC-04%20—%20Product%20Requirements%20Document%20(PRD).md) |
| DOC-05 | Requirements Catalog (Functional + Non-Functional) | Draft | Engineering Lead | 2025-12-18T00:00:00Z | [docs/oculus/DOC-05](../docs/oculus/DOC-05%20—%20Requirements%20Catalog%20(Functional%20+%20Non-Functional,%20IDs,%20Budgets).md) |
| DOC-06 | Acceptance & Test Strategy | Draft | QA Lead | 2025-12-18T00:00:00Z | [docs/oculus/DOC-06](../docs/oculus/DOC-06%20—%20Acceptance%20&%20Test%20Strategy.md) |
| DOC-07 | Architecture Overview | Draft | Tech Lead / Architect | 2025-12-18T00:00:00Z | [docs/oculus/DOC-07](../docs/oculus/DOC-07%20—%20Architecture%20Overview%20(System%20Decomposition%20&%20Contracts).md) |
| DOC-08 | Knowledge Graph Design | Draft | Tech Lead / Architect | 2025-12-18T00:00:00Z | [docs/oculus/DOC-08](../docs/oculus/DOC-08%20—%20Knowledge%20Graph%20Design%20(Schema,%20Storage,%20Queries,%20Blast%20Radius).md) |
| DOC-09 | Temporal & Archaeology Subsystem | Draft | Tech Lead | 2025-12-18T00:00:00Z | [docs/oculus/DOC-09](../docs/oculus/DOC-09%20—%20Temporal%20&%20Archaeology%20Subsystem%20(Provenance,%20"Why",%20Memory).md) |
| DOC-10 | Correctness & Verification Subsystem | Draft | QA Lead | 2025-12-18T00:00:00Z | [docs/oculus/DOC-10](../docs/oculus/DOC-10%20—%20Correctness%20&%20Verification%20Subsystem%20(Invariants,%20PBT,%20Formal%20Methods,%20Gatekeeper).md) |
| DOC-11 | Data & Integrations | Draft | Engineering Lead | 2025-12-18T00:00:00Z | [docs/oculus/DOC-11](../docs/oculus/DOC-11%20—%20Data%20&%20Integrations%20(Connectors,%20Artifact%20Models,%20Offline%20Sync).md) |
| DOC-12 | Security, Privacy & Compliance | Draft | Security Lead | 2025-12-18T00:00:00Z | [docs/oculus/DOC-12](../docs/oculus/DOC-12%20—%20Security,%20Privacy%20&%20Compliance%20(Local-First,%20No-Silent-Egress,%20Auditability).md) |
| DOC-13 | Delivery Plan & Roadmap | Draft | Delivery Lead | 2025-12-18T00:00:00Z | [docs/oculus/DOC-13](../docs/oculus/DOC-13%20—%20Delivery%20Plan%20&%20Roadmap%20(Milestones,%20Release%20Gates,%20Packaging).md) |
| DOC-14 | Operating Model (Org, Workflow, Quality Gates) | Draft | SRE Lead | 2025-12-18T00:00:00Z | [docs/oculus/DOC-14](../docs/oculus/DOC-14%20—%20Operating%20Model%20(Org,%20Workflow,%20Quality%20Gates).md) |
| DOC-15 | Runbooks (Operational Procedures) | Draft | SRE Lead | 2025-12-18T00:00:00Z | [docs/oculus/DOC-15](../docs/oculus/DOC-15%20—%20Runbooks%20(Operational%20Procedures).md) |
| DOC-16 | Incident Playbooks | Draft | SRE + Security | 2025-12-18T00:00:00Z | [docs/oculus/DOC-16](../docs/oculus/DOC-16%20—%20Incident%20Playbooks%20(Security,%20Data%20Integrity,%20Reliability%20Incidents).md) |
| DOC-17 | Change Control Playbook | Draft | Documentation Owner | 2025-12-18T00:00:00Z | [docs/oculus/DOC-17](../docs/oculus/DOC-17%20—%20Change%20Control%20Playbook%20(CR／ADR／Schema／Policy%20Changes).md) |
| DOC-18 | SSOT Index & Artifact Structure | Draft | Documentation Owner | 2025-12-18T00:00:00Z | [docs/oculus/DOC-18](../docs/oculus/DOC-18%20—%20SSOT%20Index%20&%20Artifact%20Structure%20(Repo%20Layout,%20Templates,%20Lifecycle).md) |
| DOC-19 | Plugin & Extensibility Architecture | Draft | Tech Lead | 2025-12-18T00:00:00Z | [docs/oculus/DOC-19](../docs/oculus/DOC-19%20—%20Plugin%20&%20Extensibility%20Architecture%20(Capabilities,%20Isolation,%20Versioning).md) |
| DOC-20 | User Experience & Command Surface | Draft | Product + UX | 2025-12-18T00:00:00Z | [docs/oculus/DOC-20](../docs/oculus/DOC-20%20—%20User%20Experience%20&%20Command%20Surface%20(CLI／TUI%20Spec,%20Report%20Contracts,%20UX%20Gates).md) |

---

## Architecture Decision Records (ADR-###)

**Index**: [architecture/ADR_INDEX.md](architecture/ADR_INDEX.md)

**Total ADRs**: 2 (Proposed)

- **ADR-001:** [Implementation Language and OS Targets](architecture/ADR-001-implementation-language-and-os-targets.md) — Go + Linux/macOS
- **ADR-002:** [CI Platform Selection](architecture/ADR-002-ci-platform-selection.md) — GitHub Actions

---

## Change Requests (CR-###)

**Index**: [change_control/CR_INDEX.md](change_control/CR_INDEX.md)

Currently empty (Phase 0 bootstrap). CRs will be created for governed changes.

---

## Context Notes (CTX-###)

**Directory**: [context/](context/)

Currently empty. CTX notes will be generated during Phase 5 (Archaeology).

---

## Invariants (INV-###)

**Index**: [invariants/INV_INDEX.md](invariants/INV_INDEX.md)

**Total Invariants**: 5 (Phase 3 complete)

- **INV-001:** [No Silent Egress](invariants/INV-001-no-silent-egress.md) — Zero network egress in default mode
- **INV-002:** [Determinism](invariants/INV-002-determinism.md) — Stable, reproducible outputs
- **INV-003:** [Schema Versioning](invariants/INV-003-schema-versioning.md) — Backward-compatible schema evolution
- **INV-004:** [Evidence Completeness](invariants/INV-004-evidence-completeness.md) — MANIFEST.json + CHECKSUMS for all verification runs
- **INV-005:** [Traceability](invariants/INV-005-traceability.md) — REQ/ADR/CR linkage for all changes

All invariants: **Approved** (2025-12-19T04:24:00Z)

---

## Specifications (SPEC-###)

**Directory**: [specs/](specs/)

Currently empty.

---

## Schemas

**Registry**: [schemas/SCHEMA_REGISTRY.md](schemas/SCHEMA_REGISTRY.md)

Currently empty (Phase 0). Schemas will be defined starting Phase 1.

---

## Tests

**Index**: [tests/TEST_INDEX.md](tests/TEST_INDEX.md)

Currently empty. Tests will be added during implementation phases.

---

## Evidence Bundles

**Storage**: [evidence/](evidence/)

Evidence bundles will be stored under `/ssot/evidence/<YYYY-MM-DD>/<artifact_id>/<run_id>/`

Currently empty. Evidence will be generated during verification runs.

---

## Governance Artifacts

| Artifact | Location | Purpose |
|----------|----------|---------|
| Governance Rules | [../.antigravity/rules.md](../.antigravity/rules.md) | SoT location, precedence, change control triggers |
| Tool Allowlists | [../.antigravity/definitions/tool_allowlists.yaml](../.antigravity/definitions/tool_allowlists.yaml) | Sandbox tool policy |
| Finding Taxonomy | [../.antigravity/definitions/finding_taxonomy.yaml](../.antigravity/definitions/finding_taxonomy.yaml) | Severity levels (S0-S3) |
| Audit Requirements | [../.antigravity/definitions/audit_requirements.yaml](../.antigravity/definitions/audit_requirements.yaml) | Required audits and evidence |
| Base Profile | [../.antigravity/profiles/base.yaml](../.antigravity/profiles/base.yaml) | Default policy profile |
| SoT Index (JSON) | [../artifacts/sot/sot_index.json](../artifacts/sot/sot_index.json) | Deterministic parsed SoT |
| SoT Index (MD) | [../artifacts/sot/sot_index.md](../artifacts/sot/sot_index.md) | Human-readable SoT |
| Operating Rules | [../docs/OPERATING_RULES.md](../docs/OPERATING_RULES.md) | Run modes, HITL gates, determinism |
| Security Policy | [../docs/SECURITY_POLICY.md](../docs/SECURITY_POLICY.md) | Secrets, allowlists, no-egress |
| Quality Gates | [../docs/QUALITY_GATES.md](../docs/QUALITY_GATES.md) | Gate table and evidence |
| Phases | [../docs/PHASES.md](../docs/PHASES.md) | Phase 0-6 definitions |
| Roadmap | [../docs/ROADMAP.md](../docs/ROADMAP.md) | Milestones M0-M8 |
| Tasks | [../docs/TASKS.md](../docs/TASKS.md) | Task backlog (30+ tasks) |

---

## Statistics

- **Total DOC artifacts**: 20
- **Total ADRs**: 2 (Proposed)
- **Total CRs**: 0 (Phase 0)
- **Total CTX**: 0 (Phase 0)
- **Total INV**: 5 (Phase 3 complete)
- **Total SPEC**: 0 (Phase 0)
- **Governance artifacts created**: 13

---

## Next Steps

1. ✅ Complete Phase 0 exit criteria verification
2. ✅ Begin Phase 1: ADR-001 (language/OS) and ADR-002 (CI platform) created
3. ✅ Define KG schema v0.1 in SCHEMA_REGISTRY (complete)
4. ✅ Phase 1-2 implementation complete
5. ✅ Phase 3 complete: Invariants + PBT infrastructure
6. **Next:** Begin Phase 4: Gatekeeper + CI Integration
