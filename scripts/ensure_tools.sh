#!/usr/bin/env bash
set -euo pipefail

# Source common library
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/lib/common.sh" 2>/dev/null || {
  readonly EXIT_PASS=0
  readonly EXIT_BLOCK=2
}

if [[ "${1:-}" == "--help" || "${1:-}" == "-h" ]]; then
  show_help \
    "ensure_tools.sh" \
    "./scripts/ensure_tools.sh" \
    "Verify required and optional tools are installed" \
    "  --help, -h    Show this help message"
  exit "$EXIT_PASS"
fi

need() {
  local c="$1"
  if ! command -v "$c" >/dev/null 2>&1; then
    err "Missing required tool: $c"
    exit "$EXIT_BLOCK"
  fi
}

want() {
  local c="$1"
  if ! command -v "$c" >/dev/null 2>&1; then
    warn "Optional tool not found: $c"
  else
    say "OK:   optional tool present: $c"
  fi
}

say "== Tool Preflight =="
need bash
need python3
need sha256sum
need find
need grep
need sed

# jq is strongly recommended (canonical JSON + determinism)
want jq

# git is optional but recommended (scope diff checks, hooks)
want git

# rg (ripgrep) is optional but useful for faster scans
want rg

say "OK: required tools present."
