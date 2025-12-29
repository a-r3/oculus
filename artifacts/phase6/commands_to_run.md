# Phase 6 Commands to Run

## Baseline Verification (Already Executed)

```bash
# Secrets scan
./scripts/check_no_secrets.sh
# ✅ PASS: No secret patterns detected

# Determinism FS checks
./scripts/check_determinism_fs.sh
# ✅ PASS: determinism filesystem checks passed

# Packaging
./scripts/package.sh
# ✅ SUCCESS: Binary and tarball created with checksums
```

---

## SBOM Generation (Requires syft installation)

### Install syft

```bash
curl -sSfL https://raw.githubusercontent.com/anchore/syft/main/install.sh | sh -s -- -b /usr/local/bin
```

### Generate SBOM

```bash
./scripts/generate_sbom.sh
```

**Expected Output**:
- `dist/oculus_sbom.spdx_json.json` — SBOM in SPDX JSON format
- `dist/oculus_sbom.spdx_json.json.sha256` — Checksum
- `dist/sbom_manifest.json` — SBOM metadata

---

## Vulnerability Scanning (Requires govulncheck installation)

### Install govulncheck

```bash
go install golang.org/x/vuln/cmd/govulncheck@latest
```

### Run Vulnerability Scan

```bash
./scripts/vuln_scan.sh
```

**Expected Output** (if no vulnerabilities):
```
[INFO] ✅ No vulnerabilities found!
[INFO] Scan PASSED
```

**Outputs**:
- `artifacts/security/vuln_scan_report.json` — Full scan results
- `artifacts/security/vuln_scan_manifest.json` — Scan metadata

---

## Full Preflight Check

```bash
./scripts/preflight.sh "./docs/oculus/DOC-01 — SSOT Charter (Single Source of Truth Governance).md"
```

**Expected**: BOOTSTRAP_VERIFICATION: PASS

---

## Unit Tests (Full Suite)

```bash
go test -v ./...
```

**Expected**: All tests PASS

---

## Verify Artifacts

```bash
# List all Phase 6 deliverables
find artifacts/phase6 ssot/ops ssot/runbooks docs/INSTALLATION.md docs/RELEASE_CHECKLIST.md scripts/package.sh scripts/generate_sbom.sh scripts/vuln_scan.sh -type f | sort

# Check packaging outputs
ls -lh dist/ build/

# Verify checksums
cd dist && sha256sum -c oculus_*.tar.gz.sha256
```

---

## Phase 6 Closeout (When Ready)

```bash
# Run phase closeout script
./scripts/phase_closeout.sh "./docs/oculus/DOC-01 — SSOT Charter (Single Source of Truth Governance).md" PHASE6

# Expected: Verdict COMPLIANT, all deliverables met
```

---

## Release Procedure (When All Gates PASS)

See [`ssot/runbooks/RB-001-release-process.md`](file:///home/oem/Documents/Projects/Docs/Oculus/ssot/runbooks/RB-001-release-process.md) for complete release procedure.

**Quick steps**:

```bash
# Set version
VERSION="v0.1.0"

# Tag release
git tag -a $VERSION -m "Release $VERSION"
git push origin $VERSION

# Build release artifacts
export VERSION=$VERSION
./scripts/package.sh
./scripts/generate_sbom.sh  # If syft installed

# Create GitHub release and attach:
# - dist/oculus_${VERSION}_linux_amd64.tar.gz
# - dist/oculus_${VERSION}_linux_amd64.tar.gz.sha256
# - dist/oculus_sbom.spdx_json.json (if generated)
```
