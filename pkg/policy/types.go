package policy

// Severity represents the severity level of a finding or check failure
type Severity string

const (
	SeverityS0 Severity = "S0" // Critical: SoT contradiction, security risk, data loss
	SeverityS1 Severity = "S1" // High: Missing required deliverable, broken CI
	SeverityS2 Severity = "S2" // Medium: Partial gap, non-blocking policy issue
	SeverityS3 Severity = "S3" // Low: Style, minor docs, informational
)

// CheckType represents the type of policy check to execute
type CheckType string

const (
	CheckTypeSotExists          CheckType = "sot_exists"
	CheckTypeYamlParse          CheckType = "yaml_parse"
	CheckTypeJsonParse          CheckType = "json_parse"
	CheckTypeJsonCanonical      CheckType = "json_canonical_jq"
	CheckTypeMdHasH1            CheckType = "md_has_h1"
	CheckTypeCmd                CheckType = "cmd"
	CheckTypeFileExists         CheckType = "file_exists"
	CheckTypeOptionalFilesExist CheckType = "optional_files_exist"
)

// Verdict represents the overall result of policy evaluation
type Verdict string

const (
	VerdictPass               Verdict = "PASS"
	VerdictPassWithWarnings   Verdict = "PASS_WITH_WARNINGS"
	VerdictBlocked            Verdict = "BLOCKED"
	VerdictCriticalViolations Verdict = "CRITICAL_VIOLATIONS"
)

// CheckResult represents the result of a single check execution
type CheckResult struct {
	CheckID   string    `json:"check_id"`
	CheckType CheckType `json:"check_type"`
	Passed    bool      `json:"passed"`
	Severity  Severity  `json:"severity"`
	Evidence  string    `json:"evidence"`
	ErrorMsg  string    `json:"error_msg,omitempty"`
}

// Finding represents a policy violation or issue
type Finding struct {
	ID        string   `json:"id"`
	Severity  Severity `json:"severity"`
	Title     string   `json:"title"`
	Evidence  string   `json:"evidence"`
	Impact    string   `json:"impact"`
	FixSteps  []string `json:"fix_steps"`
	SsotLinks []string `json:"ssot_links,omitempty"`
}
