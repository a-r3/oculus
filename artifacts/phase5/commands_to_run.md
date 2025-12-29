# Phase 5 Commands To Run

## Baseline Verification

```bash
# Secret scan
./scripts/check_no_secrets.sh

# Determinism check
./scripts/check_determinism_fs.sh
```

## Build

```bash
# Build oculus binary
go build -o oculus ./cmd/oculus

# Verify archaeology command exists
./oculus archaeology --help
```

## Functional Testing

```bash
# Test archaeology on a repository file
./oculus archaeology --entity pkg/kg/storage.go --output json > test_archaeology.json

# Verify JSON structure
cat test_archaeology.json | jq -r '.entity_name'
# Expected: "storage.go"

cat test_archaeology.json | jq -r '.total_commits'
# Expected: Number > 0

# Test CTX export
./oculus archaeology --entity pkg/kg/storage.go --export-ctx --ctx-id 001

# Verify CTX file created
ls -l ssot/context/CTX-001-*.md
```

## Determinism Test

```bash
# Run archaeology twice with same input
./oculus archaeology --entity pkg/kg/storage.go --output-path test1.json
./oculus archaeology --entity pkg/kg/storage.go --output-path test2.json

# Compare SHA256 (should be identical)
sha256sum test1.json test2.json
```

## Schema Validation

```bash
# Verify schema registered
grep ARCHAEOLOGY ssot/schemas/SCHEMA_REGISTRY.md

# Check schema file exists
test -f ssot/schemas/ARCHAEOLOGY-REPORT-SCHEMA-0.1.md && echo "Schema file exists"
```

## Unit Tests (if implemented)

```bash
# Run archaeology package tests
go test -v ./pkg/archaeology/...

# Run CLI tests
go test -v ./pkg/cli/...
```

## Phase 5 Gate Checks

```bash
# G-DETERMINISM: Verify stable output
./scripts/check_determinism_fs.sh

# G-EVIDENCE: Verify CTX notes created
ls ssot/context/CTX-*.md

# G-SCHEMA: Verify schema registered
grep "ARCHAEOLOGY-REPORT-SCHEMA" ssot/schemas/SCHEMA_REGISTRY.md

# G-SECRETS: No secrets leaked
./scripts/check_no_secrets.sh
```

## Expected Results

- ✅ All baseline checks pass
- ✅ `oculus archaeology` command works
- ✅ JSON reports generated
- ✅ CTX notes exported to `ssot/context/`
- ✅ Determinism verified (identical SHA256)
- ✅ Schema registered in SCHEMA_REGISTRY.md
