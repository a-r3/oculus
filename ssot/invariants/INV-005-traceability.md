# INV-005 — Traceability

**Status:** Approved  
**Date (UTC):** 2025-12-19T04:24:00Z

## Statement

≥95% of non-TRIVIAL changes SHALL link bidirectionally to SSOT artifacts (REQ/ADR/CR).

## Rationale

Traceability prevents "vibe coding" drift by ensuring every change has documented intent, architectural justification, and approval. Without traceability, the reason for changes is lost, making maintenance impossible and introducing hidden assumptions. Bidirectional links enable impact analysis and archaeology.

## Scope

- **Forward links**: PRs/commits → REQ-F/REQ-NFR/ADR/CR references
- **Backward links**: SSOT artifacts → implementing PRs
- **Evidence**: Traceability matrix validation reports
- **Exceptions**: TRIVIAL changes (typos, formatting, comments-only) ≤ 5% per release

## Enforcement

- **Gate**: G-TRACEABILITY (BLOCK verdict on failure)
- **Coverage target**: ≥95% of non-TRIVIAL PRs linked
- **CI**: PR checklist enforces SSOT linkage requirement
- **Audit**: Traceability matrix generated per release

## Evidence

Compliance proven by:
- Traceability matrix CSV (PR ID | SSOT Artifact ID | Evidence Path | Status)
- Coverage percentage calculation
- List of PRs without SSOT links (must be labeled TRIVIAL)
- SSOT artifact metadata showing implementing PRs

## Failure Modes

**How it can be violated**:
- PR merged without REQ/ADR/CR reference
- SSOT artifact created without PR link
- TRIVIAL label misuse (substantive change labeled TRIVIAL)
- Coverage falls below 95%
- Circular references (PR references itself)

**Expected behavior when violated**:
- G-TRACEABILITY gate returns BLOCK verdict
- PR checklist blocks merge
- Release process halts until traceability restored
- Manual review required for exceptions

## Verification Commands

```bash
# Check SSOT artifact linkage in recent commits (example)
# (Actual command depends on git hooks / PR template enforcement)
git log --oneline -10 | grep -E "REQ-|ADR-|CR-" | wc -l
# Expected: Most commits reference SSOT artifacts

# Verify ADRs link to implementing PRs
for adr in ssot/architecture/ADR-*.md; do
  grep -q "PR" "$adr" || echo "NO PR LINK: $adr"
done
# Expected: All ADRs reference implementing PRs (or marked as proposed)

# Check traceability coverage (if matrix exists)
if [ -f artifacts/audit/traceability_matrix.csv ]; then
  total=$(tail -n +2 artifacts/audit/traceability_matrix.csv | wc -l)
  linked=$(tail -n +2 artifacts/audit/traceability_matrix.csv | grep -c "LINKED")
  coverage=$(awk "BEGIN {printf \"%.1f\", ($linked/$total)*100}")
  echo "Traceability coverage: $coverage% ($linked/$total)"
  # Expected: >= 95.0%
fi

# Verify TRIVIAL changes are actually trivial
git log --all --grep="TRIVIAL" --oneline | head -5
# Expected: Manual review confirms changes are formatting/typos only
```
