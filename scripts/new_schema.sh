#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
source "$ROOT/scripts/gen_lib.sh"

NAME="${1:-}"
VER="${2:-}"
[[ -n "$NAME" && -n "$VER" ]] || die "Usage: scripts/new_schema.sh \"Schema Name\" <version e.g. 0.1>"

DIR="$ROOT/ssot/schemas"
REG="$DIR/SCHEMA_REGISTRY.md"

# canonical file name: <slug>-<ver>.md but we preserve important tokens
slug="$(slugify "$NAME")"
file="$(echo "$slug" | tr '[:lower:]' '[:upper:]' | sed -E 's/[^A-Z0-9._-]+/-/g')"
# Better human-friendly: try to keep KG/CLI/etc; if user used KG in name it stays in title.
path="$DIR/${file}-${VER}.md"
ts="$(utc_now)"

need_dir "$DIR"
if [[ -f "$path" ]]; then
  die "Already exists: $path"
fi

# Ensure registry exists with a stable table
if [[ ! -f "$REG" ]] || [[ ! -s "$REG" ]]; then
  cat > "$REG" <<EOT
# Schema Registry

This registry tracks schema documents and their versions.

| Schema | Version | Status | Date (UTC) | Link |
|---|---:|---|---|---|
EOT
fi

cat > "$path" <<EOT
# ${NAME} — v${VER}

**Status:** Draft
**Date (UTC):** ${ts}

## Purpose
- What this schema governs and why it exists.

## Scope
- In scope
- Out of scope

## Entities (Nodes)
- List entity types with required fields.

## Relations (Edges)
- List edge types with direction + constraints.

## Invariants
- Hard correctness constraints (must always hold).

## Serialization / Storage
- Intended storage format and versioning strategy.

## Compatibility & Migration
- Backwards compatibility guarantees (if any)
- Migration steps from previous versions

## Validation
- Exact commands and expected outputs (lint, schema checks, unit tests)

## References
- Related ADRs
- Related SoT sections
EOT

# Append registry row if missing
schema_label="$NAME"
row="| ${schema_label} | ${VER} | Draft | ${ts} | [${file}-${VER}]($(basename "$path")) |"
# Detect duplication by link file+ver
grep -qF "| [${file}-${VER}]" "$REG" 2>/dev/null || echo "$row" >> "$REG"

echo "OK: created $path"
echo "OK: updated $REG"
