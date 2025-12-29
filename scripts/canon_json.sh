#!/usr/bin/env bash
set -euo pipefail
source "$(dirname "$0")/lib.sh"
need_cmd jq

FILE="${1:-}"
if [[ -z "$FILE" ]]; then
  err "Usage: scripts/canon_json.sh <file.json>"
  exit 2
fi
if [[ ! -f "$FILE" ]]; then
  err "Missing file: $FILE"
  exit 2
fi

TMP="$(mktemp)"
jq -S . "$FILE" > "$TMP"
mv "$TMP" "$FILE"
say "OK  Canonicalized (jq -S) $FILE"
