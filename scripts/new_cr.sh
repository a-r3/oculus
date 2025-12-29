#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
source "$ROOT/scripts/gen_lib.sh"

TITLE="${1:-}"
[[ -n "$TITLE" ]] || die "Usage: scripts/new_cr.sh \"Change Request title\" [status]"

STATUS="${2:-Draft}"
DIR="$ROOT/ssot/change_control"
IDX="$DIR/CR_INDEX.md"

num="$(next_seq_3 "$DIR" "CR")"
id="CR-${num}"
path="$DIR/${id}.md"
ts="$(utc_now)"

if [[ -f "$path" ]]; then die "Already exists: $path"; fi

ensure_index_table "$IDX" "Change Request Index"

cat > "$path" <<EOT
# ${id} — ${TITLE}

**Status:** ${STATUS}
**Date (UTC):** ${ts}

## Summary
- What is changing and why?

## Scope
- In scope
- Out of scope

## Impact Analysis
- Architecture / APIs
- Data / schemas
- Security / privacy
- UX / CLI contracts
- Backwards compatibility

## Proposed Changes
- File paths and concrete edits (or references to PR/patch)

## Risks
- S0/S1 risks and mitigations

## Acceptance / Verification
- Exact commands to run
- Expected outputs / pass criteria

EOT

row="| ${id} | ${TITLE} | ${STATUS} | ${ts} | [${id}](${id}.md) |"
append_index_row_if_missing "$IDX" "$id" "$row"

echo "OK: created $path"
echo "OK: updated $IDX"
