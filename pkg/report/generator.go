package report

import (
	"fmt"
	"time"

	"github.com/oculus-project/oculus/pkg/policy"
)

// GenerateReport creates a structured GateReport from an evaluation result
func GenerateReport(result *policy.EvaluationResult) (*GateReport, error) {
	if result == nil {
		return nil, fmt.Errorf("evaluation result is nil")
	}

	// Generate a run ID if one isn't available from context (placeholder logic)
	// In a real CLI run, this would likely come from the CLI context
	runID := fmt.Sprintf("gate-%s-%s-%d", result.PhaseID, result.Mode, time.Now().Unix())

	report := &GateReport{
		Metadata: ReportMetadata{
			RunID:       runID,
			Timestamp:   time.Now().UTC(),
			PhaseID:     result.PhaseID,
			Mode:        result.Mode,
			ProfilePath: result.ProfilePath,
		},
		Summary: GateSummary{
			Verdict:      result.Verdict,
			ChecksTotal:  result.ChecksTotal,
			ChecksPassed: result.ChecksPassed,
			ChecksFailed: result.ChecksFailed,
		},
		// We copy the results to ensure the report owns its data
		Gates:    make([]policy.CheckResult, len(result.Results)),
		Findings: enrichFindings(result.Findings),
	}

	for i, res := range result.Results {
		report.Gates[i] = *res
	}

	return report, nil
}

// enrichFindings transforms policy findings into detailed report findings with remediation
func enrichFindings(findings []*policy.Finding) []FindingDetail {
	enriched := make([]FindingDetail, len(findings))

	for i, f := range findings {
		detail := FindingDetail{
			ID:        f.ID,
			Severity:  f.Severity,
			Title:     f.Title,
			Evidence:  f.Evidence,
			Impact:    f.Impact,
			FixSteps:  f.FixSteps,
			SsotLinks: f.SsotLinks,
		}

		// Add enhanced remediation steps based on severity and ID
		// This is where we could add logic to look up more detailed help
		detail.RemediationSteps = append(detail.FixSteps, "Run ./scripts/phase_gate_audit.sh to verify fix")

		// Map any explicit evidence paths if we had them in the Finding
		// For now, we assume evidence is part of the check result text

		enriched[i] = detail
	}

	return enriched
}
