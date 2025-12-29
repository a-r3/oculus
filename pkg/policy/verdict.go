package policy

// CalculateVerdict determines the overall verdict based on check results and severity
func CalculateVerdict(results []*CheckResult) Verdict {
	hasS0 := false
	hasS1 := false
	hasS2orS3 := false

	for _, result := range results {
		if result.Passed {
			continue
		}

		switch result.Severity {
		case SeverityS0:
			hasS0 = true
		case SeverityS1:
			hasS1 = true
		case SeverityS2, SeverityS3:
			hasS2orS3 = true
		}
	}

	// Verdict calculation per phase_profiles/README.md:202-214
	if hasS0 {
		return VerdictCriticalViolations
	}
	if hasS1 {
		return VerdictBlocked
	}
	if hasS2orS3 {
		return VerdictPassWithWarnings
	}
	return VerdictPass
}
