# Phase 2 Verification Commands

## Build Verification
```bash
go build -trimpath -o bin/oculus ./cmd/oculus
# Expected: Success (exit 0)
```

## Test Verification
```bash
go test ./pkg/blast/ -v
# Expected: ok github.com/oculus-project/oculus/pkg/blast (all PASS)
```

## Snapshot Determinism
```bash
go test ./pkg/blast/ -run TestBlastRadiusSnapshot -v
# Expected: 2/2 PASS, snapshots match
```

## Command Verification
```bash
# blast-radius command
./bin/oculus blast-radius --help
# Expected: Help text, exit 0

# view command
./bin/oculus view --help
# Expected: Help text, exit 0
```

## Schema Verification
```bash
grep "BLAST-SCHEMA-0.1" ssot/schemas/SCHEMA_REGISTRY.md
# Expected: Entry found
```

## Test Fixture
```bash
cat pkg/blast/testdata/fixtures/simple_chain.json | jq .
# Expected: Valid JSON with A→B→C chain
```
