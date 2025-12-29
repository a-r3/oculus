package report

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/oculus-project/oculus/pkg/policy"
)

func TestGenerateReport(t *testing.T) {
	evalResult := &policy.EvaluationResult{
		PhaseID:      "PHASE4",
		Mode:         "entry",
		ProfilePath:  "phase_profiles/PHASE4.yaml",
		Verdict:      policy.VerdictPassWithWarnings,
		ChecksTotal:  2,
		ChecksPassed: 1,
		ChecksFailed: 1,
		Results: []*policy.CheckResult{
			{
				CheckID:  "G-TEST-PASS",
				Passed:   true,
				Severity: policy.SeverityS0,
				Evidence: "Passed",
			},
			{
				CheckID:  "G-TEST-FAIL",
				Passed:   false,
				Severity: policy.SeverityS2,
				Evidence: "Failed",
			},
		},
		Findings: []*policy.Finding{
			{
				ID:       "G-TEST-FAIL",
				Severity: policy.SeverityS2,
				Title:    "Test Failure",
				Evidence: "Failed",
				FixSteps: []string{"Fix it"},
			},
		},
	}

	report, err := GenerateReport(evalResult)
	if err != nil {
		t.Fatalf("GenerateReport failed: %v", err)
	}

	// Verify metadata
	if report.Metadata.PhaseID != "PHASE4" {
		t.Errorf("Expected PhaseID PHASE4, got %s", report.Metadata.PhaseID)
	}
	if report.Metadata.Mode != "entry" {
		t.Errorf("Expected Mode entry, got %s", report.Metadata.Mode)
	}

	// Verify summary
	if report.Summary.Verdict != policy.VerdictPassWithWarnings {
		t.Errorf("Expected Verdict %s, got %s", policy.VerdictPassWithWarnings, report.Summary.Verdict)
	}
	if report.Summary.ChecksTotal != 2 {
		t.Errorf("Expected 2 total checks, got %d", report.Summary.ChecksTotal)
	}

	// Verify findings enriched
	if len(report.Findings) != 1 {
		t.Fatalf("Expected 1 finding, got %d", len(report.Findings))
	}
	if len(report.Findings[0].RemediationSteps) == 0 {
		t.Error("Expected remediation steps to be added")
	}
}

func TestReportToJSON(t *testing.T) {
	report := &GateReport{
		Metadata: ReportMetadata{
			RunID:     "test-run",
			Timestamp: time.Now(),
		},
		Summary: GateSummary{
			Verdict: policy.VerdictPass,
		},
	}

	data, err := report.ToJSON()
	if err != nil {
		t.Fatalf("ToJSON failed: %v", err)
	}

	var parsed map[string]interface{}
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatalf("Failed to parse generated JSON: %v", err)
	}

	if _, ok := parsed["metadata"]; !ok {
		t.Error("JSON missing metadata field")
	}
}

func TestReportToMarkdown(t *testing.T) {
	report := &GateReport{
		Metadata: ReportMetadata{
			RunID:     "test-run",
			PhaseID:   "PHASE4",
			Timestamp: time.Now(),
			Mode:      "entry",
		},
		Summary: GateSummary{
			Verdict: policy.VerdictPass,
		},
		Gates: []policy.CheckResult{
			{
				CheckID:   "G-TEST",
				CheckType: "cmd",
				Passed:    true,
				Severity:  policy.SeverityS1,
				Evidence:  "Output",
			},
		},
	}

	md := report.ToMarkdown()

	expectedStrings := []string{
		"# Oculus Gate Report: PHASE4",
		"**Run ID:** test-run",
		"## Summary",
		"## Gate Details",
		"| G-TEST | cmd | S1 | ✅ PASS | Output |",
	}

	for _, s := range expectedStrings {
		if !strings.Contains(md, s) {
			t.Errorf("Markdown missing expected string: %s", s)
		}
	}
}
