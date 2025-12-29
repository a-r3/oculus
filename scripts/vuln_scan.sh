#!/usr/bin/env bash
# Vulnerability scanning script for Oculus
# TASK-062: Implement Vulnerability Scanning
#
# Uses govulncheck (official Go vulnerability scanner)
# Requires: govulncheck (go install golang.org/x/vuln/cmd/govulncheck@latest)

set -euo pipefail

# Configuration
GOVULNCHECK_VERSION="${GOVULNCHECK_VERSION:-latest}"
OUTPUT_DIR="./artifacts/security"
SCAN_REPORT="${OUTPUT_DIR}/vuln_scan_report.json"
BLOCK_ON_SEVERITY="${BLOCK_ON_SEVERITY:-HIGH}" # LOW, MODERATE, HIGH, CRITICAL

# Colors
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m'

log_info() {
    echo -e "${GREEN}[INFO]${NC} $*"
}

log_warn() {
    echo -e "${YELLOW}[WARN]${NC} $*"
}

log_error() {
    echo -e "${RED}[ERROR]${NC} $*"
}

# Check if govulncheck is installed
if ! command -v govulncheck >/dev/null 2>&1; then
    log_error "govulncheck not found"
    log_info "Install with: go install golang.org/x/vuln/cmd/govulncheck@${GOVULNCHECK_VERSION}"
    exit 1
fi

# Check version
INSTALLED_VERSION=$(govulncheck -version 2>&1 | head -n1 || echo "unknown")
log_info "Using govulncheck: $INSTALLED_VERSION"

# Ensure output directory exists
mkdir -p "$OUTPUT_DIR"

log_info "Scanning for vulnerabilities..."
log_info "Blocking threshold: $BLOCK_ON_SEVERITY"

# Run vulnerability scan
# Note: govulncheck exits with non-zero if vulnerabilities are found
set +e
govulncheck -json ./... > "$SCAN_REPORT" 2>&1
SCAN_EXIT_CODE=$?
set -e

if [ ! -f "$SCAN_REPORT" ]; then
    log_error "Scan failed: report not generated"
    exit 1
fi

log_info "Scan complete. Report: $SCAN_REPORT"

# Parse results (simplified - govulncheck JSON output structure)
# Count vulnerabilities by type
VULN_COUNT=$(grep -c '"type":"vulnerability"' "$SCAN_REPORT" 2>/dev/null || echo "0")

if [ "$VULN_COUNT" -eq 0 ]; then
    log_info "✅ No vulnerabilities found!"
    VERDICT="PASS"
else
    log_warn "⚠️  Found $VULN_COUNT vulnerability/vulnerabilities"
    VERDICT="WARN"
    
    # Check if we should block
    if [ "$BLOCK_ON_SEVERITY" = "LOW" ] || [ "$BLOCK_ON_SEVERITY" = "MODERATE" ] || [ "$BLOCK_ON_SEVERITY" = "HIGH" ] || [ "$BLOCK_ON_SEVERITY" = "CRITICAL" ]; then
        log_error "Blocking due to vulnerability findings (threshold: $BLOCK_ON_SEVERITY)"
        VERDICT="BLOCK"
    fi
fi

# Generate summary manifest
cat > "${OUTPUT_DIR}/vuln_scan_manifest.json" <<EOF
{
  "block_threshold": "${BLOCK_ON_SEVERITY}",
  "report_path": "${SCAN_REPORT}",
  "scan_exit_code": ${SCAN_EXIT_CODE},
  "scan_time_utc": "$(date -u +%Y-%m-%dT%H:%M:%SZ)",
  "tool": "govulncheck",
  "tool_version": "${INSTALLED_VERSION}",
  "verdict": "${VERDICT}",
  "vulnerability_count": ${VULN_COUNT}
}
EOF

log_info "Scan manifest: ${OUTPUT_DIR}/vuln_scan_manifest.json"

# Summary
log_info "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
log_info "Vulnerability scan complete!"
log_info "  Tool:            govulncheck"
log_info "  Vulnerabilities: $VULN_COUNT"
log_info "  Verdict:         $VERDICT"
log_info "  Report:          $SCAN_REPORT"
log_info "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"

# Exit with appropriate code
if [ "$VERDICT" = "BLOCK" ]; then
    log_error "Scan BLOCKED due to vulnerabilities"
    exit 1
elif [ "$VERDICT" = "WARN" ]; then
    log_warn "Scan completed with warnings"
    exit 0
else
    log_info "Scan PASSED"
    exit 0
fi
