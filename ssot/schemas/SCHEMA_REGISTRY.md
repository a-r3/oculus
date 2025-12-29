# Schema Registry

**Purpose**: Registry of all versioned schemas (KG, reports, config)

---

## KG Schema

| Version | Status | Introduced | Migration Path | Document |
|---------|--------|------------|----------------|----------|
| v0.1 | Complete | Phase 1 (2025-12-18) | N/A (initial) | [KG-SCHEMA-0.1](file:///home/oem/Documents/Projects/Docs/Oculus/ssot/schemas/KG-SCHEMA-0.1.md) |

---

## Report Schemas

| Schema | Version | Status | Phase | Document |
|--------|---------|--------|-------|----------|
| ARCHAEOLOGY-REPORT-SCHEMA-0.1 | v0.1 | Active | Phase 5 (2025-12-29) | [ARCHAEOLOGY-REPORT-SCHEMA-0.1.md](./ARCHAEOLOGY-REPORT-SCHEMA-0.1.md) |
| BLAST-SCHEMA-0.1 | v0.1 | Proposed | Phase 2 (2025-12-19) | [BLAST-SCHEMA-0.1.md](./BLAST-SCHEMA-0.1.md) |
| GATE-REPORT-SCHEMA-0.1 | v0.1 | Active | Phase 4 (2025-12-19) | [GATE-REPORT-SCHEMA-0.1.md](./GATE-REPORT-SCHEMA-0.1.md) |

Expected future schemas:
- Verify Report v0.1 (Phase 3)


---

## Config Schema

| Version | Status | Path |
|---------|--------|------|
| v0.1 | Planned | Phase 1 |

---

## Schema Versioning Rules

- **MAJOR**: Breaking changes (backward incompatible)
- **MINOR**: Additive changes (backward compatible)
- **PATCH**: Bug fixes, clarifications (no schema change)
