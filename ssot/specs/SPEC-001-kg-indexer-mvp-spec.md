# SPEC-001 — KG Indexer MVP Spec

**Status:** Draft  
**Date (UTC):** 2025-12-18T23:50:56Z  
**Phase:** PHASE-1  
**Version:** 0.1.0

## Goal

Define a deterministic Knowledge Graph indexer that scans a code repository and produces a structured KG artifact compliant with [KG-SCHEMA-0.1](file:///home/oem/Documents/Projects/Docs/Oculus/ssot/schemas/KG-SCHEMA-0.1.md). The indexer MUST produce stable, reproducible output for identical repository states.

## Non-Goals

- Real-time indexing (file watchers / incremental updates)
- Distributed/parallel indexing
- Natural language processing of comments/docs
- Git history analysis (deferred to Phase 5)
- Multi-language support beyond MVP (only one language required for Phase 1)

## Requirements

### Functional Requirements (FR)

**FR-001:** Accept a repository root path as input  
**FR-002:** Discover all source files matching configured language(s)  
**FR-003:** Parse each file to extract MODULE, FILE, CLASS, FUNCTION nodes  
**FR-004:** Extract IMPORTS, CALLS, INHERITS relationships  
**FR-005:** Generate stable IDs per [KG-SCHEMA-0.1](file:///home/oem/Documents/Projects/Docs/Oculus/ssot/schemas/KG-SCHEMA-0.1.md) rules  
**FR-006:** Output KG as JSON file with deterministic ordering  
**FR-007:** Support include/exclude patterns (glob syntax)

### Non-Functional Requirements (NFR)

**NFR-001 (Determinism):** Identical repo state MUST produce byte-identical KG output  
**NFR-002 (Performance):** Index ≤ 10,000 files in ≤ 60 seconds (reference machine TBD)  
**NFR-003 (Security):** No network access during indexing  
**NFR-004 (Privacy):** No telemetry or logging of file contents  
**NFR-005 (Error handling):** Fail-fast on parse errors with exact file:line context

## Interfaces / Contracts

### CLI Command (Proposed)

```bash
oculus index <repo_path> [options]
```

**Options:**
- `--output <path>`: Output KG JSON path (default: `artifacts/kg/kg.json`)
- `--include <pattern>`: Glob pattern for files to include (default: language-specific)
- `--exclude <pattern>`: Glob pattern for files to exclude (default: `node_modules/,vendor/,.git/`)
- `--language <lang>`: Target language (go|rust|python|javascript|typescript)
- `--verify`: Run post-index verification checks

**Exit Codes:**
- `0`: Success
- `1`: Parse errors
- `2`: Invariant violations detected
- `3`: I/O errors
- `4`: Invalid arguments

### Input Format

- Repository root path (absolute or relative)
- Optional: `.oculusignore` file (gitignore syntax) for exclusions

### Output Format

JSON file compliant with [KG-SCHEMA-0.1](file:///home/oem/Documents/Projects/Docs/Oculus/ssot/schemas/KG-SCHEMA-0.1.md):

```json
{
  "schema_version": "0.1.0",
  "indexed_at_utc": "2025-12-18T23:50:56Z",
  "repo_root": "/path/to/repo",
  "nodes": [...],
  "edges": [...]
}
```

## Data Model

See [KG-SCHEMA-0.1](file:///home/oem/Documents/Projects/Docs/Oculus/ssot/schemas/KG-SCHEMA-0.1.md) for full data model.

**Versioning:** KG output MUST include `schema_version` field to enable future migrations.

## Error Model

### Error Codes

| Code | Meaning | Example |
|------|---------|---------|
| 0 | Success | All files indexed successfully |
| 1 | Parse errors | Syntax error in `foo.go:42` |
| 2 | Invariant violation | Duplicate node ID detected |
| 3 | I/O error | Cannot read file, cannot write output |
| 4 | Invalid arguments | Unknown language or invalid path |

### Failure Modes

**Parse error:** Log exact file:line, continue indexing other files, exit code 1  
**Duplicate ID:** Fail-fast with diagnostic showing conflicting nodes  
**Missing dependency:** If IMPORTS target not found, create stub node with warning

### Retry/Rollback Behavior

**Phase 1:** No retry logic (fail-fast)  
**Future:** Incremental indexing with rollback on failure

## Security & Privacy

**No-silent-egress:** Indexer MUST NOT make network requests  
**Secrets handling:** Indexer MUST NOT log or persist file contents (only structure)  
**Sandbox rules:** Indexer should be runnable in locked-down container with only filesystem read access

## Verification

### Unit Tests

- Test stable ID generation for various node types
- Test deterministic sorting of nodes/edges
- Test invariant validation (duplicate IDs, referential integrity)

### Integration Tests

- Index a small reference repository
- Verify output matches golden file (snapshot test)
- Run indexer twice, verify byte-identical output

### Determinism Tests (Snapshot / Golden Files)

**Test:** `TC-001-kg-index-snapshot-determinism`

1. Index reference repo: `./fixtures/reference_repo/`
2. Output to: `artifacts/kg/reference_kg.json`
3. Compare sha256 against golden hash: `artifacts/kg/reference_kg.json.sha256`
4. Verify: `diff <(jq -S . actual.json) <(jq -S . golden.json)` produces no diff

## Acceptance Criteria

- [ ] **AC-001:** Indexer runs on reference repo without errors (exit code 0)
- [ ] **AC-002:** Output JSON validates against KG-SCHEMA-0.1
- [ ] **AC-003:** Running indexer twice produces byte-identical output
- [ ] **AC-004:** All invariants (no duplicate IDs, referential integrity) hold
- [ ] **AC-005:** Output nodes are sorted by ID (deterministic order)
- [ ] **AC-006:** Output edges are sorted by (from, to, type) tuple
- [ ] **AC-007:** Snapshot test TC-001 passes

## Evidence Outputs

**On successful index:**

- KG JSON artifact: `artifacts/kg/kg.json`
- SHA256 hash file: `artifacts/kg/kg.json.sha256`
- Indexing log (structured JSON): `artifacts/kg/index_log.json`

**Contents of index_log.json:**
```json
{
  "run_id": "index_<timestamp>",
  "repo_root": "/path/to/repo",
  "files_indexed": 42,
  "nodes_created": 150,
  "edges_created": 83,
  "duration_ms": 1234,
  "warnings": [],
  "errors": []
}
```

## Open Questions

- **OQ-KG-001:** Which language to implement first for MVP? (Python for rapid prototyping vs Go for performance)
- **OQ-KG-002:** Should indexer support multiple languages in Phase 1, or strictly one language MVP?
- **OQ-KG-003:** Preferred parsing library per language? (tree-sitter for universal parsing vs language-native AST)

## References

- **Schema:** [KG-SCHEMA-0.1](file:///home/oem/Documents/Projects/Docs/Oculus/ssot/schemas/KG-SCHEMA-0.1.md)
- **SoT:** [DOC-08 KG Design](file:///home/oem/Documents/Projects/Docs/Oculus/docs/oculus/DOC-08%20%E2%80%94%20Knowledge%20Graph%20Design%20(Schema%2C%20Storage%2C%20Queries%2C%20Blast%20Radius).md)
- **Phase:** [PHASE1.yaml](file:///home/oem/Documents/Projects/Docs/Oculus/phase_profiles/PHASE1.yaml)
