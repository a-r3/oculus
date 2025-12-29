#!/usr/bin/env bash
set -euo pipefail

# Source common library
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/lib/common.sh" 2>/dev/null || {
  readonly EXIT_PASS=0
  readonly EXIT_USAGE=3
  show_help() { echo "$1 - $3"; echo "Usage: $2"; }
}

if [[ "${1:-}" == "--help" || "${1:-}" == "-h" ]]; then
  show_help \
    "phase_closeout.sh" \
    "./scripts/phase_closeout.sh <sot_path> <PHASE>" \
    "Run phase closeout audit (wrapper for phase_gate_audit.sh)" \
    "  --help, -h    Show this help message"
  exit "$EXIT_PASS"
fi

SOT="${1:-${SOT_PATH:-}}"
PHASE="${2:-}"
if [[ -z "$SOT" || -z "$PHASE" ]]; then
  echo "Usage: scripts/phase_closeout.sh <sot_path> <PHASE0|PHASE1|...>"
  exit "$EXIT_USAGE"
fi

./scripts/phase_gate_audit.sh "$SOT" "$PHASE" closeout
