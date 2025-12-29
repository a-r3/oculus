#!/usr/bin/env bash
# scripts/verify_bootstrap.sh
# Deterministic bootstrap verification (SoT-index + governance scaffolding)
set -euo pipefail

# Source common library
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/lib/common.sh" 2>/dev/null || {
  readonly EXIT_PASS=0
  readonly EXIT_WARN=1
  readonly EXIT_BLOCK=2
  readonly EXIT_USAGE=3
  say()  { printf '%s\n' "$*"; }
  err()  { printf 'ERROR: %s\n' "$*" >&2; }
  warn() { printf 'WARN:  %s\n' "$*" >&2; }
  sha256_file() { sha256sum "$1" | awk '{print $1}'; }
}

if [[ "${1:-}" == "--help" || "${1:-}" == "-h" ]]; then
  show_help \
    "verify_bootstrap.sh" \
    "./scripts/verify_bootstrap.sh <sot_path>" \
    "Verify Phase 0 bootstrap deliverables and governance scaffolding" \
    "  --help, -h    Show this help message"
  exit "$EXIT_PASS"
fi

# ----------------------------
# Config / Inputs
# ----------------------------
SOT_PATH="${1:-${SOT_PATH:-}}"

if [[ -z "${SOT_PATH}" ]]; then
  err "SoT path not provided."
  say "Usage: scripts/verify_bootstrap.sh path/to/sot.md"
  say "Or set env: SOT_PATH=path/to/sot.md"
  exit "$EXIT_USAGE"
fi

if [[ ! -f "${SOT_PATH}" ]]; then
  err "SoT file not found: ${SOT_PATH}"
  exit "$EXIT_USAGE"
fi

ROOT="$(pwd)"
FAIL=0
WARN=0

need_cmd() {
  command -v "$1" >/dev/null 2>&1 || { warn "Missing optional dependency: $1"; return 1; }
  return 0
}

# ----------------------------
# Run header
# ----------------------------
gen_run_header "bootverify"
SOT_SHA="$(sha256_file "${SOT_PATH}")"

say "== Bootstrap Verification =="
say "run_id:   ${RUN_ID}"
say "trace_id: ${TRACE_ID}"
say "time_utc: ${RUN_UTC}"
say "sot_path: ${SOT_PATH}"
say "sot_sha256: ${SOT_SHA}"
say ""

# ----------------------------
# Required outputs (bootstrap)
# ----------------------------
REQ_FILES=(
  "artifacts/sot/sot_index.json"
  "artifacts/sot/sot_index.md"
  "docs/ROADMAP.md"
  "docs/PHASES.md"
  "docs/TASKS.md"
  "docs/QUALITY_GATES.md"
  "docs/SECURITY_POLICY.md"
  "docs/OPERATING_RULES.md"
)

# Governance dir: prefer .antigravity, else .project
GOV_DIR=""
if [[ -d ".antigravity" ]]; then
  GOV_DIR=".antigravity"
elif [[ -d ".project" ]]; then
  GOV_DIR=".project"
else
  err "Neither .antigravity/ nor .project/ exists."
  FAIL=$((FAIL+1))
fi

if [[ -n "${GOV_DIR}" ]]; then
  REQ_FILES+=(
    "${GOV_DIR}/rules.md"
    "${GOV_DIR}/definitions/tool_allowlists.yaml"
    "${GOV_DIR}/definitions/finding_taxonomy.yaml"
    "${GOV_DIR}/definitions/audit_requirements.yaml"
  )
fi

say "== Check required files exist =="
for f in "${REQ_FILES[@]}"; do
  if [[ ! -f "${f}" ]]; then
    err "Missing required file: ${f}"
    FAIL=$((FAIL+1))
  else
    say "OK  ${f}"
  fi
done
say ""

# ----------------------------
# Minimal content checks (docs)
# ----------------------------
say "== Check docs have at least one H1 =="
DOCS_TO_CHECK=(
  "artifacts/sot/sot_index.md"
  "docs/ROADMAP.md"
  "docs/PHASES.md"
  "docs/TASKS.md"
  "docs/QUALITY_GATES.md"
  "docs/SECURITY_POLICY.md"
  "docs/OPERATING_RULES.md"
)
for f in "${DOCS_TO_CHECK[@]}"; do
  if [[ -f "${f}" ]]; then
    if ! grep -qE '^\#\s+' "${f}"; then
      warn "No H1 header found in: ${f}"
      WARN=$((WARN+1))
    else
      say "OK  ${f}"
    fi
  fi
done
say ""

# ----------------------------
# Validate sot_index.json (schema-lite)
# ----------------------------
SOT_INDEX="artifacts/sot/sot_index.json"
say "== Validate sot_index.json =="
if [[ -f "${SOT_INDEX}" ]]; then
  # Validate JSON parse (python is expected on dev machines)
  if python3 -c "import json,sys; json.load(open('${SOT_INDEX}','r',encoding='utf-8'))" >/dev/null 2>&1; then
    say "OK  JSON parse"
  else
    err "Invalid JSON: ${SOT_INDEX}"
    FAIL=$((FAIL+1))
  fi

  # Validate required keys + SoT hash match
  python3 - <<PY >/tmp/bootverify_sot_index_check.txt 2>/tmp/bootverify_sot_index_check.err || true
import json, hashlib
from pathlib import Path

sot_index_path = Path("${SOT_INDEX}")
sot_path = Path("${SOT_PATH}")
expected_sha = "${SOT_SHA}"

data = json.loads(sot_index_path.read_text(encoding="utf-8"))

missing = []
for k in ["source","constraints","deliverables","phases","gates","policies"]:
    if k not in data: missing.append(k)

src = data.get("source", {})
src_path = src.get("path")
src_sha = src.get("sha256")

issues = []
if missing:
    issues.append(f"Missing top-level keys: {missing}")

if src_path is None:
    issues.append("source.path missing")
elif src_path != str(sot_path):
    issues.append(f"source.path mismatch: got={src_path} expected={sot_path}")

if src_sha is None:
    issues.append("source.sha256 missing")
elif src_sha != expected_sha:
    issues.append(f"source.sha256 mismatch: got={src_sha} expected={expected_sha}")

# Determinism hint: ensure keys sorted in file (format-level check if jq present is handled in bash)
print("\n".join(issues) if issues else "OK")
PY
  CHECK_RES="$(cat /tmp/bootverify_sot_index_check.txt || true)"
  if [[ "${CHECK_RES}" != "OK" ]]; then
    err "sot_index.json semantic checks failed:"
    printf '%s\n' "${CHECK_RES}" >&2
    FAIL=$((FAIL+1))
  else
    say "OK  Required keys + SoT hash/path match"
  fi

  # Optional: check canonical formatting (jq -S)
  if need_cmd jq; then
    CANON="$(mktemp)"
    jq -S . "${SOT_INDEX}" > "${CANON}" 2>/dev/null || true
    if [[ -s "${CANON}" ]]; then
      if ! cmp -s "${SOT_INDEX}" "${CANON}"; then
        warn "sot_index.json is valid but not canonical-formatted (jq -S . differs). Consider formatting deterministically."
      else
        say "OK  Canonical JSON formatting (jq -S)"
      fi
    fi
    rm -f "${CANON}"
  fi
fi
say ""

# ----------------------------
# Optional: YAML sanity checks
# ----------------------------
say "== Validate YAML files (basic) =="
YAML_FILES=()
if [[ -n "${GOV_DIR}" ]]; then
  YAML_FILES+=(
    "${GOV_DIR}/definitions/tool_allowlists.yaml"
    "${GOV_DIR}/definitions/finding_taxonomy.yaml"
    "${GOV_DIR}/definitions/audit_requirements.yaml"
  )
fi

if need_cmd python3; then
  for y in "${YAML_FILES[@]}"; do
    if [[ -f "${y}" ]]; then
      # lightweight YAML parse if PyYAML exists; otherwise just ensure non-empty
      if python3 - <<PY >/dev/null 2>&1
try:
    import yaml
except Exception:
    raise SystemExit(2)
import pathlib
p = pathlib.Path("${y}")
yaml.safe_load(p.read_text(encoding="utf-8"))
PY
      then
        say "OK  YAML parse ${y}"
      else
        if python3 -c "import importlib; importlib.import_module('yaml')" >/dev/null 2>&1; then
          err "Invalid YAML: ${y}"
          FAIL=$((FAIL+1))
        else
          if [[ ! -s "${y}" ]]; then
            err "Empty YAML file: ${y}"
            FAIL=$((FAIL+1))
          else
            warn "PyYAML not installed; skipped deep YAML parse for ${y}"
          fi
        fi
      fi
    fi
  done
fi
say ""

# ----------------------------
# Optional: Git-based “no implementation in bootstrap” check
# ----------------------------
say "== Check bootstrap scope (git optional) =="
if command -v git >/dev/null 2>&1 && git rev-parse --is-inside-work-tree >/dev/null 2>&1; then
  # Changes since HEAD (uncommitted) are evaluated; adjust if you want against a tag/commit.
  CHANGED="$(git status --porcelain | awk '{print $2}' | sort -u || true)"
  if [[ -z "${CHANGED}" ]]; then
    say "OK  No uncommitted changes detected."
  else
    say "Changed files (uncommitted):"
    printf '%s\n' "${CHANGED}" | sed 's/^/ - /'

    # Allowed prefixes for bootstrap scaffolding
    ALLOW_PREFIXES_REGEX='^(artifacts/sot/|docs/|\.antigravity/|\.project/|README\.md$|LICENSE$)'

    BAD=0
    while IFS= read -r p; do
      [[ -z "${p}" ]] && continue
      if ! [[ "${p}" =~ ${ALLOW_PREFIXES_REGEX} ]]; then
        warn "Potential implementation-scope change during bootstrap: ${p}"
        BAD=$((BAD+1))
      fi
    done <<< "${CHANGED}"

    if [[ "${BAD}" -gt 0 ]]; then
      warn "Bootstrap scope check raised ${BAD} warning(s). Review changes."
    else
      say "OK  Bootstrap-only paths changed."
    fi
  fi
else
  warn "Not a git repo (or git missing); skipped bootstrap-scope diff checks."
fi
say ""

# ----------------------------
# Verdict
# ----------------------------
say "== Verdict =="
if [[ "${FAIL}" -gt 0 ]]; then
  err "BOOTSTRAP_VERIFICATION: FAIL (blocking issues=${FAIL}, warnings=${WARN})"
  exit 1
fi

if [[ "${WARN}" -gt 0 ]]; then
  warn "BOOTSTRAP_VERIFICATION: PASS_WITH_WARNINGS (warnings=${WARN})"
else
  say "BOOTSTRAP_VERIFICATION: PASS"
fi
exit 0

