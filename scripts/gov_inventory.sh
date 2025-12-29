#!/usr/bin/env bash
set -euo pipefail
source "$(dirname "$0")/lib.sh"

OUT="${1:-/tmp/gov_files.txt}"
find ssot .antigravity artifacts/sot -type f 2>/dev/null | sort > "$OUT" || true
say "OK  Inventory -> $OUT"
say "count: $(wc -l < "$OUT" | tr -d ' ')"
say "head:"
head -n 40 "$OUT" | sed 's/^/ - /'
