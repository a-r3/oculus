#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
source "$ROOT/scripts/gen_lib.sh"

TITLE="${1:-}"
PHASE="${2:-PHASE1}"
PRIO="${3:-P1}"          # P0/P1/P2/P3
OWNER="${4:-Unassigned}"

[[ -n "$TITLE" ]] || die "Usage: scripts/new_task.sh \"Task title\" [PHASE1] [P1] [Owner]"

TASK_DIR="$ROOT/ssot/tasks"
TASK_IDX="$TASK_DIR/TASK_INDEX.md"
DOC_TASKS="$ROOT/docs/TASKS.md"

need_dir "$TASK_DIR"
ensure_index_table "$TASK_IDX" "Task Index"

# Ensure docs/TASKS.md has a stable table
if [[ ! -f "$DOC_TASKS" ]] || [[ ! -s "$DOC_TASKS" ]]; then
  cat > "$DOC_TASKS" <<EOT
# Tasks

This file is the user-facing backlog. Canonical task documents live in \`ssot/tasks/\`.

| Task ID | Title | Phase | Priority | Owner | Link |
|---|---|---|---|---|---|
EOT
else
  if ! grep -qE '^\|[[:space:]]*Task ID[[:space:]]*\|' "$DOC_TASKS"; then
    cat >> "$DOC_TASKS" <<'EOT'

| Task ID | Title | Phase | Priority | Owner | Link |
|---|---|---|---|---|---|
EOT
  fi
fi

# Next TASK id = max(TASK-### in docs/TASKS.md + ssot/tasks filenames) + 1
next_id="$(
python3 - <<PY
import re, os, sys
root = ${ROOT!r}
paths = [
  os.path.join(root, "docs", "TASKS.md"),
]
task_dir = os.path.join(root, "ssot", "tasks")
mx = 0

# scan docs/TASKS.md
for p in paths:
  if os.path.exists(p):
    s = open(p, "r", encoding="utf-8", errors="ignore").read()
    for m in re.findall(r"TASK-(\\d{3})", s):
      mx = max(mx, int(m))

# scan ssot/tasks filenames
if os.path.isdir(task_dir):
  for fn in os.listdir(task_dir):
    m = re.match(r"^TASK-(\\d{3})", fn)
    if m:
      mx = max(mx, int(m.group(1)))

print(f"TASK-{mx+1:03d}")
PY
)"

id="$next_id"
slug="$(slugify "$TITLE")"
ts="$(utc_now)"
path="$TASK_DIR/${id}-${slug}.md"

if [[ -f "$path" ]]; then
  die "Already exists: $path"
fi

cat > "$path" <<EOT
# ${id} — ${TITLE}

**Phase:** ${PHASE}
**Priority:** ${PRIO}
**Owner:** ${OWNER}
**Status:** Planned
**Date (UTC):** ${ts}

## Summary
- One-paragraph description of what must be done.

## Scope
- In scope:
- Out of scope:

## Inputs
- SoT references:
- Related ADR/CR/OQ/RISK:

## Dependencies
- Depends on:
- Blocks:

## Acceptance Evidence (Required)
- Files that must exist:
- Artifacts that must be produced:
- Audit gates that must pass:

## Verification Commands
\`\`\`bash
# Add exact commands to prove completion:
# ./scripts/phase_closeout.sh "\$SOT_PATH" ${PHASE}
\`\`\`

## Notes
- Any implementation notes, constraints, or edge cases.

EOT

# Update ssot/tasks/TASK_INDEX.md
row1="| ${id} | ${TITLE} | Planned | ${ts} | [${id}]($(basename "$path")) |"
append_index_row_if_missing "$TASK_IDX" "$id" "$row1"

# Update docs/TASKS.md (user-facing backlog)
row2="| ${id} | ${TITLE} | ${PHASE} | ${PRIO} | ${OWNER} | [doc](ssot/tasks/$(basename "$path")) |"
grep -qE "\\|[[:space:]]*${id}[[:space:]]*\\|" "$DOC_TASKS" 2>/dev/null || echo "$row2" >> "$DOC_TASKS"

echo "OK: created $path"
echo "OK: updated $TASK_IDX"
echo "OK: updated $DOC_TASKS"
