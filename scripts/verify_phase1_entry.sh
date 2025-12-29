#!/usr/bin/env bash
set -euo pipefail
source "$(dirname "$0")/lib.sh"

SOT_PATH="${1:-${SOT_PATH:-}}"
SKIP_BOOTSTRAP="${SKIP_BOOTSTRAP:-0}"

if [[ -z "${SOT_PATH}" ]]; then
  err "Usage: scripts/verify_phase1_entry.sh path/to/sot.md"
  exit 2
fi
if [[ ! -f "${SOT_PATH}" ]]; then
  err "SoT file not found: ${SOT_PATH}"
  exit 2
fi

need_cmd python3
mk_run_ids "phase1entryverify"

FAIL=0
WARN=0
SOT_SHA="$(sha256_file "${SOT_PATH}")"

say "== Phase 1 Entry Audit Verification =="
say "run_id:   ${RUN_ID}"
say "trace_id: ${TRACE_ID}"
say "time_utc: ${RUN_UTC}"
say "mode:     SAFE"
say "sot_path: ${SOT_PATH}"
say "sot_sha256: ${SOT_SHA}"
say ""

REQ_FILES=(
  "artifacts/audit/phase1_entry_audit.md"
  "artifacts/audit/phase1_entry_audit.json"
  "artifacts/audit/phase1_entry_evidence_manifest.json"
  "docs/PHASE1_ENTRY_CHECKLIST.md"
)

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

say "== Validate JSON parse =="
for j in "artifacts/audit/phase1_entry_audit.json" "artifacts/audit/phase1_entry_evidence_manifest.json"; do
  if [[ -f "${j}" ]]; then
    if python3 -c "import json; json.load(open('${j}','r',encoding='utf-8'))" >/dev/null 2>&1; then
      say "OK  JSON parse ${j}"
    else
      err "Invalid JSON: ${j}"
      FAIL=$((FAIL+1))
    fi
  fi
done
say ""

say "== Semantic checks =="
python3 - <<PY >/tmp/phase1_sem.txt 2>/tmp/phase1_sem.err || true
import json
from pathlib import Path

sot_sha = "${SOT_SHA}"
audit_p = Path("artifacts/audit/phase1_entry_audit.json")
man_p = Path("artifacts/audit/phase1_entry_evidence_manifest.json")

issues = []

if audit_p.exists():
    audit = json.loads(audit_p.read_text(encoding="utf-8"))
    rh = audit.get("run_header") or audit.get("header") or {}
    if not rh:
        issues.append("audit.json missing run header (run_header/header).")
    else:
        if rh.get("sot_hash_sha256") and rh["sot_hash_sha256"] != sot_sha:
            issues.append(f"audit.json sot_hash_sha256 mismatch: got={rh['sot_hash_sha256']} expected={sot_sha}")
    if "verdict" not in audit:
        issues.append("audit.json missing verdict.")
    if "findings" not in audit:
        issues.append("audit.json missing findings (expected list, can be empty).")

if man_p.exists():
    man = json.loads(man_p.read_text(encoding="utf-8"))
    src = man.get("source") or {}
    if src.get("sha256") and src["sha256"] != sot_sha:
        issues.append(f"evidence_manifest source.sha256 mismatch: got={src['sha256']} expected={sot_sha}")
    files = man.get("files")
    if not isinstance(files, list):
        issues.append("evidence_manifest missing files[].")
    else:
        required = [
          "artifacts/audit/phase1_entry_audit.md",
          "artifacts/audit/phase1_entry_audit.json",
          "artifacts/audit/phase1_entry_evidence_manifest.json",
          "docs/PHASE1_ENTRY_CHECKLIST.md",
        ]
        present = {f.get("path") for f in files if isinstance(f, dict)}
        missing = [p for p in required if p not in present]
        if missing:
            issues.append(f"evidence_manifest does not cover required paths: {missing}")

print("OK" if not issues else "\n".join(issues))
PY

SEM="$(cat /tmp/phase1_sem.txt || true)"
if [[ "${SEM}" != "OK" ]]; then
  err "Semantic checks failed:"
  printf '%s\n' "${SEM}" >&2
  FAIL=$((FAIL+1))
else
  say "OK  Semantic checks"
fi
say ""

say "== Verify evidence manifest hashes match filesystem =="
python3 - <<'PY' >/tmp/phase1_hash.txt 2>/tmp/phase1_hash.err || true
import json, hashlib
from pathlib import Path

man_p = Path("artifacts/audit/phase1_entry_evidence_manifest.json")
if not man_p.exists():
    raise SystemExit("MISSING_MANIFEST")

man = json.loads(man_p.read_text(encoding="utf-8"))
files = man.get("files", [])
missing, mismatches = [], []
for it in files:
    if not isinstance(it, dict):
        continue
    path = it.get("path")
    exp = it.get("sha256")
    if not path or not exp:
        continue
    p = Path(path)
    if not p.exists():
        missing.append(path); continue
    got = hashlib.sha256(p.read_bytes()).hexdigest()
    if got != exp:
        mismatches.append((path, exp, got))

if missing:
    print("MISSING_FILES:")
    print("\n".join(missing))
    raise SystemExit(1)

if mismatches:
    print("HASH_MISMATCHES:")
    for path, exp, got in mismatches:
        print(f"{path}\n  expected: {exp}\n  got:      {got}")
    raise SystemExit(1)

print("OK")
PY

HASHCHK="$(cat /tmp/phase1_hash.txt || true)"
if [[ "${HASHCHK}" != "OK" ]]; then
  err "Evidence manifest hash check failed:"
  printf '%s\n' "${HASHCHK}" >&2
  FAIL=$((FAIL+1))
else
  say "OK  Evidence manifest hashes match"
fi
say ""

if [[ "${SKIP_BOOTSTRAP}" != "1" ]]; then
  say "== Re-run bootstrap verifier (recommended) =="
  if [[ -x "scripts/verify_bootstrap.sh" ]]; then
    set +e
    OUT="$(./scripts/verify_bootstrap.sh "${SOT_PATH}" 2>&1)"
    RC=$?
    set -e
    printf '%s\n' "${OUT}"
    if [[ $RC -ne 0 ]]; then
      warn "verify_bootstrap.sh returned non-zero (${RC})"
      WARN=$((WARN+1))
    else
      if ! printf '%s\n' "${OUT}" | grep -qE 'BOOTSTRAP_VERIFICATION:\s+PASS'; then
        warn "Bootstrap verifier did not print PASS; review output."
        WARN=$((WARN+1))
      fi
    fi
  else
    warn "scripts/verify_bootstrap.sh not executable/not found; skipped."
    WARN=$((WARN+1))
  fi
  say ""
fi

say "== Verdict =="
if [[ "${FAIL}" -gt 0 ]]; then
  err "PHASE1_ENTRY_VERIFICATION: FAIL (blocking issues=${FAIL}, warnings=${WARN})"
  exit 1
fi
if [[ "${WARN}" -gt 0 ]]; then
  warn "PHASE1_ENTRY_VERIFICATION: PASS_WITH_WARNINGS (warnings=${WARN})"
  exit 0
fi
say "PHASE1_ENTRY_VERIFICATION: PASS"
exit 0
