#!/usr/bin/env bash
set -euo pipefail

SOT="${1:-${SOT_PATH:-}}"
if [[ -z "$SOT" ]]; then
  echo "Usage: scripts/closeout_all.sh <sot_path>"
  exit 2
fi

echo "== Closeout Audit (ALL phases) =="

fail=0
for p in PHASE0 PHASE1 PHASE2 PHASE3 PHASE4 PHASE5 PHASE6 PHASE7; do
  echo
  echo "--- $p closeout ---"
  if ! ./scripts/phase_gate_audit.sh "$SOT" "$p" closeout; then
    echo "FAIL: $p closeout"
    fail=1
  else
    echo "OK:   $p closeout"
  fi
done

if [[ "$fail" -eq 1 ]]; then
  echo
  echo "WARN: One or more closeout audits failed (expected if phases not implemented yet)."
  exit 1
fi

echo
echo "OK: All closeout audits passed."
