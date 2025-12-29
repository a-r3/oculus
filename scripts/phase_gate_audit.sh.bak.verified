#!/usr/bin/env bash
# scripts/phase_gate_audit_v2.sh
# Profile-driven phase gate audit runner (SSOT-compliant rewrite)
set -euo pipefail

# Source common library
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/lib/common.sh" || {
  echo "ERROR: Cannot load lib/common.sh" >&2
  exit 3
}

# ============================================================================
# HELP
# ============================================================================
if [[ "${1:-}" == "--help" || "${1:-}" == "-h" ]]; then
  show_help \
    "phase_gate_audit.sh" \
    "./scripts/phase_gate_audit.sh <sot_path> <PHASE> <entry|closeout> [profile_path]" \
    "Profile-driven phase gate audit runner" \
    "  --help, -h    Show this help message

Arguments:
  sot_path      Path to Single Source of Truth document
  PHASE         Phase identifier (PHASE0, PHASE1, etc.)
  mode          Audit mode: 'entry' or 'closeout'
  profile_path  Optional: explicit profile path (default: phase_profiles/<PHASE>.yaml)"
  exit "$EXIT_PASS"
fi

# ============================================================================
# ARGUMENT PARSING
# ============================================================================
SOT_PATH="${1:-}"
PHASE="${2:-}"
MODE="${3:-entry}"
PROFILE_PATH="${4:-}"

[[ -n "$SOT_PATH" ]] || { err "Missing SOT path"; exit "$EXIT_USAGE"; }
[[ -n "$PHASE" ]] || { err "Missing PHASE"; exit "$EXIT_USAGE"; }
[[ -f "$SOT_PATH" ]] || { err "SoT not found: $SOT_PATH"; exit "$EXIT_USAGE"; }
[[ "$MODE" == "entry" || "$MODE" == "closeout" ]] || { err "MODE must be entry|closeout"; exit "$EXIT_USAGE"; }

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
ART_DIR="$ROOT/artifacts/audit/${PHASE}"
mkdir -p "$ART_DIR"

# Profile path resolution
if [[ -z "$PROFILE_PATH" ]]; then
  PROFILE_PATH="$ROOT/phase_profiles/${PHASE}.yaml"
fi
BASE_PROFILE="$ROOT/phase_profiles/base.yaml"

[[ -f "$PROFILE_PATH" ]] || { err "Profile not found: $PROFILE_PATH"; exit "$EXIT_USAGE"; }

# ============================================================================
# RUN HEADER
# ============================================================================
gen_run_header "gateaudit"
SOT_SHA="$(sha256_file "$SOT_PATH")"

OUT_MD="$ART_DIR/${MODE}_audit.md"
OUT_JSON="$ART_DIR/${MODE}_audit.json"
OUT_CMDS="$ART_DIR/${MODE}_commands_ran.md"
OUT_EVID="$ART_DIR/${MODE}_evidence_manifest.json"

# Commands log header
{
  echo "# Commands Ran — ${PHASE} ${MODE}"
  echo
  echo "- run_id: ${RUN_ID}"
  echo "- trace_id: ${TRACE_ID}"
  echo "- time_utc: ${RUN_UTC}"
  echo
} > "$OUT_CMDS"

cmd_log() {
  echo '```bash' >> "$OUT_CMDS"
  echo "$*" >> "$OUT_CMDS"
  echo '```' >> "$OUT_CMDS"
  echo >> "$OUT_CMDS"
}

# ============================================================================
# LOAD PROFILE (YAML → JSON via Python)
# ============================================================================
say \"== Loading Profile: $PROFILE_PATH ==\" >&2

PROFILE_JSON="$(python3 -c "
import yaml, json, sys
try:
    with open('$PROFILE_PATH', 'r', encoding='utf-8') as f:
        data = yaml.safe_load(f)
    print(json.dumps(data, sort_keys=True))
except Exception as e:
    print(f'ERROR parsing profile: {e}', file=sys.stderr)
    sys.exit(1)
")" || { err "Failed to parse profile YAML"; exit "$EXIT_USAGE"; }

# Extract mode configuration
MODE_CONFIG="$(echo "$PROFILE_JSON" | python3 -c "
import json, sys
data = json.load(sys.stdin)
modes = data.get('modes', {})
mode_data = modes.get('$MODE', {})
print(json.dumps(mode_data, sort_keys=True))
")"

# Check if mode inherits from another
INHERIT_FROM="$(echo "$MODE_CONFIG" | python3 -c "
import json, sys
data = json.load(sys.stdin)
print(data.get('inherit_from', ''))
")"

if [[ -n "$INHERIT_FROM" ]]; then
  say "Inheriting checks from mode: $INHERIT_FROM"
  # Merge inherited mode config (simplified: just merge checks arrays)
  MODE_CONFIG="$(echo "$PROFILE_JSON" | python3 -c "
import json, sys
data = json.load(sys.stdin)
modes = data.get('modes', {})
base_mode = modes.get('$INHERIT_FROM', {})
current_mode = modes.get('$MODE', {})

# Merge required_files
req_files = list(set(base_mode.get('required_files', []) + current_mode.get('required_files', [])))
current_mode['required_files'] = sorted(req_files)

# Merge required_dirs
req_dirs = list(set(base_mode.get('required_dirs', []) + current_mode.get('required_dirs', [])))
current_mode['required_dirs'] = sorted(req_dirs)

# Merge checks (base first, then current)
checks = base_mode.get('checks', []) + current_mode.get('checks', [])
current_mode['checks'] = checks

print(json.dumps(current_mode, sort_keys=True))
")"
fi

# ============================================================================
# INITIALIZE FINDINGS & COUNTERS
# ============================================================================
init_findings
OK=0
WARN=0
ERR=0

# ============================================================================
# CHECK: Required Directories
# ============================================================================
REQ_DIRS="$(echo "$MODE_CONFIG" | python3 -c "
import json, sys
data = json.load(sys.stdin)
for d in data.get('required_dirs', []):
    print(d)
")"

if [[ -n "$REQ_DIRS" ]]; then
  say "== Checking required directories ==" >&2
  while IFS= read -r dir; do
    [[ -z "$dir" ]] && continue
    if [[ -d "$ROOT/$dir" ]]; then
      say "OK  $dir"
      OK=$((OK + 1))
    else
      err "Missing required directory: $dir"
      add_finding "S1" "Missing required directory: $dir" "Expected: $ROOT/$dir" "Create directory: mkdir -p $ROOT/$dir"
      ERR=$((ERR + 1))
    fi
  done <<< "$REQ_DIRS"
fi

# ============================================================================
# CHECK: Required Files
# ============================================================================
REQ_FILES="$(echo "$MODE_CONFIG" | python3 -c "
import json, sys
data = json.load(sys.stdin)
for f in data.get('required_files', []):
    print(f)
")"

if [[ -n "$REQ_FILES" ]]; then
  say "== Checking required files ==" >&2
  while IFS= read -r file; do
    [[ -z "$file" ]] && continue
    if [[ -f "$ROOT/$file" ]]; then
      say "OK  $file"
      OK=$((OK + 1))
      add_evidence_file "$ROOT/$file"
    else
      err "Missing required file: $file"
      add_finding "S1" "Missing required file: $file" "Expected: $ROOT/$file" "Create file or update profile if not applicable"
      ERR=$((ERR + 1))
    fi
  done <<< "$REQ_FILES"
fi

# ============================================================================
# ALLOWLIST for cmd check type
# ============================================================================
is_cmd_allowed() {
  local cmd="$1"
  
  # Extract first word (command name)
  local cmd_name
  cmd_name="$(echo "$cmd" | awk '{print $1}')"
  
  # Allowlist
  case "$cmd_name" in
    # Scripts from this repo
    ./scripts/*.sh) return 0 ;;
    bash|sh) return 0 ;;
    python3|python) return 0 ;;
    # Safe readonly tools
    jq|sha256sum|sha256|shasum) return 0 ;;
    grep|rg|find|fd|ls|cat|head|tail|wc) return 0 ;;
    sed|awk|cut|sort|uniq) return 0 ;;
    git) return 0 ;;
    # Explicitly blocked
    curl|wget|nc|ssh|scp|rsync) return 1 ;;
    rm|mv|dd) return 1 ;;
    sudo|su) return 1 ;;
    *) 
      warn "Command not in allowlist: $cmd_name"
      return 1
      ;;
  esac
}

# ============================================================================
# EXECUTE CHECKS (Dynamic dispatch by type)
# ============================================================================
CHECKS_JSON="$(echo "$MODE_CONFIG" | python3 -c "
import json, sys
data = json.load(sys.stdin)
checks = data.get('checks', [])
print(json.dumps(checks, sort_keys=True))
")"

NUM_CHECKS="$(echo "$CHECKS_JSON" | python3 -c "import json, sys; print(len(json.load(sys.stdin)))")"

if [[ "$NUM_CHECKS" -gt 0 ]]; then
  say "== Executing ${NUM_CHECKS} profile-driven checks ==" >&2
  
  echo "$CHECKS_JSON" | python3 -c "
import json, sys
for check in json.load(sys.stdin):
    print(json.dumps(check, sort_keys=True))
" | while IFS= read -r check_json; do
    
    CHECK_ID="$(echo "$check_json" | python3 -c "import json, sys; print(json.load(sys.stdin).get('id', 'UNKNOWN'))")"
    CHECK_TYPE="$(echo "$check_json" | python3 -c "import json, sys; print(json.load(sys.stdin).get('type', 'unknown'))")"
    SEVERITY="$(echo "$check_json" | python3 -c "import json, sys; print(json.load(sys.stdin).get('severity_on_fail', 'S2'))")"
    
    say "Running: $CHECK_ID ($CHECK_TYPE)" >&2
    
    check_failed=0
    
    case "$CHECK_TYPE" in
      
      # ------------------------------------------------
      # sot_exists
      # ------------------------------------------------
      sot_exists)
        if [[ -f "$SOT_PATH" && -r "$SOT_PATH" ]]; then
          OK=$((OK + 1))
        else
          err "$CHECK_ID failed: SoT not accessible"
          add_finding "$SEVERITY" "$CHECK_ID: SoT file not accessible" "Path: $SOT_PATH" "Verify SoT file exists and is readable"
          check_failed=1
        fi
        ;;
      
      # ------------------------------------------------
      # yaml_parse
      # ------------------------------------------------
      yaml_parse)
        FILES_TO_CHECK="$(echo "$check_json" | python3 -c "
import json, sys
check = json.load(sys.stdin)
for f in check.get('files', []):
    print(f)
")"
        while IFS= read -r yfile; do
          [[ -z "$yfile" ]] && continue
          if validate_yaml "$ROOT/$yfile" 2>/dev/null; then
            say "  OK  YAML parse: $yfile"
            OK=$((OK + 1))
            add_evidence_file "$ROOT/$yfile"
          else
            err "$CHECK_ID failed: Invalid YAML: $yfile"
            add_finding "$SEVERITY" "$CHECK_ID: Invalid YAML" "File: $yfile" "Fix YAML syntax errors"
            check_failed=1
          fi
        done <<< "$FILES_TO_CHECK"
        ;;
      
      # ------------------------------------------------
      # json_parse
      # ------------------------------------------------
      json_parse)
        FILES_TO_CHECK="$(echo "$check_json" | python3 -c "
import json, sys
check = json.load(sys.stdin)
for f in check.get('files', []):
    print(f)
")"
        while IFS= read -r jfile; do
          [[ -z "$jfile" ]] && continue
          if validate_json "$ROOT/$jfile" 2>/dev/null; then
            say "  OK  JSON parse: $jfile"
            OK=$((OK + 1))
            add_evidence_file "$ROOT/$jfile"
          else
            err "$CHECK_ID failed: Invalid JSON: $jfile"
            add_finding "$SEVERITY" "$CHECK_ID: Invalid JSON" "File: $jfile" "Fix JSON syntax errors"
            check_failed=1
          fi
        done <<< "$FILES_TO_CHECK"
        ;;
      
      # ------------------------------------------------
      # json_canonical_jq
      # ------------------------------------------------
      json_canonical_jq)
        if ! command -v jq >/dev/null 2>&1; then
          warn "jq not installed; skipping canonical JSON check"
          WARN=$((WARN + 1))
        else
          FILES_TO_CHECK="$(echo "$check_json" | python3 -c "
import json, sys
check = json.load(sys.stdin)
for f in check.get('files', []):
    print(f)
")"
          while IFS= read -r jfile; do
            [[ -z "$jfile" ]] && continue
            CANON_TMP="$(mktemp)"
            jq -S . "$ROOT/$jfile" > "$CANON_TMP" 2>/dev/null || true
            if files_identical "$ROOT/$jfile" "$CANON_TMP"; then
              say "  OK  Canonical JSON: $jfile"
              OK=$((OK + 1))
            else
              warn "$CHECK_ID: JSON not canonical: $jfile"
              add_finding "$SEVERITY" "$CHECK_ID: JSON not canonically sorted" "File: $jfile" "Run: jq -S . $jfile | sponge $jfile (or use scripts/canon_json.sh)"
              if [[ "$SEVERITY" == "S0" || "$SEVERITY" == "S1" ]]; then
                check_failed=1
              else
                WARN=$((WARN + 1))
              fi
            fi
            rm -f "$CANON_TMP"
          done <<< "$FILES_TO_CHECK"
        fi
        ;;
      
      # ------------------------------------------------
      # md_has_h1
      # ------------------------------------------------
      md_has_h1)
        FILES_TO_CHECK="$(echo "$check_json" | python3 -c "
import json, sys
check = json.load(sys.stdin)
for f in check.get('files', []):
    print(f)
")"
        while IFS= read -r mdfile; do
          [[ -z "$mdfile" ]] && continue
          if grep -qE '^\#\s+' "$ROOT/$mdfile" 2>/dev/null; then
            say "  OK  H1 header found: $mdfile"
            OK=$((OK + 1))
          else
            warn "$CHECK_ID: No H1 header in: $mdfile"
            add_finding "$SEVERITY" "$CHECK_ID: Markdown missing H1 header" "File: $mdfile" "Add a top-level '# Title' header"
            if [[ "$SEVERITY" == "S0" || "$SEVERITY" == "S1" ]]; then
              check_failed=1
            else
              WARN=$((WARN + 1))
            fi
          fi
        done <<< "$FILES_TO_CHECK"
        ;;
      
      # ------------------------------------------------
      # file_exists
      # ------------------------------------------------
      file_exists)
        FPATH="$(echo "$check_json" | python3 -c "import json, sys; print(json.load(sys.stdin).get('path', ''))")"
        if [[ -e "$ROOT/$FPATH" ]]; then
          say "  OK  File exists: $FPATH"
          OK=$((OK + 1))
          if [[ -f "$ROOT/$FPATH" ]]; then
            add_evidence_file "$ROOT/$FPATH"
          fi
        else
          warn "$CHECK_ID: File does not exist: $FPATH"
          add_finding "$SEVERITY" "$CHECK_ID: File not found" "Path: $FPATH" "Create file or update profile"
          if [[ "$SEVERITY" == "S0" || "$SEVERITY" == "S1" ]]; then
            check_failed=1
          else
            WARN=$((WARN + 1))
          fi
        fi
        ;;
      
      # ------------------------------------------------
      # cmd
      # ------------------------------------------------
      cmd)
        CMD_TO_RUN="$(echo "$check_json" | python3 -c "import json, sys; print(json.load(sys.stdin).get('cmd', ''))")"
        EXPECTED_RC="$(echo "$check_json" | python3 -c "import json, sys; print(json.load(sys.stdin).get('expected_rc', '0'))")"
        EXPECT_STDOUT="$(echo "$check_json" | python3 -c "import json, sys; print(json.load(sys.stdin).get('expect_stdout_regex', ''))")"
        
        # Substitute $SOT variable
        CMD_TO_RUN="${CMD_TO_RUN//\$SOT/$SOT_PATH}"
        CMD_TO_RUN="${CMD_TO_RUN//\$SOT_PATH/$SOT_PATH}"
        CMD_TO_RUN="${CMD_TO_RUN//\$PHASE/$PHASE}"
        
        if ! is_cmd_allowed "$CMD_TO_RUN"; then
          err "$CHECK_ID: Command not allowlisted: $CMD_TO_RUN"
          add_finding "S1" "$CHECK_ID: Command blocked by allowlist" "Command: $CMD_TO_RUN" "Add command to allowlist in phase_gate_audit.sh or replace with safe alternative"
          check_failed=1
        else
          cmd_log "$CMD_TO_RUN"
          
          CMD_OUT="$(mktemp)"
          CMD_ERR="$(mktemp)"
          
          set +e
          eval "$CMD_TO_RUN" > "$CMD_OUT" 2> "$CMD_ERR"
          actual_rc=$?
          set -e
          
          if [[ "$actual_rc" -eq "$EXPECTED_RC" ]]; then
            # Check stdout regex if specified
            if [[ -n "$EXPECT_STDOUT" ]]; then
              if grep -qE "$EXPECT_STDOUT" "$CMD_OUT"; then
                say "  OK  Command executed successfully (rc=$actual_rc, stdout matched)"
                OK=$((OK + 1))
              else
                err "$CHECK_ID failed: stdout did not match regex"
                add_finding "$SEVERITY" "$CHECK_ID: Command stdout mismatch" "Expected regex: $EXPECT_STDOUT" "Review command output in $CMD_OUT"
                check_failed=1
              fi
            else
              say "  OK  Command executed successfully (rc=$actual_rc)"
              OK=$((OK + 1))
            fi
          else
            err "$CHECK_ID failed: exit code $actual_rc (expected $EXPECTED_RC)"
            add_finding "$SEVERITY" "$CHECK_ID: Command failed" "Exit code: $actual_rc (expected $EXPECTED_RC). Command: $CMD_TO_RUN" "Review error in $CMD_ERR"
            check_failed=1
          fi
          
          rm -f "$CMD_OUT" "$CMD_ERR"
        fi
        ;;
      
      # ------------------------------------------------
      # unknown type
      # ------------------------------------------------
      *)
        warn "Unknown check type: $CHECK_TYPE"
        add_finding "S2" "$CHECK_ID: Unknown check type" "Type: $CHECK_TYPE" "Update profile to use valid check type (see phase_profiles/README.md)"
        WARN=$((WARN + 1))
        ;;
    esac
    
    # Track failures
    if [[ "$check_failed" -eq 1 ]]; then
      if [[ "$SEVERITY" == "S0" || "$SEVERITY" == "S1" ]]; then
        ERR=$((ERR + 1))
      else
        WARN=$((WARN + 1))
      fi
    fi
    
  done
fi

# ============================================================================
# CALCULATE VERDICT
# ============================================================================
calculate_verdict "$OK" "$WARN" "$ERR"
verdict_exit=$?

say "" >&2
say "== Verdict ==" >&2
say "OK: $OK, WARN: $WARN, ERR: $ERR" >&2
say "Verdict: $VERDICT" >&2

# ============================================================================
# GENERATE EVIDENCE MANIFEST
# ============================================================================
add_evidence_file "$SOT_PATH"
add_evidence_file "$PROFILE_PATH"
[[ -f "$BASE_PROFILE" ]] && add_evidence_file "$BASE_PROFILE"
add_evidence_file "${BASH_SOURCE[0]}"

gen_evidence_manifest "$OUT_EVID" "$PHASE" "$MODE"

# ============================================================================
# WRITE JSON REPORT
# ============================================================================
export OC_RUN_ID="$RUN_ID"
export OC_TRACE_ID="$TRACE_ID"
export OC_RUN_UTC="$RUN_UTC"
export OC_MODE="$MODE"
export OC_PHASE="$PHASE"
export OC_SOT_PATH="$SOT_PATH"
export OC_SOT_SHA="$SOT_SHA"
export OC_PROFILE_PATH="$PROFILE_PATH"
export OC_VERDICT="$VERDICT"
export OC_OK="$OK"
export OC_WARN="$WARN"
export OC_ERR="$ERR"
export OC_FINDINGS_JSON="$FINDINGS_JSON"
export OC_OUT_JSON="$OUT_JSON"

python3 - <<'PY_JSON_REPORT'
import json, os

report = {
  "run_header": {
    "run_id": os.environ["OC_RUN_ID"],
    "trace_id": os.environ["OC_TRACE_ID"],
    "time_utc": os.environ["OC_RUN_UTC"],
    "mode": os.environ["OC_MODE"],
    "phase": os.environ["OC_PHASE"],
    "sot_path": os.environ["OC_SOT_PATH"],
    "sot_sha256": os.environ["OC_SOT_SHA"],
    "profile_path": os.environ["OC_PROFILE_PATH"],
  },
  "summary": {
    "ok": int(os.environ["OC_OK"]),
    "warnings": int(os.environ["OC_WARN"]),
    "errors": int(os.environ["OC_ERR"]),
    "verdict": os.environ["OC_VERDICT"],
  },
  "findings": json.loads(os.environ["OC_FINDINGS_JSON"]),
  "deliverables": {
    "files_written": [
      os.environ["OC_OUT_JSON"],
      os.path.dirname(os.environ["OC_OUT_JSON"]) + f"/{os.environ['OC_MODE']}_audit.md",
      os.path.dirname(os.environ["OC_OUT_JSON"]) + f"/{os.environ['OC_MODE']}_commands_ran.md",
      os.path.dirname(os.environ["OC_OUT_JSON"]) + f"/{os.environ['OC_MODE']}_evidence_manifest.json",
    ]
  }
}

with open(os.environ["OC_OUT_JSON"], "w", encoding="utf-8") as f:
  json.dump(report, f, sort_keys=True, indent=2)
PY_JSON_REPORT

# ============================================================================
# WRITE MARKDOWN REPORT
# ============================================================================
python3 - <<'PY_MD_REPORT'
import json, os

OUT_MD = os.path.dirname(os.environ["OC_OUT_JSON"]) + f"/{os.environ['OC_MODE']}_audit.md"

with open(os.environ["OC_OUT_JSON"], "r", encoding="utf-8") as f:
  data = json.load(f)

h = data["run_header"]
s = data["summary"]
findings = data["findings"]

lines = []
lines.append(f"# {h['phase']} — {h['mode'].title()} Audit")
lines.append("")
lines.append("## Run Header")
lines.append(f"- run_id: {h['run_id']}")
lines.append(f"- trace_id: {h['trace_id']}")
lines.append(f"- time_utc: {h['time_utc']}")
lines.append(f"- sot_path: `{h['sot_path']}`")
lines.append(f"- sot_sha256: `{h['sot_sha256']}`")
lines.append(f"- profile_path: `{h['profile_path']}`")
lines.append("")
lines.append("## Summary")
lines.append(f"- ok: {s['ok']}")
lines.append(f"- warnings: {s['warnings']}")
lines.append(f"- errors: {s['errors']}")
lines.append(f"- verdict: **{s['verdict']}**")
lines.append("")
lines.append("## Findings")
if not findings:
  lines.append("- None")
else:
  for f in findings:
    lines.append(f"### {f['id']} — {f['severity']} — {f['title']}")
    lines.append("")
    lines.append(f"**Evidence:** `{f['evidence']}`")
    lines.append("")
    lines.append("**Fix steps:**")
    lines.append(f"- {f['fix_steps']}")
    if 'ssot_links' in f and f['ssot_links']:
      lines.append("")
      lines.append("**SSOT Links:**")
      for link in f['ssot_links']:
        lines.append(f"- {link}")
    lines.append("")

with open(OUT_MD, "w", encoding="utf-8") as fp:
  fp.write("\n".join(lines))
PY_MD_REPORT

say "" >&2
say "OK  Wrote $OUT_MD" >&2
say "OK  Wrote $OUT_JSON" >&2
say "OK  Wrote $OUT_CMDS" >&2
say "OK  Wrote $OUT_EVID" >&2

exit "$verdict_exit"
