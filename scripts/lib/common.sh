#!/usr/bin/env bash
# scripts/lib/common.sh
# Common utilities for Oculus scripts (evidence, exit codes, run headers, help)
set -euo pipefail

# ============================================================================
# EXIT CODES (standardized across all scripts)
# ============================================================================
readonly EXIT_PASS=0      # All checks passed
readonly EXIT_WARN=1      # Warnings present but non-blocking
readonly EXIT_BLOCK=2     # Critical issues, cannot proceed
readonly EXIT_USAGE=3     # Usage error (missing/invalid arguments)

# ============================================================================
# OUTPUT HELPERS
# ============================================================================
say()  { printf '%s\n' "$*"; }
err()  { printf 'ERROR: %s\n' "$*" >&2; }
warn() { printf 'WARN:  %s\n' "$*" >&2; }
info() { printf 'INFO:  %s\n' "$*" >&2; }

# ============================================================================
# TOOL CHECKS
# ============================================================================
need_cmd() {
  command -v "$1" >/dev/null 2>&1 || { err "Missing required command: $1"; return 1; }
  return 0
}

want_cmd() {
  command -v "$1" >/dev/null 2>&1 || { warn "Optional command not found: $1"; return 1; }
  return 0
}

# ============================================================================
# HASHING
# ============================================================================
sha256_file() {
  [[ -f "$1" ]] || { err "File not found for hashing: $1"; return 1; }
  sha256sum "$1" | awk '{print $1}'
}

utc_now() {
  date -u +"%Y-%m-%dT%H:%M:%SZ"
}

# ============================================================================
# RUN HEADER GENERATION (deterministic IDs)
# ============================================================================
# Usage: gen_run_header "prefix"
# Sets: RUN_UTC, RUN_ID, TRACE_ID (exported)
gen_run_header() {
  local prefix="${1:-run}"
  
  # Deterministic timestamp
  RUN_UTC="$(utc_now)"
  
  # Run ID: prefix_YYYYMMDD_HHMMSS
  RUN_ID="${prefix}_$(date -u +"%Y%m%d_%H%M%S")"
  
  # Trace ID: deterministic 16-char hex from RUN_ID + timestamp
  TRACE_ID="$(printf "%s|%s" "${RUN_ID}" "${RUN_UTC}" | sha256sum | awk '{print $1}' | cut -c1-16)"
  
  export RUN_UTC RUN_ID TRACE_ID
}

# ============================================================================
# EVIDENCE MANIFEST GENERATION
# ============================================================================
# Global evidence file registry (append-only during script execution)
declare -a EVIDENCE_FILES=()

# Usage: add_evidence_file "/abs/path/to/file"
add_evidence_file() {
  local file="$1"
  [[ -f "$file" ]] || { warn "Evidence file does not exist: $file"; return 1; }
  EVIDENCE_FILES+=("$file")
}

# Usage: gen_evidence_manifest "/path/to/output/manifest.json" phase mode
# Generates MANIFEST.json with file list + SHA256 hashes
gen_evidence_manifest() {
  local output_path="$1"
  local phase="${2:-}"
  local mode="${3:-}"
  
  # Construct JSON metadata safely
  local extra_metadata="{}"
  if [[ -n "$phase" && -n "$mode" ]]; then
    extra_metadata=$(printf '{"phase":"%s","mode":"%s"}' "$phase" "$mode")
  fi
  
  need_cmd python3 || return "$EXIT_USAGE"
  
  # Export for Python
  export OC_OUTPUT_PATH="$output_path"
  export OC_RUN_ID="${RUN_ID:-unknown}"
  export OC_TRACE_ID="${TRACE_ID:-unknown}"
  export OC_RUN_UTC="${RUN_UTC:-$(utc_now)}"
  export OC_EXTRA_META="$extra_metadata"
  
  # Export file list (newline-separated)
  local files_list=""
  for f in "${EVIDENCE_FILES[@]}"; do
    files_list+="${f}"$'\n'
  done
  export OC_FILES_LIST="$files_list"
  
  python3 - <<'PY_MANIFEST'
import json, hashlib, os, sys

output_path = os.environ["OC_OUTPUT_PATH"]
run_id = os.environ.get("OC_RUN_ID", "unknown")
trace_id = os.environ.get("OC_TRACE_ID", "unknown")
run_utc = os.environ.get("OC_RUN_UTC", "unknown")
extra_meta_str = os.environ.get("OC_EXTRA_META", "{}")
try:
    extra_meta = json.loads(extra_meta_str)
except json.JSONDecodeError as e:
    print(f"ERROR parsing OC_EXTRA_META: {e}", file=sys.stderr)
    print(f"OC_EXTRA_META value: repr={repr(extra_meta_str)}", file=sys.stderr)
    print(f"OC_EXTRA_META length: {len(extra_meta_str)}", file=sys.stderr)
    sys.exit(1)
files_list = os.environ.get("OC_FILES_LIST", "").strip().split("\n")

def sha256_file(path):
    h = hashlib.sha256()
    try:
        with open(path, "rb") as f:
            for chunk in iter(lambda: f.read(1<<20), b""):
                h.update(chunk)
        return h.hexdigest()
    except Exception as e:
        print(f"ERROR: Could not hash {path}: {e}", file=sys.stderr)
        return None

manifest_files = []
for fpath in sorted(set(f for f in files_list if f)):
    if os.path.isfile(fpath):
        sha = sha256_file(fpath)
        if sha:
            manifest_files.append({"path": fpath, "sha256": sha})

manifest = {
    "artifact_id": run_id,
    "run_id": run_id,
    "trace_id": trace_id,
    "timestamp_utc": run_utc,
    "files": manifest_files
}

# Merge extra metadata
manifest.update(extra_meta)

# Ensure output directory exists
os.makedirs(os.path.dirname(output_path), exist_ok=True)

# Write with sorted keys (determinism)
with open(output_path, "w", encoding="utf-8") as f:
    json.dump(manifest, f, sort_keys=True, indent=2)

print(f"OK: Evidence manifest written to {output_path} ({len(manifest_files)} files)", file=sys.stderr)
PY_MANIFEST
}

# ============================================================================
# HELP SYSTEM
# ============================================================================
# Usage: show_help "script_name" "usage_line" "description" ["options_text"]
show_help() {
  local script_name="$1"
  local usage="$2"
  local description="$3"
  local options="${4:-}"
  
  cat <<HELP
$script_name - $description

Usage: $usage

${options:+Options:
$options
}
Environment:
  SOT_PATH  Path to Single Source of Truth document (fallback if not passed as arg)

Exit Codes:
  $EXIT_PASS  PASS     - All checks passed
  $EXIT_WARN  WARN     - Warnings present but non-blocking
  $EXIT_BLOCK  BLOCK    - Critical issues, cannot proceed
  $EXIT_USAGE  USAGE    - Usage error (missing/invalid arguments)
HELP
}

# ============================================================================
# JSON UTILITIES
# ============================================================================
# Validate JSON file (requires python3)
validate_json() {
  local file="$1"
  [[ -f "$file" ]] || { err "JSON file not found: $file"; return 1; }
  
  python3 -c "import json; json.load(open('$file', 'r', encoding='utf-8'))" 2>/dev/null
  return $?
}

# Canonicalize JSON (sorted keys) using jq if available, else python
canon_json() {
  local file="$1"
  local output="${2:-$file}"
  
  if command -v jq >/dev/null 2>&1; then
    jq -S . "$file" > "$output"
  else
    python3 - <<PY_CANON
import json
data = json.load(open("$file", "r", encoding="utf-8"))
with open("$output", "w", encoding="utf-8") as f:
    json.dump(data, f, sort_keys=True, indent=2)
PY_CANON
  fi
}

# ============================================================================
# YAML UTILITIES
# ============================================================================
# Validate YAML file (requires python3 + PyYAML)
validate_yaml() {
  local file="$1"
  [[ -f "$file" ]] || { err "YAML file not found: $file"; return 1; }
  
  python3 - <<PY_YAML 2>/dev/null
try:
    import yaml
except ImportError:
    import sys
    print("WARN: PyYAML not installed; skipping deep YAML validation", file=sys.stderr)
    sys.exit(0)

import pathlib
p = pathlib.Path("$file")
yaml.safe_load(p.read_text(encoding="utf-8"))
PY_YAML
  return $?
}

# ============================================================================
# DIFF UTILITIES  
# ============================================================================
# Compare two files, return 0 if identical, 1 if different
files_identical() {
  local file1="$1"
  local file2="$2"
  
  [[ -f "$file1" && -f "$file2" ]] || return 1
  cmp -s "$file1" "$file2"
}

# ============================================================================
# FINDINGS HELPERS (for audit scripts)
# ============================================================================
# Initialize findings array (call at start of script)
init_findings() {
  FINDINGS_JSON="[]"
  export FINDINGS_JSON
}

# Add finding to FINDINGS_JSON
# Usage: add_finding "S0|S1|S2|S3" "title" "evidence" "fix_steps" ["ssot_link1,ssot_link2"]
add_finding() {
  local severity="$1"
  local title="$2"
  local evidence="$3"
  local fix_steps="$4"
  local ssot_links="${5:-}"
  
  need_cmd python3 || return "$EXIT_USAGE"
  
  # Export variables to environment for safe Python access
  export OC_SEVERITY="$severity"
  export OC_TITLE="$title"
  export OC_EVIDENCE="$evidence"
  export OC_FIX_STEPS="$fix_steps"
  export OC_SSOT_LINKS="$ssot_links"
  export OC_FINDINGS_JSON="$FINDINGS_JSON"
  
  FINDINGS_JSON="$(python3 - <<'PY_FINDING'
import json, hashlib, os

# Get variables from environment
severity = os.environ.get("OC_SEVERITY", "")
title = os.environ.get("OC_TITLE", "")
evidence = os.environ.get("OC_EVIDENCE", "")
fix_steps = os.environ.get("OC_FIX_STEPS", "")
ssot_links_str = os.environ.get("OC_SSOT_LINKS", "")
findings_json_str = os.environ.get("OC_FINDINGS_JSON", "[]")

ssot_links = [s.strip() for s in ssot_links_str.split(",") if s.strip()]

norm = {
    "severity": severity,
    "title": title,
    "evidence": evidence,
    "fix_steps": fix_steps
}
if ssot_links:
    norm["ssot_links"] = ssot_links

# Generate stable finding ID from content
fid = hashlib.sha256(json.dumps(norm, sort_keys=True).encode()).hexdigest()[:16]
obj = {"id": f"F-{fid}", **norm}

arr = json.loads(findings_json_str)
arr.append(obj)
print(json.dumps(arr, sort_keys=True))
PY_FINDING
)"
  
  export FINDINGS_JSON
}

# ============================================================================
# VERDICT CALCULATION
# ============================================================================
# Calculate verdict from findings
# Sets: VERDICT (exported)
# Returns: EXIT_PASS, EXIT_WARN, or EXIT_BLOCK
calculate_verdict() {
  local ok="${1:-0}"
  local warn="${2:-0}"
  local err="${3:-0}"
  
  VERDICT="COMPLIANT"
  local exit_code="$EXIT_PASS"
  
  if [[ "$err" -gt 0 ]]; then
    VERDICT="BLOCKED"
    exit_code="$EXIT_BLOCK"
  elif [[ "$warn" -gt 0 ]]; then
    VERDICT="PASS_WITH_WARNINGS"
    exit_code="$EXIT_WARN"
  fi
  
  export VERDICT
  return "$exit_code"
}

# ============================================================================
# MODULE METADATA
# ============================================================================
# Mark this library as loaded
readonly OC_LIB_COMMON_LOADED=1
export OC_LIB_COMMON_LOADED
