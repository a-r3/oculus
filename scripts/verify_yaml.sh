#!/usr/bin/env bash
set -euo pipefail
source "$(dirname "$0")/lib.sh"
need_cmd python3

FILES=("$@")
if [[ ${#FILES[@]} -eq 0 ]]; then
  err "Usage: scripts/verify_yaml.sh <file1.yaml> [file2.yaml ...]"
  exit 2
fi

FAIL=0
for f in "${FILES[@]}"; do
  if [[ ! -f "$f" ]]; then
    err "Missing file: $f"
    FAIL=$((FAIL+1))
    continue
  fi
  if python3 - <<PY >/dev/null 2>&1
import yaml
yaml.safe_load(open("$f","r",encoding="utf-8"))
PY
  then
    say "OK  YAML parse $f"
  else
    err "Invalid YAML: $f"
    python3 - <<PY || true
import yaml
try:
    yaml.safe_load(open("$f","r",encoding="utf-8"))
except Exception as e:
    print(e)
PY
    FAIL=$((FAIL+1))
  fi
done

[[ $FAIL -eq 0 ]] || exit 1
