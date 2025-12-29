#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
source "$ROOT/scripts/gen_lib.sh"

TITLE="${1:-}"
[[ -n "$TITLE" ]] || die "Usage: scripts/new_adr.sh \"ADR title here\" [status]"

STATUS="${2:-Proposed}"
DIR="$ROOT/ssot/architecture"
IDX="$DIR/ADR_INDEX.md"

num="$(next_seq_3 "$DIR" "ADR")"
id="ADR-${num}"
path="$DIR/${id}.md"
ts="$(utc_now)"

if [[ -f "$path" ]]; then
  die "Already exists: $path"
fi

ensure_index_table "$IDX" "ADR Index"

cat > "$path" <<EOT
# ${id} — ${TITLE}

**Status:** ${STATUS}
**Date (UTC):** ${ts}

## Context
- What problem are we solving?
- What constraints from SoT apply?

## Decision
- Decision statement (clear, testable).

## Options Considered
1) Option A — pros/cons
2) Option B — pros/cons

## Consequences
- Positive outcomes
- Tradeoffs / risks

## Evidence
- Links to artifacts, experiments, benchmarks, or audits.

EOT

row="| ${id} | ${TITLE} | ${STATUS} | ${ts} | [${id}](${id}.md) |"
append_index_row_if_missing "$IDX" "$id" "$row"

echo "OK: created $path"
echo "OK: updated $IDX"
