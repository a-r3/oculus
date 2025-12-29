#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
source "$ROOT/scripts/gen_lib.sh"

TITLE="${1:-}"
[[ -n "$TITLE" ]] || die "Usage: scripts/new_runbook.sh \"Runbook title\""

DIR="$ROOT/ssot/runbooks"
IDX="$DIR/RUNBOOK_INDEX.md"

num="$(next_seq_3 "$DIR" "RUNBOOK")"
id="RUNBOOK-${num}"
slug="$(slugify "$TITLE")"
path="$DIR/${id}-${slug}.md"
ts="$(utc_now)"

if [[ -f "$path" ]]; then die "Already exists: $path"; fi

ensure_index_table "$IDX" "Runbook Index"

cat > "$path" <<EOT
# ${id} — ${TITLE}

**Status:** Draft
**Date (UTC):** ${ts}

## Purpose
- What this runbook is for.

## Preconditions
- Required access
- Required tools
- Required environment

## Steps (Procedure)
1) Step 1
2) Step 2
3) Step 3

## Validation
- Exact commands to confirm success
- Expected outputs

## Rollback / Recovery
- How to undo or stabilize if something goes wrong

## Evidence to Capture
- Logs
- Screenshots
- Hashes / manifests
- Audit artifacts paths

EOT

row="| ${id} | ${TITLE} | Draft | ${ts} | [${id}]($(basename "$path")) |"
append_index_row_if_missing "$IDX" "$id" "$row"

echo "OK: created $path"
echo "OK: updated $IDX"
