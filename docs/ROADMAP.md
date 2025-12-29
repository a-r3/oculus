# Roadmap

**Derived from**: [DOC-13 — Delivery Plan & Roadmap, Appendix B](../docs/oculus/DOC-13%20—%20Delivery%20Plan%20&%20Roadmap%20(Milestones,%20Release%20Gates,%20Packaging).md)

---

## Milestone Timeline

Oculus is delivered through 9 milestones aligned to phases. Each milestone has explicit deliverables and exit criteria tied to quality gates.

---

## M0 — Foundations (SSOT + Scaffolding)

**Phase**: Phase 0

**Deliverables**:
- SSOT structure (`//ssot/`)
- Artifacts structure (`/artifacts/sot/`)
- Governance framework (`.antigravity/`)
- Core documentation (OPERATING_RULES, SECURITY_POLICY, QUALITY_GATES, PHASES, ROADMAP, TASKS)
- SSOT_INDEX.md listing all DOC-XX documents
- CI skeleton (baseline checks)

**Definition of Done**:
- G-SSOT-CONFLICT: PASS
- G-DETERMINISM: PASS (sot_index.json)
- SSOT checks baseline in CI
- Default no-egress test stub exists

**Timeline**: 1-2 days

---

## M1 — KG MVP (Index + Query)

**Phase**: Phase 1

**Deliverables**:
- Indexer creates KG snapshot for repo commit
- `oculus init`, `oculus index`, `oculus query` commands
- Fixture repos with golden outputs
- KG schema v0.1 documented

**Definition of Done**:
- G-DETERMINISM: PASS (KG tests)
- G-SCHEMA: PASS (schema versioning baseline)
- Incremental indexing working
- Query commands functional on fixtures

**Timeline**: 2-3 weeks

---

## M2 — Blast Radius + Report Contracts

**Phase**: Phase 2

**Deliverables**:
- `oculus blast-radius` with JSON schema
- Snapshot tests for blast outputs
- Explainability paths in reports

**Definition of Done**:
- G-DETERMINISM: PASS (blast radius reproducibility)
- G-SCHEMA: PASS (report schema stable)
- Snapshot suite passing

**Timeline**: 2 weeks

---

## M3 — TUI Cockpit MVP

**Phase**: Phase 2

**Deliverables**:
- `oculus view` TUI application
- Architecture view panel
- Chronoscope stub
- Invariants panel stub

**Definition of Done**:
- TUI core navigation test passes
- Performance baseline captured
- Keyboard bindings documented

**Timeline**: 2 weeks

---

## M4 — Verification Baseline (PBT + Evidence)

**Phase**: Phase 3

**Deliverables**:
- Invariant registry (INV-###) structure
- PBT generation/execution for MVP language
- Evidence writer + manifest
- Evidence bundles for sample tests

**Definition of Done**:
- G-EVIDENCE: PASS (bundles valid)
- G-DETERMINISM: PASS (PBT reproducible)
- Reproducible PBT failure replay demonstrated
- Evidence metadata completeness verified

**Timeline**: 3 weeks

---

## M5 — Gatekeeper (CI Boundary)

**Phase**: Phase 4

**Deliverables**:
- `oculus gate` command with PASS/WARN/BLOCK reporting
- Policy profiles system
- CI integration for at least one boundary (PR check)

**Definition of Done**:
- G-EVIDENCE: PASS (gatekeeper blocks missing evidence)
- G-SEC-NO-EGRESS: PASS (no-egress default proven)
- G-CI-READY: PASS
- Gate reports include remediation steps

**Timeline**: 2-3 weeks

---

## M6 — Archaeology Hardening (CTX + Significance)

**Phase**: Phase 5

**Deliverables**:
- Archaeology report generation
- CTX export to SSOT
- Chronoscope enriched view

**Definition of Done**:
- G-DETERMINISM: PASS (archaeology determinism)
- "Do Not Guess" compliance proven
- CTX notes properly linked to commits/issues

**Timeline**: 2 weeks

---

## M7 — Optional Integrations (Opt-in)

**Phase**: Phase 5

**Deliverables** (if scope approved):
- One issue tracker connector
- One PR host connector
- Caching layer
- Contract tests for connectors

**Definition of Done**:
- Connector contract tests pass
- Policy blocks disallowed calls
- G-SEC-NO-EGRESS still PASS with connectors disabled by default

**Timeline**: 2-3 weeks

---

## M8 — Release Hardening & Packaging

**Phase**: Phase 6

**Deliverables**:
- Packaging pipeline (at least one OS)
- Checksums + optional signing
- SBOM generation
- Vulnerability scan gates
- Migration docs
- Runbook drafts

**Definition of Done**:
- **ALL GATES PASS** (G-SSOT-CONFLICT, G-TRACEABILITY, G-SEC-NO-EGRESS, G-SECRETS, G-SCHEMA, G-DETERMINISM, G-EVIDENCE, G-CHANGE-CONTROL, G-CI-READY)
- Release checklist completed
- Packaging artifacts verified
- MVP end-to-end flows succeed on fixture repos

**Timeline**: 3-4 weeks

---

## Cumulative Timeline

**Optimistic**: 14-18 weeks (3.5-4.5 months)

**Realistic with buffer**: 18-24 weeks (4.5-6 months)

**Note**: Timelines depend on team size, part-time vs full-time, and scope adjustments

---

## Release Gates (Minimum for MVP)

All releases MUST pass:

### Functional
- Index/query/blast/view/verify/gate flows succeed on fixture repos

### Determinism
- Snapshot suites stable
- Reproducibility tests passing

### Security
- No-egress default (automated test)
- Secret scan preflight blocks (zero secrets in reports)

### Evidence
- Evidence manifests generated
- Evidence referenced by gate decisions
- Checksums valid

### Docs
- DOC-01 through DOC-07 reviewed
- SSOT_INDEX updated
- Templates present and valid

---

## Scope Control

### MVP Scope Lock

**In-Scope (MVP)**:
- Core CLI (init, index, query, blast-radius, verify, gate, view)
- KG for at least one language (MVP language TBD per OQ-007)
- Local-only operation (no connectors required)
- Deterministic outputs
- Policy/gatekeeper baseline
- Evidence capture

**Out-of-Scope (MVP)**:
- Multi-language support (v1 goal)
- Formal methods integration (optional, post-MVP)
- Plugin system (v1 goal)
- Advanced LLM features (post-MVP)
- Windows support (may defer to v1)

### Scope Change Process

- Scope additions require CR-###
- Scope reductions require CR-### + stakeholder approval
- Roadmap changes update this document + trigger re-approval

---

## Risk-Driven Adjustments

### Known Risks Impacting Timeline

| Risk | Impact | Mitigation |
|------|--------|------------|
| Performance issues on large repos | M1/M2 delay | Early benchmarks, limited scope repos for MVP |
| PBT complexity for MVP language | M4 delay | Choose PBT-friendly language, reduce property count |
| CI integration platform diversity | M5 delay | Start with one platform (GitHub Actions or GitLab CI) |
| Connector security/privacy gaps | M7 delay or cut | Make M7 optional, ship without connectors if needed |

### Checkpoint Reviews

**After M1**: Assess KG performance, adjust language scope if needed

**After M4**: Assess PBT feasibility, decide if formal methods needed

**Before M7**: Go/no-go decision on connectors based on M6 state

**Before M8**: Final security audit, decide release readiness

---

## Post-MVP Roadmap (v1 Targets)

- Multi-language support (Go, Python, JavaScript, Rust)
- Plugin architecture
- Advanced archaeology (inline comments with provenance)
- Diagram authority enforcement (strict mode)
- Optional formal methods integration
- Windows packaging
- Enhanced TUI (interactive graph editing)
- Performance optimization for monorepos

---

## Success Criteria

### MVP Success

- At least one production user adopts Oculus
- Evidence of "productive friction" working (users catching issues pre-merge)
- No P0/P1 security issues in first 90 days
- Determinism maintained across releases

### V1 Success

- Multi-language support proven
- Plugin ecosystem emerging
- Enterprise adoption (≥3 organizations)
- Community contributions (if OSS)
