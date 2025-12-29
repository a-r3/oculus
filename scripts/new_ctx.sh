#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
source "$ROOT/scripts/gen_lib.sh"

TITLE="${1:-}"
[[ -n "$TITLE" ]] || die "Usage: scripts/new_ctx.sh \"Context title\""

DIR="$ROOT/ssot/context"
IDX="$DIR/CTX_INDEX.md"

num="$(next_seq_3 "$DIR" "CTX")"
id="CTX-${num}"
slug="$(slugify "$TITLE")"
path="$DIR/${id}-${slug}.md"
ts="$(utc_now)"

if [[ -f "$path" ]]; then die "Already exists: $path"; fi

ensure_index_table "$IDX" "Context Index"

cat > "$path" <<EOT
# ${id} — ${TITLE}

**Status:** Draft
**Date (UTC):** ${ts}

## Background
- What is the surrounding context?

## Observations
- Facts observed (with evidence links)

## Constraints
- Constraints derived from SoT or environment

## Implications
- What this means for architecture/implementation

## Open Questions
- Any OQ references

## References
- Links to related ADR/CR/SPEC/Schema docs

EOT

row="| ${id} | ${TITLE} | Draft | ${ts} | [${id}]($(basename "$path")) |"
append_index_row_if_missing "$IDX" "$id" "$row"

echo "OK: created $path"
echo "OK: updated $IDX"
