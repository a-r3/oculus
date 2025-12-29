# Security Policy

**Derived from**: [DOC-12 — Security, Privacy & Compliance](../docs/oculus/DOC-12%20—%20Security,%20Privacy%20&%20Compliance%20(Local-First,%20No-Silent-Egress,%20Auditability).md)

---

## Secrets Handling & Redaction

### Secret Detection

- **Preflight scanning**: REQUIRED before any external transmission
- **Patterns**: API keys, tokens, passwords, private keys, certificates
- **Action on detection**: BLOCK transmission, log finding, require remediation

### Redaction Rules

1. **Never echo secrets**: Mask in logs, reports, error messages
2. **Redact in evidence**: Replace with `[REDACTED]` placeholder
3. **Environment variables**: Never log `*_SECRET`, `*_PASSWORD`, `*_TOKEN`, `*_KEY`
4. **File paths**: Redact user-specific paths in public artifacts

### Secret Storage

- **NEVER** commit secrets to version control
- **NEVER** persist secrets in evidence bundles
- **NEVER** include secrets in SSOT artifacts

---

## Sandbox Expectations

### Network Isolation

**Default**: NO network access

**Sandbox requirements**:
- Disable all outbound connections
- Block DNS resolution for external domains
- Permit only local loopback (127.0.0.1)
- Monitor and alert on egress attempts

### Filesystem Restrictions

**Read-only mode** (default for analysis):
- No file creation outside designated evidence paths
- No file modification
- No file deletion
- Designated writable paths: `/ssot/evidence/`, `/tmp/oculus-*`

**Write mode** (EXECUTE with HITL):
- Requires explicit approval per file operation
- Audit log entry for each write
- Rollback capability

### Execution Restrictions

- **No arbitrary code execution**: Only allowlisted tools
- **No shell injection**: Validate all inputs
- **No privilege escalation**: Run as unprivileged user
- **Resource limits**: CPU, memory, disk quotas enforced

---

## Allowlisting Model

### Tool Allowlists

See: [.antigravity/definitions/tool_allowlists.yaml](../.antigravity/definitions/tool_allowlists.yaml)

**Default**: DENY ALL

**Allowed categories**:
- `safe_readonly`: ls, cat, grep, find, head, tail
- `git_local`: git log, git show, git diff (no push/pull/fetch)

**Blocked categories**:
- `network`: curl, wget, nc, ssh, scp
- `destructive`: rm, mv, dd, shred
- `privilege_escalation`: sudo, su

### Domain Allowlists (when network enabled)

**Explicitly allowed only**:
- Package registries (opt-in): `pkg.go.dev`, `registry.npmjs.org`, `pypi.org`
- SCM hosts (opt-in): `github.com`, `gitlab.com`
- Issue trackers (opt-in): Project-specific domains

**Blocked**:
- Public LLM APIs (unless explicitly enabled + configured)
- Telemetry endpoints
- Analytics services
- Unknown/unapproved domains

### Path Allowlists (egress payload)

When external calls are permitted:

- **Allowlist paths**: Only specified file patterns may leave the repo
- **Deny patterns**: `*_test.go`, `vendor/`, `.env`, `secrets/`, `*.key`, `*.pem`
- **Symbol filtering**: Only exported symbols (configurable)

---

## Supply-Chain Expectations

### SBOM (Software Bill of Materials)

**Required for**: Release candidates and releases

**Contents**:
- All direct dependencies (name, version, license)
- All transitive dependencies
- Tool versions used in build
- Build environment snapshot

**Format**: SPDX or CycloneDX

**Storage**: Attached to release artifacts with checksums

### Dependency Scanning

**Frequency**: Every PR (automated), nightly (comprehensive)

**Checks**:
- Known vulnerabilities (CVE database)
- License incompatibilities
- Deprecated packages
- Unmaintained dependencies

**Thresholds**:
- **Critical CVE**: BLOCK merge/release
- **High CVE**: WARN + require remediation plan
- **Medium/Low**: Track + remediate per SLA

### Dependency Pinning

- **Lockfiles**: REQUIRED (go.mod+go.sum, package-lock.json, Pipfile.lock)
- **Version constraints**: Use exact versions for security-critical deps
- **Update policy**: Require CR for major bumps, security review for any crypto/auth library

---

## Incident Response

### Security Incident Types

| Type | Examples | Response SLA |
|------|----------|--------------|
| S0-Security | Secret leak, RCE vulnerability | Immediate |
| S1-Security | Privilege escalation, SSRF | 24 hours |
| S2-Security | DoS vulnerability, info disclosure | 1 week |
| S3-Security | Hardening opportunities | 1 month |

### Incident Workflow

1. **Detection**: Automated scan, manual report, external disclosure
2. **Triage**: Severity assessment, impact analysis
3. **Containment**: Block affected functionality if necessary
4. **Remediation**: Patch, test, verify
5. **Release**: Hotfix per CR process (expedited)
6. **Postmortem**: CTX-### note with lessons learned

### Disclosure Policy

- **Private repos**: Internal notification to stakeholders
- **Public repos/OSS**: Coordinated disclosure (90-day default)
- **Critical vulnerabilities**: Immediate notification to users

---

## Auditability Requirements

### Audit Log Contents

Every security-relevant event MUST log:
- **Event type**: egress, secret_scan, policy_override, auth_change
- **Timestamp (UTC)**: ISO-8601 format
- **User identity**: From environment/SCM
- **Action**: What was attempted
- **Policy rule**: Which rule permitted/blocked
- **Outcome**: Success/failure
- **Evidence ref**: Path to supporting evidence

### Log Integrity

- **Append-only**: No retroactive modification
- **Tamper-evident**: Checksums or cryptographic signatures per ADR
- **Retention**: ≥ 12 months (configurable to enterprise policy)

### Audit Trail for Changes

For every change to security posture:
- **CR required**: CR-### with security sign-off
- **Before/after snapshot**: Config comparison
- **Justification**: Threat model impact assessment
- **Approval**: Security Lead (A) per RACI
- **Evidence**: Test results proving no regression

---

## Privacy Baseline

### Local-First Principle

- **Default**: All data stays on local machine
- **No telemetry**: No usage tracking, no crash reports sent externally
- **No cloud dependency**: Fully functional offline

### Data Minimization

When external calls are enabled:
- **Payload minimization mode**: summary-only, AST-only, or snippet (configured)
- **PII stripping**: Remove names, emails, paths where possible
- **Anonymization**: Replace identifiers with placeholders

### Consent Model

- **Opt-in required**: Network features disabled by default
- **Explicit config**: User must actively enable connectors/LLM
- **Audit visibility**: User can review egress logs

---

## Compliance Considerations

### Regulatory Frameworks

Oculus is designed to support compliance with (per user needs):

- **SOC 2**: Audit trails, access controls, evidence retention
- **ISO 27001**: Security policy, risk management, incident response
- **GDPR**: Data minimization, privacy by default, user control

Implementation details and control mappings: See [DOC-12](../docs/oculus/DOC-12%20—%20Security,%20Privacy%20&%20Compliance%20(Local-First,%20No-Silent-Egress,%20Auditability).md)

### Evidence Retention

- **Production releases**: ≥ 12 months
- **Security incidents**: Per regulatory requirements (often 7 years)
- **Audit evidence**: Per compliance framework needs

---

## Secure Defaults

**No regression allowed**: The following MUST remain secure by default across all releases:

| Setting | Default | Change Requires |
|---------|---------|-----------------|
| Network egress | Disabled | CR + Security sign-off |
| File permissions | Restrictive (0600 for evidence) | CR |
| Secret scanning | Enabled | Cannot disable |
| Audit logging | Enabled for security events | Cannot disable |
| SBOM generation | Enabled for releases | Cannot disable |
