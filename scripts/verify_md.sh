#!/usr/bin/env bash
set -euo pipefail
source "$(dirname "$0")/lib.sh"

FILES=("$@")
if [[ ${#FILES[@]} -eq 0 ]]; then
  err "Usage: scripts/verify_md.sh <file1.md> [file2.md ...]"
  exit 2
fi

for f in "${FILES[@]}"; do
  if [[ ! -f "$f" ]]; then
    err "Missing file: $f"
    exit 1
  fi
  if grep -qE '^\#\s+' "$f"; then
    say "OK  MD H1 $f"
  else
    warn "No H1 found: $f"
  fi
done
