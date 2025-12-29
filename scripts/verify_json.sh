#!/usr/bin/env bash
set -euo pipefail
source "$(dirname "$0")/lib.sh"
need_cmd python3

FILES=("$@")
if [[ ${#FILES[@]} -eq 0 ]]; then
  err "Usage: scripts/verify_json.sh <file1.json> [file2.json ...]"
  exit 2
fi

FAIL=0
for f in "${FILES[@]}"; do
  if [[ ! -f "$f" ]]; then
    err "Missing file: $f"
    FAIL=$((FAIL+1))
    continue
  fi
  if python3 -c "import json; json.load(open('$f','r',encoding='utf-8'))" >/dev/null 2>&1; then
    say "OK  JSON parse $f"
  else
    err "Invalid JSON: $f"
    FAIL=$((FAIL+1))
  fi
done

[[ $FAIL -eq 0 ]] || exit 1
