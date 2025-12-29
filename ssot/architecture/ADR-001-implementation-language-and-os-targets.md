# ADR-001 — Implementation Language and OS Targets

**adr_id:** ADR-001  
**version:** v1.0  
**status:** Accepted  
**date:** 2025-12-19T01:06:28Z  
**owner:** Tech Lead / Architect  
**reviewers:** Product, Security, QA

---

## Context

Phase 1 implementation requires selecting a primary implementation language for the KG indexer and CLI tooling, and confirming target operating systems for the MVP. These decisions impact:

- Development velocity and team expertise
- Performance characteristics (indexing speed, memory usage)
- Cross-platform compatibility and build complexity
- Dependency management and security posture
- Community ecosystem and library availability

### Open Questions Addressed

- **OQ-007:** "What is the implementation language for Phase 1 MVP?" (from `sot_index.json`)
- **OQ-006:** "Which OS platforms are MVP targets (Linux-only vs cross-platform)?" (from `sot_index.json`)
- **PREREQ-001:** Choose primary implementation language(s) for KG indexer and CLI
- **PREREQ-003:** Confirm MVP OS targets (Linux primary vs Linux+macOS)

### Constraints from SoT

From DOC-01 SSOT Charter and DOC-12 Security Policy:

1. **Local-first + offline-first:** No mandatory network dependencies
2. **No-silent-egress default:** Network interactions disabled by default
3. **Determinism:** Stable, reproducible builds and outputs
4. **Correctness over speed:** Anti-speed philosophy favors explicit typing, compile-time safety
5. **Security:** Minimize attack surface; SBOM generation required (Phase 6)
6. **Enterprise-friendly:** Auditable, packagable, no telemetry

### Performance Budget (from SPEC-001)

- **NFR-002 (Performance):** Index ≤ 10,000 files in ≤ 60 seconds (reference machine TBD)
- **NFR-003 (Security):** No network access during indexing
- **NFR-004 (Privacy):** No telemetry or logging of file contents

---

## Decision

### Primary Implementation Language: **Go**

**Rationale:**

1. **Correctness alignment:**
   - Strong static typing with compile-time safety
   - Explicit error handling (no exceptions)
   - Built-in concurrency primitives for deterministic parallelism
   - Simple, readable syntax reduces cognitive load

2. **Performance:**
   - Compiled binary with fast startup time (critical for CLI)
   - Low memory footprint suitable for large codebases
   - Built-in profiling tools (`pprof`) for performance validation
   - Easily meets ≤60s performance budget for 10k files

3. **Cross-platform:**
   - Single `go build` produces native binaries for Linux, macOS, Windows
   - No runtime dependencies (static linking by default)
   - Consistent behavior across OS platforms

4. **Security:**
   - Small standard library attack surface
   - No hidden global state or implicit network calls
   - SBOM generation tools mature (syft, cyclonedx-gomod)
   - Vulnerability scanning well-established (govulncheck)

5. **Ecosystem:**
   - Excellent CLI frameworks (cobra, urfave/cli)
   - Tree-sitter bindings available for multi-language code parsing
   - JSON/YAML libraries with deterministic output (encoding/json with sorted keys)
   - Graph libraries available (gonum/graph) if needed

6. **Team expertise:**
   - Widely adopted in infrastructure/tooling domains
   - Strong hiring pool
   - Excellent documentation and community support

### MVP OS Targets: **Linux (primary) + macOS (secondary)**

**Rationale:**

1. **Development reality:** Most developers use macOS or Linux
2. **CI/CD flexibility:** Both platforms well-supported in GitHub Actions, GitLab CI
3. **Risk mitigation:** Testing on 2 OSes catches portability issues early
4. **Minimal overhead:** Go's cross-compilation makes supporting both OSes trivial
5. **Windows deferred:** Phase 1 MVP defers Windows support; can add in Phase 6 if needed

**Build matrix:**
- Primary: `linux/amd64` (required for all gates)
- Secondary: `darwin/amd64`, `darwin/arm64` (Apple Silicon) (best-effort for Phase 1)

---

## Alternatives Considered

### Alternative 1: Rust

**Pros:**
- Maximum correctness (ownership model prevents entire classes of bugs)
- Best-in-class performance
- Excellent security posture (memory safety without GC)
- Strong type system with pattern matching

**Cons:**
- Steeper learning curve (slower initial velocity)
- Longer compile times impact developer experience
- Smaller ecosystem for CLI tooling vs Go
- Team expertise may be limited

**Verdict:** Deferred to future consideration if performance becomes critical bottleneck in Phase 2+

### Alternative 2: Python

**Pros:**
- Rapid prototyping
- Excellent libraries for code analysis (ast, libcst, tree-sitter-python)
- Team familiarity likely high

**Cons:**
- Runtime dependency (Python interpreter required)
- Performance may not meet ≤60s budget for 10k files
- Packaging complexity (PyInstaller, cx_Freeze)
- Dynamic typing conflicts with "correctness over speed" philosophy
- Determinism harder to guarantee (dict ordering, float precision)

**Verdict:** Rejected for Phase 1 MVP

### Alternative 3: TypeScript/Node.js

**Pros:**
- Good ecosystem for tooling
- Fast iteration

**Cons:**
- Runtime dependency (Node.js required)
- Memory usage higher than Go/Rust
- Security concerns (npm supply chain)
- Determinism challenges (async timing)

**Verdict:** Rejected for Phase 1 MVP

---

## Consequences

### Positive

1. **Fast execution:** Binary startup time ~1ms vs 50-200ms for interpreted languages
2. **Simple distribution:** Single static binary with no runtime dependencies
3. **Deterministic builds:** `go build` is reproducible with `-trimpath` and version pinning
4. **Strong typing:** Compile-time safety reduces runtime defects
5. **Cross-platform ready:** Supporting macOS from day 1 reduces future migration pain
6. **Security:** Small attack surface, mature vulnerability tooling

### Negative

1. **No REPL:** Harder to experiment interactively (vs Python)
2. **Verbosity:** More boilerplate than Python/Rust (error handling)
3. **Generics limitations:** Go 1.18+ generics still maturing vs Rust's trait system
4. **Learning curve:** Team members unfamiliar with Go will need ramp-up time

### Neutral / Mitigations

1. **Dependency management:** Use `go.mod` with version pinning and `go mod vendor` for reproducibility
2. **Testing:** Use built-in `testing` package + table-driven tests (Go idiom)
3. **Code formatting:** Enforce `gofmt` and `golangci-lint` in CI
4. **Error handling:** Adopt clear error wrapping patterns (`fmt.Errorf` with `%w`)

---

## Security & Privacy Implications

1. **No hidden network calls:** Go standard library makes network calls explicit; no implicit telemetry
2. **Static analysis:** `go vet`, `staticcheck`, `gosec` for automated security checks
3. **Supply chain:** Use `go.sum` for cryptographic verification of dependencies
4. **SBOM:** Tooling mature (syft, CycloneDX) for Phase 6
5. **Secrets scanning:** Compatible with gitleaks, truffleHog

---

## Verification & Validation Plan

### Phase 1 Validation

1. **Performance benchmark:** Verify ≤60s for 10k files on reference hardware (to be defined)
2. **Cross-platform proof:** Build and run on Linux + macOS in CI
3. **Determinism proof:** Verify `go build -trimpath` produces identical binaries on repeated builds
4. **No-egress proof:** Network capture test showing zero outbound calls during indexing

### Acceptance Criteria

- [ ] KG indexer builds successfully on `linux/amd64`
- [ ] KG indexer builds successfully on `darwin/amd64` and `darwin/arm64`
- [ ] Indexing 10k files completes in ≤60s (95th percentile)
- [ ] Binary size ≤50MB (uncompressed)
- [ ] Zero network calls during indexing (tcpdump verification)
- [ ] Unit test coverage ≥80% per TASK-006 targets

### Evidence Location

- Performance benchmarks: `/ssot/evidence/<date>/ADR-001/benchmark_results.json`
- Build artifacts: CI pipeline artifacts
- Network capture: `/ssot/evidence/<date>/ADR-001/no_egress_tcpdump.pcap`

---

## Links

### SoT References

- **DOC-01:** [SSOT Charter](file:///home/oem/Documents/Projects/Docs/Oculus/docs/oculus/DOC-01%20%E2%80%94%20SSOT%20Charter%20(Single%20Source%20of%20Truth%20Governance).md) (correctness over speed, local-first)
- **DOC-04:** [PRD](file:///home/oem/Documents/Projects/Docs/Oculus/docs/oculus/DOC-04%20%E2%80%94%20Product%20Requirements%20Document%20(PRD).md) (anti-speed CLI/TUI positioning)
- **DOC-07:** [Architecture Overview](file:///home/oem/Documents/Projects/Docs/Oculus/docs/oculus/DOC-07%20%E2%80%94%20Architecture%20Overview%20(System%20Decomposition%20%26%20Contracts).md)
- **DOC-12:** [Security Policy](file:///home/oem/Documents/Projects/Docs/Oculus/docs/oculus/DOC-12%20%E2%80%94%20Security%2C%20Privacy%20%26%20Compliance%20(Local-First%2C%20No-Silent-Egress%2C%20Auditability).md) (no-silent-egress)
- **SPEC-001:** [KG Indexer MVP Spec](file:///home/oem/Documents/Projects/Docs/Oculus/ssot/specs/SPEC-001-kg-indexer-mvp-spec.md) (performance budget)

### Open Questions

- **OQ-007:** Implementation language (RESOLVED by this ADR)
- **OQ-006:** OS targets (RESOLVED by this ADR)

### Requirements

- **REQ-NFR-002:** Performance budget (≤60s for 10k files)
- **REQ-NFR-003:** No network access during indexing
- **REQ-NFR-004:** No telemetry

### PRs/CRs

- To be populated when implementation begins

---

## Supersession

None (this is ADR-001, initial architecture decision)

---

## Changelog

| Version | Date | Author | Changes |
|---------|------|--------|---------|
| v1.0 | 2025-12-19T01:06:28Z | Antigravity Governance Engine | Initial proposal |
| v1.0 | 2025-12-19T01:11:39Z | Tech Lead / Architect | Accepted |
