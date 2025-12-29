#!/usr/bin/env bash
set -euo pipefail

# Source common library for exit codes
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=lib/common.sh
source "$SCRIPT_DIR/lib/common.sh" 2>/dev/null || {
  # Fallback if common.sh not available
  readonly EXIT_PASS=0
  readonly EXIT_BLOCK=2
  readonly EXIT_USAGE=3
}

# Help
if [[ "${1:-}" == "--help" || "${1:-}" == "-h" ]]; then
  show_help \
    "check_no_secrets.sh" \
    "./scripts/check_no_secrets.sh" \
    "Scan repository for potential secrets (API keys, tokens, private keys)" \
    "  --help, -h    Show this help message"
  exit "$EXIT_PASS"
fi

PATTERNS_FILE=".antigravity/definitions/secret_patterns.txt"
IGNORE_FILE=".antigravity/definitions/secret_scan_ignore.txt"

if [[ ! -f "$PATTERNS_FILE" ]]; then
  err "Missing patterns file: $PATTERNS_FILE"
  exit "$EXIT_USAGE"
fi

say "== Secret Scan =="

# CRITICAL FIX (F-001): Always exclude pattern definition files to prevent false positives
BUILTIN_EXCLUDES=(
  ".antigravity/definitions/secret_patterns.txt"
  ".antigravity/definitions/*_patterns.txt"
  "phase_profiles/*.yaml"
  ".antigravity/definitions/*.yaml"
)

# Build a single extended regex from patterns (ignore comments/blank lines)
regex="$(grep -vE '^\s*#|^\s*$' "$PATTERNS_FILE" | paste -sd'|' -)"

# Base exclusions (directories)
scan_paths=(.)
exclude_args=(
  --exclude-dir=.git
  --exclude-dir=node_modules
  --exclude-dir=.venv
  --exclude-dir=venv
  --exclude-dir=dist
  --exclude-dir=build
)

# CRITICAL FIX (F-001): Always exclude pattern definition files to prevent false positives
# Must exclude exact files, not globs (grep doesn't support glob patterns)
exclude_args+=(--exclude="secret_patterns.txt")
exclude_args+=(--exclude="*_patterns.txt")
exclude_args+=(--exclude-dir="phase_profiles")

# Build additional exclude args from ignore file (if exists)
if [[ -f "$IGNORE_FILE" ]]; then
  while IFS= read -r line; do
    # Skip comments and blank lines
    [[ "$line" =~ ^[[:space:]]*# ]] && continue
    [[ -z "${line// }" ]] && continue
    
    # Pattern extraction (gitignore-style)
    if [[ "$line" =~ /$ ]]; then
      # Directory pattern (ends with /)
      exclude_args+=(--exclude-dir="${line%/}")
    else
      # File pattern
      exclude_args+=(--exclude="$line")
    fi
  done < "$IGNORE_FILE"
fi

found=0
if command -v rg >/dev/null 2>&1; then
  # ripgrep with ignore file support
  rg_args=(
    -n --hidden
    "${exclude_args[@]}"
  )
  
  # Add --ignore-file if available
  if [[ -f "$IGNORE_FILE" ]]; then
    rg_args+=(--ignore-file="$IGNORE_FILE")
  fi
  
  # Run scan (suppress error output to avoid noise on no-matches)
  if rg "${rg_args[@]}" -e "$regex" "${scan_paths[@]}" 2>/dev/null; then
    found=1
  fi
else
  # Fallback to grep
  if grep -RIn "${exclude_args[@]}" -E "$regex" "${scan_paths[@]}" 2>/dev/null; then
    found=1
  fi
fi

if [[ "$found" -eq 1 ]]; then
  err "Potential secrets detected (review required)."
  say "TIP: If these are false positives (e.g., pattern definitions, test fixtures),"
  say "     add them to: $IGNORE_FILE"
  exit "$EXIT_BLOCK"
fi

say "OK: No secret patterns detected."
exit "$EXIT_PASS"
