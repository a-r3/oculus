# INV-001 — No Silent Egress

**Status:** Approved  
**Date (UTC):** 2025-12-19T04:24:00Z

## Statement

Oculus SHALL make zero outbound network requests in default configuration.

## Rationale

Prevents unintended data exfiltration, maintains local-first operation, and ensures predictable behavior. Silent egress violates user privacy expectations and introduces non-determinism. The "no silent egress" invariant protects against accidental exposure of proprietary code, credentials, or business logic to external services.

## Scope

- **Runtime**: All CLI commands in default profile
- **Build**: No network access during build/test
- **CI**: Network isolation enforced in test harnesses
- **Artifacts**: No embedded URLs or auto-update mechanisms

## Enforcement

- **Gate**: G-SEC-NO-EGRESS (BLOCK verdict on failure)
- **Profile**: `base.yaml` sets `network.enabled: false`
- **Tests**: Automated network capture verification
- **CI**: Required gate check before merge

## Evidence

Compliance proven by:
- Network capture logs showing zero outbound packets
- Test execution with network disabled
- Profile configuration snapshots
- Gate run reports (stored in `/ssot/evidence/`)

## Failure Modes

**How it can be violated**:
- Direct HTTP/HTTPS calls without allowlist check
- DNS lookups for external services
- Package manager auto-updates
- Telemetry/analytics calls
- LLM API requests without explicit user enable

**Expected behavior when violated**:
- G-SEC-NO-EGRESS gate returns BLOCK verdict
- CI pipeline fails
- Cannot proceed to release
- Must file CR-### for any intentional egress

## Verification Commands

```bash
# Run no-egress check
./scripts/check_no_secrets.sh
# Expected output: "OK: No secret patterns detected."

# Verify base profile network config
grep -A2 "network:" .antigravity/profiles/base.yaml
# Expected output:
#   network:
#     enabled: false
#     allowlist: []

# Run oculus with network capture (requires tcpdump/tshark)
# (Example - actual command TBD based on test harness)
sudo tcpdump -i any -w /tmp/oculus_capture.pcap &
TCPDUMP_PID=$!
./bin/oculus index ./fixtures/example_repo
kill $TCPDUMP_PID
tcpdump -r /tmp/oculus_capture.pcap | wc -l
# Expected: 0 packets (or only loopback traffic)
```
