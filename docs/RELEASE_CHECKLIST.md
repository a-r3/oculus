# Oculus Release Checklist

**Version**: 0.1  
**Purpose**: Final verification checklist before releasing Oculus MVP

---

## Phase 6 Exit Criteria

### All Gates MUST PASS

- [ ] **G-SSOT-CONFLICT**: No SoT contradictions detected
- [ ] **G-TRACEABILITY**: ≥95% PR-to-SSOT linkage coverage
- [ ] **G-SEC-NO-EGRESS**: Default no-egress verified (no network calls without explicit enable)
- [ ] **G-SECRETS**: No secret patterns detected in codebase
- [ ] **G-SCHEMA**: All schemas versioned and registered in SCHEMA_REGISTRY.md
- [ ] **G-DETERMINISM**: Deterministic outputs verified (FS checks, PBT reproducibility)
- [ ] **G-EVIDENCE**: Evidence bundles complete with MANIFEST.json + CHECKSUMS
- [ ] **G-CHANGE-CONTROL**: All changes linked to CR/ADR where required
- [ ] **G-CI-READY**: CI integration functional with gate checks

---

## Core Functionality Verification

### Phase 1: KG + Core CLI

- [ ] `oculus init` creates workspace and config
- [ ] `oculus index` builds KG deterministically from fixture repo
- [ ] `oculus query deps` works correctly
- [ ] `oculus query rdeps` works correctly
- [ ] KG schema documented and versioned

### Phase 2: Blast Radius + TUI

- [ ] `oculus blast-radius` generates deterministic JSON output
- [ ] Blast radius report schema registered
- [ ] `oculus view` TUI launches and is navigable
- [ ] Snapshot tests pass (blast radius reproducibility)

### Phase 3: Verification (PBT) + Evidence

- [ ] Invariant registry exists with INV-###files
- [ ] `oculus pbt scaffold` generates PBT templates
- [ ] `oculus pbt run` executes with seed control
- [ ] Evidence bundles generated with MANIFEST.json + CHECKSUMS
- [ ] PBT failure replay works (reproducible with same seed)

### Phase 4: Gatekeeper + CI

- [ ] `oculus gate` evaluates policy profiles
- [ ] Gate reports generated (JSON + Markdown)
- [ ] CI integration script functional (GitHub Actions or GitLab CI)
- [ ] No-egress test passes in CI
- [ ] Policy profiles system working

### Phase 5: Archaeology

- [ ] `oculus archaeology` generates deterministic reports
- [ ] `oculus archaeology --export-ctx` creates CTX-### files in ssot/context/
- [ ] "Do Not Guess" compliance verified (no invented rationale)
- [ ] Archaeology report schema registered

---

## Phase 6 Deliverables

### Packaging Pipeline (TASK-060)

- [ ] `scripts/package.sh` functional
- [ ] Binary builds for Linux amd64
- [ ] Tarball created with binary + docs
- [ ] SHA256 checksums generated
- [ ] `dist/package_manifest.json` created
- [ ] Installation instructions documented in `docs/INSTALLATION.md`

### SBOM Generation (TASK-061)

- [ ] `scripts/generate_sbom.sh` functional
- [ ] SBOM generated in SPDX or CycloneDX format
- [ ] All Go dependencies included
- [ ] SBOM attached to release artifacts
- [ ] Tool version pinned (syft v1.0.1 or compatible)

### Vulnerability Scanning (TASK-062)

- [ ] `scripts/vuln_scan.sh` functional
- [ ] Vulnerability scanner tool chosen (govulncheck recommended)
- [ ] Blocking threshold defined (e.g., HIGH or CRITICAL CVEs)
- [ ] Scan results stored in `artifacts/security/`
- [ ] Tool version pinned

### Migration Documentation (TASK-063)

- [ ] `ssot/ops/MIGRATION_GUIDE.md` created
- [ ] KG schema migration procedures documented
- [ ] Config schema migration procedures documented
- [ ] Rollback procedures documented
- [ ] Backward compatibility guidelines defined

### Release Runbooks (TASK-064)

- [ ] `ssot/runbooks/RB-001-release-process.md` created
- [ ] Release process documented (pre-release, release, post-release)
- [ ] Incident response runbook created (optional for MVP)
- [ ] Backup/restore procedures documented (optional for MVP)
- [ ] Rollback procedure documented

---

## Documentation Quality

- [ ] README.md exists and describes project
- [ ] CHANGELOG.md exists with release notes
- [ ] All docs reference correct version numbers
- [ ] No broken internal links in documentation
- [ ] Code examples in docs are tested and working
- [ ] Installation guide tested on clean system

---

## Testing \u0026 Quality

### Unit Tests

- [ ] All unit tests pass: `go test -v ./...`
- [ ] Test coverage reasonable (no strict % requirement for MVP)
- [ ] No flaky tests

### Integration Tests

- [ ] Fixture repo indexing works end-to-end
- [ ] All CLI commands tested manually
- [ ] TUI tested in terminal environment

### Security

- [ ] Secrets scan clean: `./scripts/check_no_secrets.sh`
- [ ] Vulnerability scan passed or exceptions documented: `. /scripts/vuln_scan.sh`
- [ ] No hardcoded credentials or API keys
- [ ] SECURITY_POLICY.md describes no-silent-egress guarantee

### Performance

- [ ] Indexing completes in reasonable time (<1 min for fixture repo)
- [ ] TUI responsive (<200ms updates)
- [ ] Memory usage reasonable (no obvious leaks)

---

## Governance \u0026 Compliance

- [ ] All SSOT artifacts up-to-date (SSOT_INDEX.md, ADR_INDEX.md, CR_INDEX.md, SCHEMA_REGISTRY.md)
- [ ] All Phase 6 tasks marked complete in TASKS.md
- [ ] Phase 6 marked complete in PHASES.md
- [ ] Evidence bundles archived for Phase 6
- [ ] Release tag follows SemVer (e.g., v0.1.0)

---

## Pre-Release Final Steps

- [ ] Code freeze on release branch
- [ ] All CI checks passing on release branch
- [ ] Release notes drafted in CHANGELOG.md
- [ ] Binary signed (if applicable)
- [ ] GitHub release drafted with all artifacts attached

---

## Post-Release Verification

- [ ] Release artifacts downloadable from GitHub
- [ ] Checksum verification works
- [ ] Installation instructions tested on clean system
- [ ] Smoke test passed (init, index, query, view)
- [ ] Release announcement posted

---

## Signoff

**Release Manager**: ______________________ Date: __________

**Tech Lead**: ______________________ Date: __________

**Security Lead** (if applicable): ______________________ Date: __________

---

## References

- [PHASES.md](file:///home/oem/Documents/Projects/Docs/Oculus/docs/PHASES.md) — Phase 6 exit criteria
- [TASKS.md](file:///home/oem/Documents/Projects/Docs/Oculus/docs/TASKS.md) — Phase 6 tasks
- [RB-001 — Release Process](file:///home/oem/Documents/Projects/Docs/Oculus/ssot/runbooks/RB-001-release-process.md)
- [MIGRATION_GUIDE.md](file:///home/oem/Documents/Projects/Docs/Oculus/ssot/ops/MIGRATION_GUIDE.md)
