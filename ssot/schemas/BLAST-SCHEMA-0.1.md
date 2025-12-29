# BLAST-SCHEMA-0.1

**Schema Version:** 0.1.0  
**Status:** Proposed  
**Created:** 2025-12-19  
**Purpose:** Define blast radius (change impact) JSON output format

---

## Overview

The Blast Radius Schema defines the JSON structure for expressing the impact of changes to a code entity. It answers the question: **"If symbol X changes, what else breaks?"** (forward blast) or **"What could cause symbol X to change?"** (backward blast).

---

## Schema Structure

### Top-Level Object

```json
{
  "schema_version": "0.1.0",
  "target_node_id": "function:main.go::main",
  "direction": "forward",
  "max_depth": 5,
  "impacted_nodes": [...],
  "total_impacted": 42,
  "truncated": false
}
```

### Fields

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `schema_version` | string | Yes | Schema version (semver) |
| `target_node_id` | string | Yes | Node ID of the change target |
| `direction` | string | Yes | `"forward"` or `"backward"` |
| `max_depth` | integer | Yes | Maximum traversal depth (0 = target only, 1+ = dependencies) |
| `impacted_nodes` | array | Yes | List of impacted nodes (see below) |
| `total_impacted` | integer | Yes | Count of impacted nodes |
| `truncated` | boolean | Yes | True if results were limited |

---

## Impacted Node Object

```json
{
  "id": "function:utils.go::Helper",
  "distance": 1,
  "path": ["edge:IMPORTS:main→utils"]
}
```

### Fields

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `id` | string | Yes | Node ID of impacted entity |
| `distance` | integer | Yes | Graph distance from target (1 = direct, 2+ = transitive) |
| `path` | array of strings | Optional | Edge path from target to this node |

---

## Direction Semantics

### `direction: "forward"`

**Question:** "If `target_node_id` changes, what breaks?"

**Traversal:** Follow outgoing edges (IMPORTS, CALLS, INHERITS)

**Example:**  
- Target: `function:main.go::main`
- Impacted: All functions called by `main` (directly or transitively)

### `direction: "backward"`

**Question:** "What could cause `target_node_id` to change?"

**Traversal:** Follow incoming edges (reverse of IMPORTS, CALLS, INHERITS)

**Example:**  
- Target: `function:utils.go::Helper`
- Impacted: All functions that call `Helper` (directly or transitively)

---

## Ordering & Determinism

**Sorting Rules:**
1. `impacted_nodes` MUST be sorted by `distance` (ascending)
2. Within same `distance`, sort by `id` (lexicographic)
3. `path` arrays are in traversal order (target first)

**Determinism Requirements:**
- Same input (KG + target + direction + max_depth) MUST produce identical JSON output
- No timestamps, random IDs, or non-deterministic ordering allowed
- Compatible with G-DETERMINISM gate

---

## Example: Forward Blast

**Input:**
- Target: `module:main`
- Direction: `forward`
- Max Depth: 2

**Graph:**
```
main → utils → helper
main → config
```

**Output:**
```json
{
  "schema_version": "0.1.0",
  "target_node_id": "module:main",
  "direction": "forward",
  "max_depth": 2,
  "impacted_nodes": [
    {
      "id": "module:config",
      "distance": 1,
      "path": ["main→config"]
    },
    {
      "id": "module:utils",
      "distance": 1,
      "path": ["main→utils"]
    },
    {
      "id": "module:helper",
      "distance": 2,
      "path": ["main→utils", "utils→helper"]
    }
  ],
  "total_impacted": 3,
  "truncated": false
}
```

---

## Example: Backward Blast

**Input:**
- Target: `module:helper`
- Direction: `backward`
- Max Depth: 2

**Graph:** (same as above)

**Output:**
```json
{
  "schema_version": "0.1.0",
  "target_node_id": "module:helper",
  "direction": "backward",
  "max_depth": 2,
  "impacted_nodes": [
    {
      "id": "module:utils",
      "distance": 1,
      "path": ["helper←utils"]
    },
    {
      "id": "module:main",
      "distance": 2,
      "path": ["helper←utils", "utils←main"]
    }
  ],
  "total_impacted": 2,
  "truncated": false
}
```

---

## Versioning

**Current Version:** 0.1.0

**Backward Compatibility:**
- Parsers MUST ignore unknown fields (forward compatibility)
- Breaking changes require major version bump

**Changelog:**
- `0.1.0` (2025-12-19): Initial schema definition

---

## Compliance with KG-SCHEMA-0.1

- Node IDs MUST match KG-SCHEMA-0.1 node ID format (`type:path::name`)
- Edge types MUST be from KG-SCHEMA-0.1 (IMPORTS, CALLS, INHERITS)
- Compatible with KG v0.1.0 outputs

---

**END OF SCHEMA**
