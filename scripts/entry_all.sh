#!/usr/bin/env bash
set -euo pipefail

SOT="${1:-${SOT_PATH:-}}"
if [[ -z "$SOT" ]]; then
  echo "Usage: scripts/entry_all.sh <sot_path>"
  exit 2
fi

echo "== Entry Audit (ALL phases) =="

fail=0
for p in PHASE0 PHASE1 PHASE2 PHASE3 PHASE4 PHASE5 PHASE6 PHASE7; do
  echo
  echo "--- $p entry ---"
  if ! ./scripts/phase_gate_audit.sh "$SOT" "$p" entry; then
    echo "FAIL: $p entry"
    fail=1
  else
    echo "OK:   $p entry"
  fi
done

if [[ "$fail" -eq 1 ]]; then
  echo
  echo "ERROR: One or more entry audits failed."
  exit 1
fi

echo
echo "OK: All entry audits passed."
