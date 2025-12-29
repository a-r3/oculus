#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
T="$ROOT/ssot/templates"
mkdir -p "$T"

mk() {
  local p="$1"
  local name="$T/$p"
  if [[ -f "$name" ]]; then
    echo "OK: exists $name"
    return 0
  fi
  cat > "$name" <<'EOT'
# TEMPLATE

Replace this header and fill sections.

## Metadata
- ID:
- Status:
- Date (UTC):

## Body
- ...

## Evidence
- Paths / hashes / commands
EOT
  echo "OK: created $name"
}

mk "CR-template.md"
mk "ADR-template.md"
mk "CTX-template.md"
mk "INV-template.md"
mk "SPEC-template.md"
mk "RELEASE-CHECKLIST.md"
mk "INCIDENT-REPORT.md"

echo "OK: templates initialized in ssot/templates/"
