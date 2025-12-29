package report

import (
	"time"

	"github.com/oculus-project/oculus/pkg/policy"
)

// GateReport represents the complete gate report structure
type GateReport struct {
	Metadata ReportMetadata       `json:"metadata"`
	Summary  GateSummary          `json:"summary"`
	Gates    []policy.CheckResult `json:"gates"`
	Findings []FindingDetail      `json:"findings,omitempty"`
}

// ReportMetadata contains metadata about the report execution
type ReportMetadata struct {
	RunID       string    `json:"run_id"`
	Timestamp   time.Time `json:"timestamp"`
	PhaseID     string    `json:"phase_id"`
	Mode        string    `json:"mode"`
	ProfilePath string    `json:"profile_path"`
}

// GateSummary contains summary statistics
type GateSummary struct {
	Verdict      policy.Verdict `json:"verdict"`
	ChecksTotal  int            `json:"checks_total"`
	ChecksPassed int            `json:"checks_passed"`
	ChecksFailed int            `json:"checks_failed"`
}

// FindingDetail extends policy.Finding with remediation steps
type FindingDetail struct {
	ID               string          `json:"id"`
	Severity         policy.Severity `json:"severity"`
	Title            string          `json:"title"`
	Evidence         string          `json:"evidence"`
	Impact           string          `json:"impact"`
	FixSteps         []string        `json:"fix_steps"`
	RemediationSteps []string        `json:"remediation_steps,omitempty"`
	EvidencePaths    []string        `json:"evidence_paths,omitempty"`
	SsotLinks        []string        `json:"ssot_links,omitempty"`
}
