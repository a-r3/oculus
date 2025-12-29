# RB-001: Oculus Release Process

**Runbook ID**: RB-001  
**Title**: Oculus Release Process  
**Owner**: Release Manager  
**Last Updated**: 2025-12-29  
**Status**: Draft

---

## Purpose

This runbook defines the end-to-end release process for Oculus, from pre-release preparations to post-release verification.

---

## Prerequisites

- [ ] All Phase 6 exit criteria met (see [PHASES.md](file:///home/oem/Documents/Projects/Docs/Oculus/docs/PHASES.md#L245-258))
- [ ] All gates PASS (G-SSOT-CONFLICT, G-TRACEABILITY, G-SEC-NO-EGRESS, G-SECRETS, G-SCHEMA, G-DETERMINISM, G-EVIDENCE, G-CHANGE-CONTROL, G-CI-READY)
- [ ] Release checklist completed (see [RELEASE_CHECKLIST.md](file:///home/oem/Documents/Projects/Docs/Oculus/docs/RELEASE_CHECKLIST.md))
- [ ] Security audit passed
- [ ] MVP functionality verified end-to-end

---

## Pre-Release Phase

### 1. Version Selection

**Action**: Determine release version following SemVer.

```bash
# Example: v0.1.0 for first MVP release
VERSION="v0.1.0"
```

**Verification**: Version aligns with CHANGELOG.md and release scope.

---

### 2. Final Code Freeze

**Action**: Create release branch and freeze code.

```bash
git checkout -b release/$VERSION
git push origin release/$VERSION
```

**Verification**: No new commits to release branch except critical fixes.

---

### 3. Run Full Verification Suite

**Action**: Execute all verification scripts.

```bash
# Preflight checks
./scripts/preflight.sh "./docs/oculus/DOC-01 — SSOT Charter (Single Source of Truth Governance).md"

# Determinism checks  
./scripts/check_determinism_fs.sh

# Secrets scan
./scripts/check_no_secrets.sh

# Vulnerability scan
./scripts/vuln_scan.sh || echo "Review vulnerabilities"

# Unit tests
go test -v ./...

# Integration tests (if applicable)
# ./scripts/integration_tests.sh
```

**Verification**: All checks PASS, or documented exceptions approved.

---

### 4. Build Release Artifacts

**Action**: Build binary, generate SBOM, create tarball.

```bash
# Set version
export VERSION=$VERSION

# Build package
./scripts/package.sh

# Generate SBOM (requires syft)
./scripts/generate_sbom.sh || echo "Install syft first"

# Artifacts created in ./dist/
ls -lh dist/
```

**Verification**:
- [ ] Binary exists: `build/oculus_${VERSION}_linux_amd64`
- [ ] Tarball exists: `dist/oculus_${VERSION}_linux_amd64.tar.gz`
- [ ] Checksum exists: `dist/oculus_${VERSION}_linux_amd64.tar.gz.sha256`
- [ ] SBOM exists (if generated): `dist/oculus_sbom.spdx_json.json`
- [ ] Package manifest exists: `dist/package_manifest.json`

---

### 5. Tag Release

**Action**: Create annotated git tag.

```bash
git tag -a $VERSION -m "Release $VERSION"
git push origin $VERSION
```

**Verification**: Tag visible in `git tag -l`.

---

## Release Phase

### 6. Create GitHub Release

**Action**: Create GitHub release with artifacts.

**Manual Steps**:
1. Go to https://github.com/$ORG/oculus/releases
2. Click "Draft a new release"
3. Select tag: `$VERSION`
4. Release title: "Oculus $VERSION"
5. Release notes: Copy from CHANGELOG.md
6. Upload artifacts:
   - `oculus_${VERSION}_linux_amd64.tar.gz`
   - `oculus_${VERSION}_linux_amd64.tar.gz.sha256`
   - `oculus_sbom.spdx_json.json` (if available)
7. Mark as "pre-release" if not production-ready
8. Click "Publish release"

**Verification**: Release visible on releases page with all artifacts attached.

---

### 7. Update Documentation

**Action**: Update docs to reference new version.

**Files to update**:
- [ ] `README.md` — Update version badge and example commands
- [ ] `docs/INSTALLATION.md` — Update download links and version references
- [ ] `CHANGELOG.md` — Mark release date for version

```bash
# Example sed commands (adjust as needed)
sed -i "s/v[0-9]\+\.[0-9]\+\.[0-9]\+/$VERSION/g" docs/INSTALLATION.md
git commit -am "docs: update for $VERSION release"
git push origin main
```

**Verification**: Documentation reflects new version.

---

## Post-Release Phase

###8. Verify Release Artifacts

**Action**: Download and verify release artifacts.

```bash
# Download
wget https://github.com/$ORG/oculus/releases/download/$VERSION/oculus_${VERSION}_linux_amd64.tar.gz
wget https://github.com/$ORG/oculus/releases/download/$VERSION/oculus_${VERSION}_linux_amd64.tar.gz.sha256

# Verify checksum
sha256sum -c oculus_${VERSION}_linux_amd64.tar.gz.sha256

# Extract and test
tar -xzf oculus_${VERSION}_linux_amd64.tar.gz
./oculus_${VERSION}_linux_amd64 --version
```

**Expected**: Checksum OK, binary runs and shows correct version.

---

### 9. Smoke Test

**Action**: Run basic smoke tests on released binary.

```bash
# Initialize
./oculus_${VERSION}_linux_amd64 init

# Index a test repo
cd /path/to/test/repo
/path/to/oculus_${VERSION}_linux_amd64 index

# Query
/path/to/oculus_${VERSION}_linux_amd64 query deps <symbol>
```

**Verification**: All commands execute successfully.

---

### 10. Announce Release

**Action**: Announce release on communication channels.

**Channels** (adjust to project):
- GitHub Discussions
- Project mailing list
- Internal Slack/Teams
- Twitter/social media (if applicable)

**Template**:
```
🎉 Oculus $VERSION released!

What's new:
- [Feature 1]
- [Feature 2]
- [Bug fix 1]

Download: https://github.com/$ORG/oculus/releases/tag/$VERSION
Changelog: https://github.com/$ORG/oculus/blob/main/CHANGELOG.md
```

---

### 11. Archive Evidence

**Action**: Archive release evidence bundle.

```bash
# Create evidence bundle
mkdir -p artifacts/releases/$VERSION
cp -r dist/* artifacts/releases/$VERSION/
cp -r artifacts/phase6/ artifacts/releases/$VERSION/phase6_evidence/

# Generate manifest
cat > artifacts/releases/$VERSION/MANIFEST.json <<EOF
{
  "artifacts": $(ls -1 artifacts/releases/$VERSION/*.tar.gz artifacts/releases/$VERSION/*.json 2>/dev/null | jq -R . | jq -s .),
  "release_date_utc": "$(date -u +%Y-%m-%dT%H:%M:%SZ)",
  "version": "$VERSION"
}
EOF
```

**Verification**: Evidence bundle complete and versioned.

---

## Rollback Procedure

If critical issues discovered post-release:

1. **Unpublish release** (if within 24h and no significant downloads):
   - Mark as "pre-release" or delete GitHub release
   - Remove tags: `git tag -d $VERSION && git push origin :refs/tags/$VERSION`

2. **Issue hotfix release**:
   - Create hotfix branch: `git checkout -b hotfix/$VERSION-patch`
   - Apply fixes
   - Follow release process for patch version (e.g., v0.1.1)

3. **Communicate issue**:
   - Post GitHub issue documenting problem
   - Notify users via announcement channels
   - Update CHANGELOG.md with known issues

---

## Metrics \u0026 Success Criteria

- [ ] Release artifacts downloadable and verified
- [ ] No critical bugs reported within 48h
- [ ] Documentation accurate and up-to-date
- [ ] Evidence bundle archived

---

## References

- [RELEASE_CHECKLIST.md](file:///home/oem/Documents/Projects/Docs/Oculus/docs/RELEASE_CHECKLIST.md)
- [PHASES.md](file:///home/oem/Documents/Projects/Docs/Oculus/docs/PHASES.md)
- [MIGRATION_GUIDE.md](file:///home/oem/Documents/Projects/Docs/Oculus/ssot/ops/MIGRATION_GUIDE.md)
- [RB-004 — Rollback Procedure](file:///home/oem/Documents/Projects/Docs/Oculus/ssot/runbooks/RB-004-rollback.md)
