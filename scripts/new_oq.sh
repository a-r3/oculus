#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
source "$ROOT/scripts/gen_lib.sh"

TITLE="${1:-}"
[[ -n "$TITLE" ]] || die "Usage: scripts/new_oq.sh \"Open question\" [owner]"

OWNER="${2:-Unassigned}"
DIR="$ROOT/ssot/open_questions"
IDX="$DIR/OQ_INDEX.md"

num="$(next_seq_3 "$DIR" "OQ")"
id="OQ-${num}"
path="$DIR/${id}.md"
ts="$(utc_now)"

if [[ -f "$path" ]]; then die "Already exists: $path"; fi

ensure_index_table "$IDX" "Open Questions Index"

cat > "$path" <<EOT
# ${id} — ${TITLE}

**Owner:** ${OWNER}
**Status:** Open
**Date (UTC):** ${ts}

## Question
- State the question precisely.

## Why it matters
- Which phase/gate is blocked until answered?

## Options
1) Option A
2) Option B

## Recommendation (if any)
- If you have a leaning, state it and why.

## Decision trigger
- What evidence or event will settle this question?

EOT

row="| ${id} | ${TITLE} | Open | ${ts} | [${id}](${id}.md) |"
append_index_row_if_missing "$IDX" "$id" "$row"

echo "OK: created $path"
echo "OK: updated $IDX"
