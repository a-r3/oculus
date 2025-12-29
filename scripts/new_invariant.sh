#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
source "$ROOT/scripts/gen_lib.sh"

TITLE="${1:-}"
[[ -n "$TITLE" ]] || die "Usage: scripts/new_invariant.sh \"Invariant title\""

DIR="$ROOT/ssot/invariants"
IDX="$DIR/INV_INDEX.md"

num="$(next_seq_3 "$DIR" "INV")"
id="INV-${num}"
slug="$(slugify "$TITLE")"
path="$DIR/${id}-${slug}.md"
ts="$(utc_now)"

if [[ -f "$path" ]]; then die "Already exists: $path"; fi

ensure_index_table "$IDX" "Invariants Index"

cat > "$path" <<EOT
# ${id} — ${TITLE}

**Status:** Draft
**Date (UTC):** ${ts}

## Statement
- The invariant in one precise sentence.

## Rationale
- Why it exists and what risk it prevents.

## Scope
- Where it must hold (runtime, CI, build, artifacts, etc.)

## Enforcement
- Which gate(s) enforce it
- Which scripts/tests check it

## Evidence
- What artifacts prove compliance

## Failure Modes
- How it can be violated
- Expected behavior when violated (stop conditions)

## Verification Commands
- Exact commands and expected output on PASS

EOT

row="| ${id} | ${TITLE} | Draft | ${ts} | [${id}]($(basename "$path")) |"
append_index_row_if_missing "$IDX" "$id" "$row"

echo "OK: created $path"
echo "OK: updated $IDX"
