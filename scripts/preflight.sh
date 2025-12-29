#!/usr/bin/env bash
set -euo pipefail

# Source common library
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/lib/common.sh" 2>/dev/null || {
  readonly EXIT_PASS=0
  readonly EXIT_USAGE=3
}

if [[ "${1:-}" == "--help" || "${1:-}" == "-h" ]]; then
  show_help \
    "preflight.sh" \
    "./scripts/preflight.sh <sot_path>" \
    "Run pre-flight checks before phase work" \
    "  --help, -h    Show this help message"
  exit "$EXIT_PASS"
fi

SOT="${1:-${SOT_PATH:-}}"
if [[ -z "$SOT" ]]; then
  err "Missing SOT path"
  say "Usage: scripts/preflight.sh <sot_path>"
  say "Or set: export SOT_PATH=..."
  exit "$EXIT_USAGE"
fi

say "== Preflight =="
./scripts/ensure_tools.sh

say ""
say "== Bootstrap verify =="
./scripts/verify_bootstrap.sh "$SOT"

say ""
say "== Determinism FS checks =="
./scripts/check_determinism_fs.sh

say ""
say "== Secrets scan =="
./scripts/check_no_secrets.sh

say ""
say "OK: Preflight completed."
