package policy

import (
	"fmt"
	"os"
	"path/filepath"
)

// EvaluationContext contains the context needed for policy evaluation
type EvaluationContext struct {
	RepoRoot string            // Absolute path to repository root
	SotPath  string            // Path to Single Source of Truth document
	Phase    string            // Phase identifier (e.g., "PHASE4")
	Env      map[string]string // Environment variables for substitution
}

// EvaluationResult contains the results of a policy evaluation
type EvaluationResult struct {
	ProfilePath  string         `json:"profile_path"`
	PhaseID      string         `json:"phase_id"`
	Mode         string         `json:"mode"`
	Verdict      Verdict        `json:"verdict"`
	ChecksTotal  int            `json:"checks_total"`
	ChecksPassed int            `json:"checks_passed"`
	ChecksFailed int            `json:"checks_failed"`
	Results      []*CheckResult `json:"results"`
	Findings     []*Finding     `json:"findings,omitempty"`
}

// Evaluator is the policy evaluation engine
type Evaluator struct {
	ctx EvaluationContext
}

// NewEvaluator creates a new policy evaluator with the given context
func NewEvaluator(ctx EvaluationContext) *Evaluator {
	return &Evaluator{ctx: ctx}
}

// Evaluate runs all checks for the specified mode in the profile
func (e *Evaluator) Evaluate(profile *Profile, mode string) (*EvaluationResult, error) {
	modeConfig, ok := profile.Modes[mode]
	if !ok {
		return nil, fmt.Errorf("mode %s not found in profile", mode)
	}

	result := &EvaluationResult{
		PhaseID:  profile.PhaseID,
		Mode:     mode,
		Results:  make([]*CheckResult, 0),
		Findings: make([]*Finding, 0),
	}

	// Check required directories
	for _, dir := range modeConfig.RequiredDirs {
		checkResult := e.checkRequiredDir(dir)
		result.Results = append(result.Results, checkResult)
		if !checkResult.Passed {
			result.ChecksFailed++
		} else {
			result.ChecksPassed++
		}
	}

	// Check required files
	for _, file := range modeConfig.RequiredFiles {
		checkResult := e.checkRequiredFile(file)
		result.Results = append(result.Results, checkResult)
		if !checkResult.Passed {
			result.ChecksFailed++
		} else {
			result.ChecksPassed++
		}
	}

	// Run profile checks
	for _, check := range modeConfig.Checks {
		checkResult, err := e.evaluateCheck(&check)
		if err != nil {
			return nil, fmt.Errorf("evaluating check %s: %w", check.ID, err)
		}

		result.Results = append(result.Results, checkResult)
		if !checkResult.Passed {
			result.ChecksFailed++

			// Create finding for failed check
			finding := &Finding{
				ID:       checkResult.CheckID,
				Severity: checkResult.Severity,
				Title:    fmt.Sprintf("Check %s failed", checkResult.CheckID),
				Evidence: checkResult.Evidence,
				Impact:   fmt.Sprintf("Severity %s violation", checkResult.Severity),
				FixSteps: []string{"Review check requirements", "Address identified issues"},
			}
			if check.SsotBasis != "" {
				finding.SsotLinks = []string{check.SsotBasis}
			}
			result.Findings = append(result.Findings, finding)
		} else {
			result.ChecksPassed++
		}
	}

	result.ChecksTotal = result.ChecksPassed + result.ChecksFailed
	result.Verdict = CalculateVerdict(result.Results)

	return result, nil
}

// evaluateCheck dispatches check evaluation based on check type
func (e *Evaluator) evaluateCheck(check *Check) (*CheckResult, error) {
	checkType := CheckType(check.Type)
	severity := Severity(check.SeverityOnFail)

	switch checkType {
	case CheckTypeSotExists:
		return e.checkSotExists(check, severity)
	case CheckTypeYamlParse:
		return e.checkYamlParse(check, severity)
	case CheckTypeJsonParse:
		return e.checkJsonParse(check, severity)
	case CheckTypeJsonCanonical:
		return e.checkJsonCanonical(check, severity)
	case CheckTypeMdHasH1:
		return e.checkMdHasH1(check, severity)
	case CheckTypeFileExists:
		return e.checkFileExists(check, severity)
	case CheckTypeCmd:
		return e.checkCmd(check, severity)
	case CheckTypeOptionalFilesExist:
		return e.checkOptionalFilesExist(check, severity)
	default:
		return &CheckResult{
			CheckID:   check.ID,
			CheckType: checkType,
			Passed:    false,
			Severity:  severity,
			Evidence:  fmt.Sprintf("Unknown check type: %s", check.Type),
		}, nil
	}
}

// checkRequiredDir verifies a required directory exists
func (e *Evaluator) checkRequiredDir(dir string) *CheckResult {
	path := filepath.Join(e.ctx.RepoRoot, dir)
	info, err := os.Stat(path)

	if err != nil || !info.IsDir() {
		return &CheckResult{
			CheckID:   fmt.Sprintf("required-dir-%s", dir),
			CheckType: CheckTypeFileExists,
			Passed:    false,
			Severity:  SeverityS1,
			Evidence:  fmt.Sprintf("Directory not found: %s", dir),
		}
	}

	return &CheckResult{
		CheckID:   fmt.Sprintf("required-dir-%s", dir),
		CheckType: CheckTypeFileExists,
		Passed:    true,
		Severity:  SeverityS1,
		Evidence:  fmt.Sprintf("Directory exists: %s", dir),
	}
}

// checkRequiredFile verifies a required file exists
func (e *Evaluator) checkRequiredFile(file string) *CheckResult {
	path := filepath.Join(e.ctx.RepoRoot, file)
	info, err := os.Stat(path)

	if err != nil || info.IsDir() {
		return &CheckResult{
			CheckID:   fmt.Sprintf("required-file-%s", file),
			CheckType: CheckTypeFileExists,
			Passed:    false,
			Severity:  SeverityS1,
			Evidence:  fmt.Sprintf("File not found: %s", file),
		}
	}

	return &CheckResult{
		CheckID:   fmt.Sprintf("required-file-%s", file),
		CheckType: CheckTypeFileExists,
		Passed:    true,
		Severity:  SeverityS1,
		Evidence:  fmt.Sprintf("File exists: %s", file),
	}
}
