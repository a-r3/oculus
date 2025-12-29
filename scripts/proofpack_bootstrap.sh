#!/usr/bin/env bash
set -euo pipefail
source "$(dirname "$0")/lib.sh"

SOT="${1:-${SOT_PATH:-}}"
if [[ -z "$SOT" ]]; then
  err "Usage: scripts/proofpack_bootstrap.sh <sot_path>"
  exit 2
fi
if [[ ! -f "$SOT" ]]; then
  err "SoT not found: $SOT"
  exit 2
fi

need_cmd jq
need_cmd python3
mk_run_ids "proofpack_bootstrap"

OUT_MD="artifacts/phase0/commands_ran.md"
mkdir -p "artifacts/phase0"

{
  echo "# Phase 0 Proof Pack"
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
  echo "./scripts/verify_bootstrap.sh \"$SOT\""
  echo '```'
  echo '```'
  ./scripts/verify_bootstrap.sh "$SOT" || true
  echo '```'
  echo ""
  echo '```bash'
  echo "sha256sum \"$SOT\""
  echo "sha256sum artifacts/sot/sot_index.json"
  echo "jq -S . artifacts/sot/sot_index.json | sha256sum"
  echo '```'
  echo '```'
  sha256sum "$SOT" || true
  sha256sum artifacts/sot/sot_index.json || true
  jq -S . artifacts/sot/sot_index.json | sha256sum || true
  echo '```'
  echo ""
} > "$OUT_MD"

say "OK  Wrote $OUT_MD"

python3 scripts/gen_evidence_manifest.py "$SOT" "artifacts/phase0/evidence_manifest.json" \
  "$OUT_MD" \
  "artifacts/sot/sot_index.json" \
  "artifacts/sot/sot_index.md" \
  ".antigravity" \
  "docs" \
  "ssot"

say "OK  Wrote artifacts/phase0/evidence_manifest.json"
