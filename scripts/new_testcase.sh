#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
source "$ROOT/scripts/gen_lib.sh"

TITLE="${1:-}"
TYPE="${2:-snapshot}"    # unit|integration|snapshot|golden
PHASE="${3:-PHASE1}"
LINK_TASK="${4:-}"       # e.g., TASK-010 (optional)

[[ -n "$TITLE" ]] || die "Usage: scripts/new_testcase.sh \"Test title\" [snapshot|golden|unit|integration] [PHASE1] [TASK-010(optional)]"

DIR="$ROOT/ssot/tests"
IDX="$DIR/TEST_INDEX.md"

need_dir "$DIR"
ensure_index_table "$IDX" "Test Index"

# Next TC id = max(TC-### in index + filenames) + 1
next_tc="$(
python3 - <<PY
import re, os
root=${ROOT!r}
idx=os.path.join(root,"ssot","tests","TEST_INDEX.md")
dirp=os.path.join(root,"ssot","tests")
mx=0
if os.path.exists(idx):
  s=open(idx,"r",encoding="utf-8",errors="ignore").read()
  for m in re.findall(r"TC-(\\d{3})", s):
    mx=max(mx,int(m))
if os.path.isdir(dirp):
  for fn in os.listdir(dirp):
    m=re.match(r"^TC-(\\d{3})", fn)
    if m: mx=max(mx,int(m.group(1)))
print(f"TC-{mx+1:03d}")
PY
)"

id="$next_tc"
slug="$(slugify "$TITLE")"
ts="$(utc_now)"
path="$DIR/${id}-${slug}.md"

if [[ -f "$path" ]]; then die "Already exists: $path"; fi

cat > "$path" <<EOT
# ${id} — ${TITLE}

**Type:** ${TYPE}
**Phase:** ${PHASE}
**Linked Task:** ${LINK_TASK:-N/A}
**Status:** Draft
**Date (UTC):** ${ts}

## Purpose
- What this test proves (and why it is needed).

## Scope
- Components covered:
- Out of scope:

## Preconditions
- Required tools:
- Required fixtures:
- Required environment variables:

## Test Inputs
- Input files:
- Parameters:

## Procedure (Steps)
1) Step 1
2) Step 2
3) Step 3

## Expected Outputs
- Exact files expected:
- Exact hashes (if golden/snapshot):
- Determinism expectations (stable ordering, stable timestamps, etc.)

## Evidence Artifacts
- Where evidence should be stored (e.g. \`artifacts/tests/${id}/...\`)

## Verification Commands
\`\`\`bash
# Example scaffolding (edit for your stack):
# mkdir -p artifacts/tests/${id}
# ./scripts/phase_gate_audit.sh "\$SOT_PATH" ${PHASE} entry
# <run test>
# sha256sum <outputs> | tee artifacts/tests/${id}/hashes.txt
\`\`\`

## Failure Modes
- How it can fail and what it means.

EOT

row="| ${id} | ${TITLE} | Draft | ${ts} | [${id}]($(basename "$path")) |"
append_index_row_if_missing "$IDX" "$id" "$row"

echo "OK: created $path"
echo "OK: updated $IDX"
