#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
source "$ROOT/scripts/gen_lib.sh"

TITLE="${1:-}"
[[ -n "$TITLE" ]] || die "Usage: scripts/new_spec.sh \"Spec title\""

DIR="$ROOT/ssot/specs"
IDX="$DIR/SPEC_INDEX.md"

num="$(next_seq_3 "$DIR" "SPEC")"
id="SPEC-${num}"
slug="$(slugify "$TITLE")"
path="$DIR/${id}-${slug}.md"
ts="$(utc_now)"

if [[ -f "$path" ]]; then die "Already exists: $path"; fi

ensure_index_table "$IDX" "Specification Index"

cat > "$path" <<EOT
# ${id} — ${TITLE}

**Status:** Draft
**Date (UTC):** ${ts}

## Goal
- What capability this spec defines.

## Non-Goals
- Explicit exclusions.

## Requirements
- Functional requirements (FR)
- Non-functional requirements (NFR): determinism, security, performance

## Interfaces / Contracts
- CLI/TUI commands and flags
- Input/Output formats
- File paths and schemas

## Data Model
- Entities, relations, schemas used
- Versioning and migration

## Error Model
- Error codes
- Failure modes
- Retry/rollback behavior

## Security & Privacy
- No-silent-egress expectations
- Secrets handling
- Sandbox rules

## Verification
- Unit tests
- Integration tests
- Determinism tests (snapshot / golden files)

## Acceptance Criteria
- Bullet list of pass/fail criteria tied to tests and artifacts

## Evidence Outputs
- What artifacts must be produced on success (paths, JSON/MD)

EOT

row="| ${id} | ${TITLE} | Draft | ${ts} | [${id}]($(basename "$path")) |"
append_index_row_if_missing "$IDX" "$id" "$row"

echo "OK: created $path"
echo "OK: updated $IDX"
