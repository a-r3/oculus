# INV-003 — Schema Versioning

**Status:** Approved  
**Date (UTC):** 2025-12-19T04:24:00Z

## Statement

All schemas SHALL be versioned, registered in SCHEMA_REGISTRY, and documented before use in production.

## Rationale

Schema versioning enables backward compatibility tracking, migration planning, and contract stability. Unversioned schemas lead to silent breaking changes, data loss during format evolution, and inability to reproduce historical outputs. Schema discipline is essential for long-term maintainability.

## Scope

- **Output schemas**: KG-SCHEMA, BLAST-SCHEMA, evidence formats, gate reports
- **Input schemas**: Profile YAML, phase gate definitions, invariant templates
- **Migration**: Up/down migration paths required for breaking changes
- **Documentation**: SCHEMA_REGISTRY must list all schemas with versions

## Enforcement

- **Gate**: G-SCHEMA (BLOCK verdict on failure)
- **Registry**: `ssot/schemas/SCHEMA_REGISTRY.md` completeness check
- **CI**: Validate schema version bumps for breaking changes
- **Tests**: Migration tests (up/down) for schema changes

## Evidence

Compliance proven by:
- SCHEMA_REGISTRY.md entries for all schemas
- Schema version fields in all outputs
- Migration test results
- Backward compatibility validation results

## Failure Modes

**How it can be violated**:
- Changing output format without version bump
- Missing SCHEMA_REGISTRY entry
- Breaking change without migration path
- Undocumented schema fields
- Version number reuse

**Expected behavior when violated**:
- G-SCHEMA gate returns BLOCK verdict
- CI schema validation fails
- Cannot release without CR-### documenting schema change
- Must provide migration scripts for breaking changes

## Verification Commands

```bash
# Verify SCHEMA_REGISTRY completeness
grep -E "^\\| [A-Z]+-SCHEMA-[0-9]" ssot/schemas/SCHEMA_REGISTRY.md
# Expected: All production schemas listed (KG-SCHEMA-0.1, BLAST-SCHEMA-0.1, etc.)

# Verify schema version in output
jq '.schema_version' artifacts/kg/sample_output.json
# Expected: Valid version string (e.g., "KG-SCHEMA-0.1")

# Check schema documentation exists
ls -1 ssot/schemas/*.md
# Expected: SCHEMA_REGISTRY.md + individual schema docs

# Validate schema files parse correctly
for schema in ssot/schemas/*-SCHEMA-*.md; do
  ./scripts/verify_md.sh "$schema" || echo "FAIL: $schema"
done
# Expected: All files pass markdown validation
```
