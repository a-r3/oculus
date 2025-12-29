#!/usr/bin/env bash
set -euo pipefail

say()  { printf '%s\n' "$*"; }
err()  { printf 'ERROR: %s\n' "$*" >&2; }
warn() { printf 'WARN:  %s\n' "$*" >&2; }

need_cmd() {
  command -v "$1" >/dev/null 2>&1 || { err "Missing required command: $1"; return 1; }
  return 0
}

sha256_file() { sha256sum "$1" | awk '{print $1}'; }
utc_now() { date -u +"%Y-%m-%dT%H:%M:%SZ"; }

mk_run_ids() {
  local prefix="${1:-run}"
  RUN_UTC="$(utc_now)"
  RUN_ID="${prefix}_$(date -u +"%Y%m%d_%H%M%S")"
  TRACE_ID="$(printf "%s|%s" "${RUN_ID}" "${RUN_UTC}" | sha256sum | awk '{print $1}' | cut -c1-16)"
  export RUN_UTC RUN_ID TRACE_ID
}
