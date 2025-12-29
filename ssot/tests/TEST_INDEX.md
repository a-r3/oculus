# Test Index

**Purpose**: Inventory of test suites and verification artifacts

---

## Test Suites

### Phase 1 Tests

| ID | Title | Type | Status | Document |
|----|-------|------|--------|----------|
| TC-001 | KG Index Snapshot Determinism | Integration/Snapshot | Draft | [TC-001](file:///home/oem/Documents/Projects/Docs/Oculus/ssot/tests/TC-001-kg-index-snapshot-determinism.md) |

### Phase 3 Tests — PBT Infrastructure

**Status**: ✅ Implemented (2025-12-19)

**Components**:
- **Scaffolding Generator**: `pkg/pbt/generator/` — Generates PBT test templates
- **Execution Engine**: `pkg/pbt/executor/` — Runs PBT suites with seed control and evidence capture
- **Evidence Manager**: `pkg/pbt/executor/evidence.go` — Creates MANIFEST.json + CHECKSUMS.txt bundles

**CLI Commands**:
- `oculus pbt scaffold --package <pkg> --function <func>` — Generate PBT test scaffolding
- `oculus pbt run --seed <seed> --max-count <n>` — Execute PBT suite with reproducibility

**Framework**: `testing/quick` (Go standard library)

Expected in future phases:
- Additional unit tests (Phase 1+)
- More integration tests (Phase 1+)
- Snapshot tests (Phase 2+)
- PBT test suites for core modules (Phase 3+)
- E2E tests (Phase 6)

---

## Coverage Targets

| Category | Target |
|----------|--------|
| Unit test coverage | ≥ 80% |
| Critical paths | 100% |
| Regression tests | Per defect |

---

## Test Artifacts

Evidence bundles from test runs will be stored under `/ssot/evidence/`
