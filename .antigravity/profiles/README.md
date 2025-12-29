# Antigravity Profiles

## Overview

Profiles are configuration presets that customize Oculus behavior for different use cases while maintaining governance constraints.

## Profile System

### Base Profile Structure

Every profile MUST extend from `base.yaml` and can override:

- **Languages**: Supported language analyzers
- **Tooling**: Allowed commands and sandbox settings
- **CI Expectations**: Required gates and checks
- **Policy**: Risk thresholds and blocking rules
- **Features**: Enabled/disabled capabilities

### Profile Inheritance

```
base.yaml (minimal safe defaults)
  ├── dev.yaml (development workflow)
  ├── ci.yaml (continuous integration)
  └── audit.yaml (compliance/audit mode)
```

## Available Profiles

### 1. base.yaml

**Purpose**: Minimal safe defaults for bootstrapping

**Settings**:
- Languages: Unknown/empty allowed (no analyzers required)
- Network: Disabled
- Sandbox: Read-only file system
- Gates: SSOT conflict, secrets, no-egress
- Features: Core only (no connectors, no LLM)

### 2. dev.yaml (Future)

**Purpose**: Developer-friendly local workflow

**Extends**: base

**Additional**:
- Languages: Go, Python, JavaScript enabled
- Network: Allowlist for package registries
- Tools: Build/test commands allowed
- Gates: Warn-only mode for non-blocking issues

### 3. ci.yaml (Future)

**Purpose**: Continuous integration enforcement

**Extends**: base

**Additional**:
- All gates blocking
- Docker build allowed (sandboxed)
- Network: Restricted to artifact registries
- Evidence: Mandatory for all verification

### 4. audit.yaml (Future)

**Purpose**: Maximum governance for compliance audits

**Extends**: base

**Additional**:
- All actions logged
- Read-only mode (no code generation)
- Evidence bundle required for every operation
- HITL approval for all changes

## Creating Custom Profiles

### Template

```yaml
# myprofile.yaml
extends: base

name: "My Custom Profile"
description: "Describe the use case"

overrides:
  languages:
    - go
    - python
  
  network:
    enabled: false
    allowlist: []
  
  gates:
    G-SSOT-CONFLICT: BLOCK
    G-TRACEABILITY: WARN
    G-SEC-NO-EGRESS: BLOCK
  
  features:
    connectors: false
    llm: false
    pbt: true
  
  tools:
    additional_allowed:
      - go build
      - go test
```

### Validation

Profile MUST:
1. Extend from `base` or another valid profile
2. Not weaken security gates (cannot change BLOCK→WARN for security gates)
3. Include `name` and `description`
4. Pass schema validation

## Usage

```bash
# Use profile via CLI flag
oculus --profile=dev index

# Or via config file
# oculus.yml
profile: dev
```

## Profile Selection Priority

1. CLI flag `--profile=<name>`
2. Environment variable `OCULUS_PROFILE`
3. Config file `oculus.yml`
4. Default: `base`
