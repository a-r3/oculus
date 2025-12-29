package report

import (
	"fmt"
	"os"
	"strings"

	"github.com/oculus-project/oculus/pkg/policy"
)

// ToMarkdown generates a human-readable markdown report
func (r *GateReport) ToMarkdown() string {
	var sb strings.Builder

	// Header
	sb.WriteString(fmt.Sprintf("# Oculus Gate Report: %s\n\n", r.Metadata.PhaseID))
	sb.WriteString(fmt.Sprintf("**Run ID:** %s  \n", r.Metadata.RunID))
	sb.WriteString(fmt.Sprintf("**Date:** %s  \n", r.Metadata.Timestamp.Format("2006-01-02 15:04:05 UTC")))
	sb.WriteString(fmt.Sprintf("**Mode:** %s  \n", r.Metadata.Mode))
	sb.WriteString(fmt.Sprintf("**Verdict:** %s\n\n", formatVerdict(r.Summary.Verdict)))

	// Summary
	sb.WriteString("## Summary\n\n")
	sb.WriteString("| Metric | Count |\n")
	sb.WriteString("|---|---|\n")
	sb.WriteString(fmt.Sprintf("| Total Checks | %d |\n", r.Summary.ChecksTotal))
	sb.WriteString(fmt.Sprintf("| Passed | %d |\n", r.Summary.ChecksPassed))
	sb.WriteString(fmt.Sprintf("| Failed | %d |\n", r.Summary.ChecksFailed))
	sb.WriteString("\n")

	// Findings (if any)
	if len(r.Findings) > 0 {
		sb.WriteString("## Findings\n\n")
		for _, f := range r.Findings {
			sb.WriteString(fmt.Sprintf("### [%s] %s\n\n", f.Severity, f.Title))
			sb.WriteString(fmt.Sprintf("**ID:** %s  \n", f.ID))
			sb.WriteString(fmt.Sprintf("**Impact:** %s  \n", f.Impact))
			sb.WriteString(fmt.Sprintf("**Evidence:** `%s`\n\n", f.Evidence))

			if len(f.RemediationSteps) > 0 {
				sb.WriteString("**Remediation:**\n")
				for _, step := range f.RemediationSteps {
					sb.WriteString(fmt.Sprintf("- %s\n", step))
				}
				sb.WriteString("\n")
			}

			if len(f.SsotLinks) > 0 {
				sb.WriteString("**SSOT Links:**\n")
				for _, link := range f.SsotLinks {
					sb.WriteString(fmt.Sprintf("- %s\n", link))
				}
				sb.WriteString("\n")
			}
		}
	} else {
		sb.WriteString("## Findings\n\n")
		sb.WriteString("No findings reported. ✅\n\n")
	}

	// Gate Details
	sb.WriteString("## Gate Details\n\n")
	sb.WriteString("| ID | Type | Severity | Result | Evidence |\n")
	sb.WriteString("|---|---|---|---|---|\n")

	for _, g := range r.Gates {
		status := "✅ PASS"
		if !g.Passed {
			status = "❌ FAIL"
		}
		// Escape pipes in evidence
		evidence := strings.ReplaceAll(g.Evidence, "|", "\\|")
		// Truncate long execution
		if len(evidence) > 100 {
			evidence = evidence[:97] + "..."
		}

		sb.WriteString(fmt.Sprintf("| %s | %s | %s | %s | %s |\n",
			g.CheckID, g.CheckType, g.Severity, status, evidence))
	}

	sb.WriteString("\n")

	return sb.String()
}

// WriteMarkdownFile writes the Markdown report to the specified path
func (r *GateReport) WriteMarkdownFile(path string) error {
	data := r.ToMarkdown()
	if err := os.WriteFile(path, []byte(data), 0644); err != nil {
		return fmt.Errorf("writing markdown report: %w", err)
	}
	return nil
}

func formatVerdict(v policy.Verdict) string {
	switch v {
	case policy.VerdictPass:
		return "✅ PASS"
	case policy.VerdictPassWithWarnings:
		return "⚠️ PASS WITH WARNINGS"
	case policy.VerdictBlocked:
		return "🚫 BLOCKED"
	case policy.VerdictCriticalViolations:
		return "🛑 CRITICAL VIOLATIONS"
	default:
		return string(v)
	}
}
