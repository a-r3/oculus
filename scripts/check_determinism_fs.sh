#!/usr/bin/env bash
set -euo pipefail

# Source common library
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/lib/common.sh" 2>/dev/null || {
  readonly EXIT_PASS=0
  readonly EXIT_WARN=1
  readonly EXIT_BLOCK=2
}

if [[ "${1:-}" == "--help" || "${1:-}" == "-h" ]]; then
  show_help \
    "check_determinism_fs.sh" \
    "./scripts/check_determinism_fs.sh" \
    "Check for CRLF line endings and trailing whitespace" \
    "  --help, -h    Show this help message"
  exit "$EXIT_PASS"
fi

say "== Determinism FS Check =="

# Prefer git-tracked files if git exists; otherwise scan common text files.
files=()
if command -v git >/dev/null 2>&1 && git rev-parse --is-inside-work-tree >/dev/null 2>&1; then
  mapfile -t files < <(git ls-files)
else
  mapfile -t files < <(find . -type f \( -name "*.md" -o -name "*.yaml" -o -name "*.yml" -o -name "*.json" -o -name "*.sh" \) \
    -not -path "./.git/*" -print | sort)
fi

fail=0
warned=0

# Check CRLF (BLOCKING)
for f in "${files[@]}"; do
  if grep -q $'\r' "$f" 2>/dev/null; then
    err "CRLF detected: $f"
    fail=1
  fi
done

# Check trailing spaces (WARNING for non-markdown)
for f in "${files[@]}"; do
  case "$f" in
    *.md) continue ;;
  esac
  if grep -nE '[ \t]+$' "$f" >/dev/null 2>&1; then
    warn "trailing whitespace found: $f"
    warned=1
  fi
done

if [[ "$fail" -eq 1 ]]; then
  err "FAIL: determinism filesystem checks failed (CRLF detected)."
  exit "$EXIT_BLOCK"
fi

if [[ "$warned" -eq 1 ]]; then
  say "WARN: determinism filesystem checks passed (CRLF clean) but trailing whitespace detected."
  exit "$EXIT_WARN"
fi

say "OK: determinism filesystem checks passed (CRLF clean, no trailing whitespace)."
exit "$EXIT_PASS"
