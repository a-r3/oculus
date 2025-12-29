#!/usr/bin/env bash
set -euo pipefail
source "$(dirname "$0")/lib.sh"

SOT="${1:-${SOT_PATH:-}}"
if [[ -z "$SOT" ]]; then
  err "Usage: scripts/proofpack_phase1_entry.sh <sot_path>"
  exit 2
fi
if [[ ! -f "$SOT" ]]; then
  err "SoT not found: $SOT"
  exit 2
fi

need_cmd python3
mk_run_ids "proofpack_phase1_entry"

OUT_MD="artifacts/audit/commands_ran_phase1_entry.md"
mkdir -p "artifacts/audit"

{
  echo "# Phase 1 Entry Proof Pack"
  echo ""
  echo "- run_id: ${RUN_ID}"
  echo "- trace_id: ${TRACE_ID}"
  echo "- time_utc: ${RUN_UTC}"
  echo "- sot_path: ${SOT}"
  echo "- sot_sha256: $(sha256_file "$SOT")"
  echo ""
  echo "## Commands + Outputs"
  echo ""
  echo '```bash'
  echo "./scripts/verify_phase1_entry.sh \"$SOT\""
  echo '```'
  echo '```'
  ./scripts/verify_phase1_entry.sh "$SOT" || true
  echo '```'
} > "$OUT_MD"

say "OK  Wrote $OUT_MD"

python3 scripts/gen_evidence_manifest.py "$SOT" "artifacts/audit/phase1_entry_proof_manifest.json" \
  "$OUT_MD" \
  "artifacts/audit/phase1_entry_audit.md" \
  "artifacts/audit/phase1_entry_audit.json" \
  "artifacts/audit/phase1_entry_evidence_manifest.json" \
  "docs/PHASE1_ENTRY_CHECKLIST.md"

say "OK  Wrote artifacts/audit/phase1_entry_proof_manifest.json"
