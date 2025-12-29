#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
source "$ROOT/scripts/gen_lib.sh"

TITLE="${1:-}"
[[ -n "$TITLE" ]] || die "Usage: scripts/new_risk.sh \"Risk title\" [severity:S0|S1|S2|S3]"

SEV="${2:-S2}"
DIR="$ROOT/ssot/risks"
IDX="$DIR/RISK_INDEX.md"

num="$(next_seq_3 "$DIR" "RISK")"
id="RISK-${num}"
path="$DIR/${id}.md"
ts="$(utc_now)"

if [[ -f "$path" ]]; then die "Already exists: $path"; fi

ensure_index_table "$IDX" "Risk Register"

cat > "$path" <<EOT
# ${id} — ${TITLE}

**Severity:** ${SEV}
**Status:** Open
**Date (UTC):** ${ts}

## Description
- What could go wrong?

## Impact
- What happens if it materializes?

## Likelihood
- Low / Medium / High (justify)

## Mitigation
- Preventive controls

## Detection
- How will we know it’s happening? (metrics/logs/audits)

## Contingency
- What do we do if it happens?

## Verification
- How do we prove mitigation is in place?

EOT

row="| ${id} | ${TITLE} | ${SEV} | ${ts} | [${id}](${id}.md) |"
append_index_row_if_missing "$IDX" "$id" "$row"

echo "OK: created $path"
echo "OK: updated $IDX"
