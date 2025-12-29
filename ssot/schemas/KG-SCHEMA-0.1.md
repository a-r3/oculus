# KG Schema — v0.1

**Status:** Draft  
**Date (UTC):** 2025-12-18T23:50:56Z  
**Phase:** PHASE-1  
**Version:** 0.1.0

## Purpose

This schema defines the Knowledge Graph (KG) structure for Oculus, enabling deterministic indexing, querying, and blast radius analysis of code repositories. The KG captures module dependencies, call graphs, and structural relationships required for change impact analysis.

## Scope

**In scope:**
- Code structure nodes: MODULE, FILE, CLASS, FUNCTION
- Dependency edges: IMPORTS, CALLS, INHERITS
- Stable ID generation and ordering
- Deterministic serialization (JSON)
- Referential integrity constraints

**Out of scope (Phase 1):**
- Runtime profiling data
- Git history integration (deferred to Phase 5)
- Multi-repo KG federation
- Natural language documentation nodes
- Test coverage mapping

## Entities (Nodes)

All nodes MUST have:
- `id`: String (stable, deterministic, no timestamps)
- `type`: Node type enum
- `properties`: Type-specific fields

### NODE TYPES

#### MODULE
- `id`: `module:{canonical_path}`
- `properties`:
  - `path`: Canonical filesystem path (relative to repo root)
  - `name`: Module name
  - `language`: Programming language (go|rust|python|javascript|typescript)

#### FILE
- `id`: `file:{canonical_path}`
- `properties`:
  - `path`: Canonical filesystem path
  - `sha256`: File content hash
  - `language`: Programming language
  - `size_bytes`: File size

#### CLASS
- `id`: `class:{file_path}::{class_name}`
- `properties`:
  - `name`: Class/type name
  - `file_id`: Reference to parent FILE node
  - `line_start`: Starting line number
  - `line_end`: Ending line number

#### FUNCTION
- `id`: `function:{file_path}::{function_fqn}`
- `properties`:
  - `name`: Function/method name
  - `fqn`: Fully qualified name (includes class if method)
  - `file_id`: Reference to parent FILE node
  - `line_start`: Starting line number
  - `line_end`: Ending line number

## Relations (Edges)

All edges MUST have:
- `from`: Source node ID
- `to`: Target node ID
- `type`: Edge type enum

### EDGE TYPES

#### IMPORTS
- Direction: MODULE → MODULE or FILE → FILE
- Semantics: Source imports/requires target
- Properties: none

#### CALLS
- Direction: FUNCTION → FUNCTION
- Semantics: Source function calls target function
- Properties:
  - `call_count`: Number of call sites (optional for Phase 1)

#### INHERITS
- Direction: CLASS → CLASS
- Semantics: Source class inherits from target class
- Properties: none

## Invariants

**MUST hold at all times:**

1. **No duplicate IDs**: All node IDs MUST be unique within a KG snapshot
2. **Referential integrity**: All edge `from`/`to` references MUST point to existing node IDs
3. **Stable ordering**: Nodes and edges MUST be sorted by ID for deterministic serialization
4. **No timestamps in IDs**: Node/edge IDs MUST NOT contain timestamps or UUIDs
5. **Canonical paths**: All file paths MUST be relative to repo root, normalized (no `./`, `../`)
6. **Line number validity**: `line_start` ≤ `line_end` for all CLASS/FUNCTION nodes

## Serialization / Storage

**Format:** JSON (Phase 1 MVP)

**Structure:**
```json
{
  "schema_version": "0.1.0",
  "indexed_at_utc": "ISO8601 timestamp",
  "repo_root": "path",
  "nodes": [
    {"id": "...", "type": "...", "properties": {...}}
  ],
  "edges": [
    {"from": "...", "to": "...", "type": "..."}
  ]
}
```

**Determinism requirements:**
- Top-level keys sorted alphabetically
- `nodes` array sorted by `id` (lexicographic)
- `edges` array sorted by `(from, to, type)` tuple
- JSON formatted with stable indentation (2 spaces)
- Equivalent to `jq -S` output

**Future storage** (Phase 2+): SQLite for query performance, with JSON export for determinism verification.

## Compatibility & Migration

**Backwards compatibility:** N/A (v0.1 is initial version)

**Migration from future versions:**
- v0.1 → v0.2: TBD (when v0.2 defined in Phase 2)
- Schema version MUST be checked before parsing
- Unknown schema versions MUST error (fail-fast)

## Validation

**Required checks:**

1. **Schema validation:**
   ```bash
   ./scripts/validate_kg_schema.sh artifacts/kg/kg.json
   ```
   Expected: Exit code 0, no error output

2. **Determinism check:**
   ```bash
   diff <(jq -S . artifacts/kg/kg.json) artifacts/kg/kg.json
   ```
   Expected: No diff (file is already canonical)

3. **Invariant check:**
   ```bash
   ./scripts/check_kg_invariants.sh artifacts/kg/kg.json
   ```
   Validates: No duplicate IDs, referential integrity, line number validity

## References

- **SoT:** [DOC-01 SSOT Charter](file:///home/oem/Documents/Projects/Docs/Oculus/docs/oculus/DOC-01%20%E2%80%94%20SSOT%20Charter%20(Single%20Source%20of%20Truth%20Governance).md)
- **SoT:** [DOC-08 KG Design](file:///home/oem/Documents/Projects/Docs/Oculus/docs/oculus/DOC-08%20%E2%80%94%20Knowledge%20Graph%20Design%20(Schema%2C%20Storage%2C%20Queries%2C%20Blast%20Radius).md)
- **Phase Profile:** [PHASE1.yaml](file:///home/oem/Documents/Projects/Docs/Oculus/phase_profiles/PHASE1.yaml)
- **ADRs:** None yet (Phase 1 bootstrap)
