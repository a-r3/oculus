#!/usr/bin/env bash
# Packaging script for Oculus — Linux binary + tarball
# TASK-060: Implement Packaging Pipeline
#
# Produces:
#   - oculus_${VERSION}_${OS}_${ARCH} binary
#   - oculus_${VERSION}_${OS}_${ARCH}.tar.gz tarball
#   - oculus_${VERSION}_${OS}_${ARCH}.tar.gz.sha256 checksum

set -euo pipefail

# Configuration
VERSION="${VERSION:-dev}"
OS="${GOOS:-linux}"
ARCH="${GOARCH:-amd64}"
BUILD_DIR="./build"
DIST_DIR="./dist"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

log_info() {
    echo -e "${GREEN}[INFO]${NC} $*"
}

log_warn() {
    echo -e "${YELLOW}[WARN]${NC} $*"
}

log_error() {
    echo -e "${RED}[ERROR]${NC} $*"
}

# Detect version from git if available
if [ "$VERSION" = "dev" ] && command -v git >/dev/null 2>&1; then
    if git describe --tags --exact-match 2>/dev/null; then
        VERSION=$(git describe --tags --exact-match 2>/dev/null)
        log_info "Detected git tag version: $VERSION"
    elif git rev-parse --short HEAD >/dev/null 2>&1; then
        VERSION="dev-$(git rev-parse --short HEAD)"
        log_info "Using git commit version: $VERSION"
    fi
fi

log_info "Building Oculus v${VERSION} for ${OS}/${ARCH}"

# Create directories
mkdir -p "$BUILD_DIR" "$DIST_DIR"

# Build binary
BINARY_NAME="oculus_${VERSION}_${OS}_${ARCH}"
log_info "Building binary: $BINARY_NAME"

CGO_ENABLED=0 GOOS="$OS" GOARCH="$ARCH" go build \
    -ldflags="-s -w -X main.Version=$VERSION" \
    -o "${BUILD_DIR}/${BINARY_NAME}" \
    ./cmd/oculus

if [ ! -f "${BUILD_DIR}/${BINARY_NAME}" ]; then
    log_error "Build failed: binary not found at ${BUILD_DIR}/${BINARY_NAME}"
    exit 1
fi

log_info "Binary built successfully: $(du -h "${BUILD_DIR}/${BINARY_NAME}" | cut -f1)"

# Create tarball
TARBALL_NAME="${BINARY_NAME}.tar.gz"
log_info "Creating tarball: $TARBALL_NAME"

# Build tarball with binary and optional docs
TARBALL_FILES="-C $BUILD_DIR $BINARY_NAME"

# Add optional documentation files if they exist
if [ -f "README.md" ]; then
    TARBALL_FILES="$TARBALL_FILES -C .. README.md"
fi

if [ -f "LICENSE" ]; then
    TARBALL_FILES="$TARBALL_FILES -C .. LICENSE"
fi

if [ -f "docs/INSTALLATION.md" ]; then
    TARBALL_FILES="$TARBALL_FILES -C .. docs/INSTALLATION.md"
fi

tar -czf "${DIST_DIR}/${TARBALL_NAME}" $TARBALL_FILES

if [ ! -f "${DIST_DIR}/${TARBALL_NAME}" ]; then
    log_error "Tarball creation failed"
    exit 1
fi

log_info "Tarball created: $(du -h "${DIST_DIR}/${TARBALL_NAME}" | cut -f1)"

# Generate SHA256 checksum
log_info "Generating SHA256 checksum"
(cd "$DIST_DIR" && sha256sum "$TARBALL_NAME" > "${TARBALL_NAME}.sha256")

checksum=$(cat "${DIST_DIR}/${TARBALL_NAME}.sha256" | cut -d' ' -f1)
log_info "Checksum: $checksum"

# Summary
log_info "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
log_info "Packaging complete!"
log_info "  Version:  ${VERSION}"
log_info "  Platform: ${OS}/${ARCH}"
log_info "  Binary:   ${BUILD_DIR}/${BINARY_NAME}"
log_info "  Tarball:  ${DIST_DIR}/${TARBALL_NAME}"
log_info "  Checksum: ${DIST_DIR}/${TARBALL_NAME}.sha256"
log_info "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"

# Output JSON manifest for automation
cat > "${DIST_DIR}/package_manifest.json" <<EOF
{
  "arch": "${ARCH}",
  "artifacts": [
    {
      "checksum_sha256": "${checksum}",
      "path": "${DIST_DIR}/${TARBALL_NAME}",
      "size_bytes": $(stat -c%s "${DIST_DIR}/${TARBALL_NAME}"),
      "type": "tarball"
    },
    {
      "path": "${DIST_DIR}/${TARBALL_NAME}.sha256",
      "type": "checksum"
    }
  ],
  "binary": "${BUILD_DIR}/${BINARY_NAME}",
  "build_time_utc": "$(date -u +%Y-%m-%dT%H:%M:%SZ)",
  "os": "${OS}",
  "version": "${VERSION}"
}
EOF

log_info "Package manifest: ${DIST_DIR}/package_manifest.json"
