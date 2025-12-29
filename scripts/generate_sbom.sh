#!/usr/bin/env bash
# SBOM generation script for Oculus  
# TASK-061: Implement SBOM Generation
#
# Uses syft to generate Software Bill of Materials in SPDX JSON format
# Requires: syft (https://github.com/anchore/syft)

set -euo pipefail

# Configuration
SYFT_VERSION="${SYFT_VERSION:-v1.0.1}"
SBOM_FORMAT="${SBOM_FORMAT:-spdx-json}"
OUTPUT_DIR="./dist"
SBOM_FILE="${OUTPUT_DIR}/oculus_sbom.${SBOM_FORMAT//-/_}.json"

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

# Check if syft is installed
if ! command -v syft >/dev/null 2>&1; then
    log_error "syft not found. Install from: https://github.com/anchore/syft"
    log_info "Quick install: curl -sSfL https://raw.githubusercontent.com/anchore/syft/main/install.sh | sh -s -- -b /usr/local/bin"
    exit 1
fi

# Check syft version
INSTALLED_VERSION=$(syft version | grep -oP 'Version:\s+\K[^ ]+' || echo "unknown")
log_info "Using syft version: $INSTALLED_VERSION"

if [ "$INSTALLED_VERSION" != "$SYFT_VERSION" ] && [ "$INSTALLED_VERSION" != "${SYFT_VERSION#v}" ]; then
    log_warn "Expected syft $SYFT_VERSION, found $INSTALLED_VERSION"
    log_warn "Proceeding anyway, but results may differ"
fi

# Ensure output directory exists
mkdir -p "$OUTPUT_DIR"

log_info "Generating SBOM in $SBOM_FORMAT format"
log_info "Scanning Go module: $(pwd)"

# Generate SBOM
syft dir:. \
    --output "$SBOM_FORMAT=$SBOM_FILE" \
    --exclude './dist' \
    --exclude './build' \
    --exclude './.oculus' \
    --quiet

if [ ! -f "$SBOM_FILE" ]; then
    log_error "SBOM generation failed: $SBOM_FILE not found"
    exit 1
fi

SBOM_SIZE=$(du -h "$SBOM_FILE" | cut -f1)
log_info "SBOM generated successfully: $SBOM_FILE ($SBOM_SIZE)"

# Generate checksum
log_info "Generating SHA256 checksum"
(cd "$OUTPUT_DIR" && sha256sum "$(basename "$SBOM_FILE")" > "$(basename "$SBOM_FILE").sha256")

CHECKSUM=$(cat "${SBOM_FILE}.sha256" | cut -d' ' -f1)
log_info "Checksum: $CHECKSUM"

# Count dependencies
PACKAGE_COUNT=$(jq '[.packages[]?] | length' "$SBOM_FILE" 2>/dev/null || echo "unknown")
log_info "Total packages in SBOM: $PACKAGE_COUNT"

# Summary
log_info "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
log_info "SBOM generation complete!"
log_info "  Format:   $SBOM_FORMAT"
log_info "  File:     $SBOM_FILE"
log_info "  Checksum: ${SBOM_FILE}.sha256"
log_info "  Packages: $PACKAGE_COUNT"
log_info "  Size:     $SBOM_SIZE"
log_info "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"

# Generate metadata manifest
cat > "${OUTPUT_DIR}/sbom_manifest.json" <<EOF
{
  "checksum_sha256": "${CHECKSUM}",
  "format": "${SBOM_FORMAT}",
  "generated_time_utc": "$(date -u +%Y-%m-%dT%H:%M:%SZ)",
  "package_count": ${PACKAGE_COUNT},
  "path": "${SBOM_FILE}",
  "size_bytes": $(stat -c%s "$SBOM_FILE"),
  "tool": "syft",
  "tool_version": "${INSTALLED_VERSION}"
}
EOF

log_info "SBOM manifest: ${OUTPUT_DIR}/sbom_manifest.json"
