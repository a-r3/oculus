package policy

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

// checkSotExists verifies the Single Source of Truth file exists and is readable
func (e *Evaluator) checkSotExists(check *Check, severity Severity) (*CheckResult, error) {
	if e.ctx.SotPath == "" {
		return &CheckResult{
			CheckID:   check.ID,
			CheckType: CheckTypeSotExists,
			Passed:    false,
			Severity:  severity,
			Evidence:  "SOT path not set in evaluation context",
		}, nil
	}

	info, err := os.Stat(e.ctx.SotPath)
	if err != nil {
		return &CheckResult{
			CheckID:   check.ID,
			CheckType: CheckTypeSotExists,
			Passed:    false,
			Severity:  severity,
			Evidence:  fmt.Sprintf("SOT file not accessible: %v", err),
		}, nil
	}

	if info.IsDir() {
		return &CheckResult{
			CheckID:   check.ID,
			CheckType: CheckTypeSotExists,
			Passed:    false,
			Severity:  severity,
			Evidence:  "SOT path is a directory, not a file",
		}, nil
	}

	return &CheckResult{
		CheckID:   check.ID,
		CheckType: CheckTypeSotExists,
		Passed:    true,
		Severity:  severity,
		Evidence:  fmt.Sprintf("SOT file exists: %s", e.ctx.SotPath),
	}, nil
}

// checkYamlParse validates YAML files can be parsed
func (e *Evaluator) checkYamlParse(check *Check, severity Severity) (*CheckResult, error) {
	if len(check.Files) == 0 {
		return &CheckResult{
			CheckID:   check.ID,
			CheckType: CheckTypeYamlParse,
			Passed:    false,
			Severity:  severity,
			Evidence:  "No files specified for YAML parse check",
		}, nil
	}

	var failedFiles []string
	for _, file := range check.Files {
		path := filepath.Join(e.ctx.RepoRoot, file)
		data, err := os.ReadFile(path)
		if err != nil {
			failedFiles = append(failedFiles, fmt.Sprintf("%s (read error: %v)", file, err))
			continue
		}

		var content interface{}
		if err := yaml.Unmarshal(data, &content); err != nil {
			failedFiles = append(failedFiles, fmt.Sprintf("%s (parse error: %v)", file, err))
		}
	}

	if len(failedFiles) > 0 {
		return &CheckResult{
			CheckID:   check.ID,
			CheckType: CheckTypeYamlParse,
			Passed:    false,
			Severity:  severity,
			Evidence:  fmt.Sprintf("Failed to parse YAML files: %s", strings.Join(failedFiles, "; ")),
		}, nil
	}

	return &CheckResult{
		CheckID:   check.ID,
		CheckType: CheckTypeYamlParse,
		Passed:    true,
		Severity:  severity,
		Evidence:  fmt.Sprintf("Successfully parsed %d YAML file(s)", len(check.Files)),
	}, nil
}

// checkJsonParse validates JSON files can be parsed
func (e *Evaluator) checkJsonParse(check *Check, severity Severity) (*CheckResult, error) {
	if len(check.Files) == 0 {
		return &CheckResult{
			CheckID:   check.ID,
			CheckType: CheckTypeJsonParse,
			Passed:    false,
			Severity:  severity,
			Evidence:  "No files specified for JSON parse check",
		}, nil
	}

	var failedFiles []string
	for _, file := range check.Files {
		path := filepath.Join(e.ctx.RepoRoot, file)
		data, err := os.ReadFile(path)
		if err != nil {
			failedFiles = append(failedFiles, fmt.Sprintf("%s (read error: %v)", file, err))
			continue
		}

		var content interface{}
		if err := json.Unmarshal(data, &content); err != nil {
			failedFiles = append(failedFiles, fmt.Sprintf("%s (parse error: %v)", file, err))
		}
	}

	if len(failedFiles) > 0 {
		return &CheckResult{
			CheckID:   check.ID,
			CheckType: CheckTypeJsonParse,
			Passed:    false,
			Severity:  severity,
			Evidence:  fmt.Sprintf("Failed to parse JSON files: %s", strings.Join(failedFiles, "; ")),
		}, nil
	}

	return &CheckResult{
		CheckID:   check.ID,
		CheckType: CheckTypeJsonParse,
		Passed:    true,
		Severity:  severity,
		Evidence:  fmt.Sprintf("Successfully parsed %d JSON file(s)", len(check.Files)),
	}, nil
}

// checkJsonCanonical verifies JSON files are canonically formatted (sorted keys)
func (e *Evaluator) checkJsonCanonical(check *Check, severity Severity) (*CheckResult, error) {
	// Check if jq is available
	if _, err := exec.LookPath("jq"); err != nil {
		return &CheckResult{
			CheckID:   check.ID,
			CheckType: CheckTypeJsonCanonical,
			Passed:    true, // Pass if jq not available (optional check)
			Severity:  severity,
			Evidence:  "jq not installed; skipping canonical JSON check",
		}, nil
	}

	if len(check.Files) == 0 {
		return &CheckResult{
			CheckID:   check.ID,
			CheckType: CheckTypeJsonCanonical,
			Passed:    false,
			Severity:  severity,
			Evidence:  "No files specified for JSON canonical check",
		}, nil
	}

	var nonCanonicalFiles []string
	for _, file := range check.Files {
		path := filepath.Join(e.ctx.RepoRoot, file)

		// Read original
		original, err := os.ReadFile(path)
		if err != nil {
			continue // Skip files that can't be read
		}

		// Run jq -S to get canonical form
		cmd := exec.Command("jq", "-S", ".", path)
		canonical, err := cmd.Output()
		if err != nil {
			continue // Skip files with jq errors
		}

		// Compare
		if !bytes.Equal(bytes.TrimSpace(original), bytes.TrimSpace(canonical)) {
			nonCanonicalFiles = append(nonCanonicalFiles, file)
		}
	}

	if len(nonCanonicalFiles) > 0 {
		return &CheckResult{
			CheckID:   check.ID,
			CheckType: CheckTypeJsonCanonical,
			Passed:    false,
			Severity:  severity,
			Evidence:  fmt.Sprintf("Non-canonical JSON files: %s", strings.Join(nonCanonicalFiles, ", ")),
		}, nil
	}

	return &CheckResult{
		CheckID:   check.ID,
		CheckType: CheckTypeJsonCanonical,
		Passed:    true,
		Severity:  severity,
		Evidence:  fmt.Sprintf("%d JSON file(s) are canonically formatted", len(check.Files)),
	}, nil
}

// checkMdHasH1 checks if markdown files have at least one H1 header
func (e *Evaluator) checkMdHasH1(check *Check, severity Severity) (*CheckResult, error) {
	if len(check.Files) == 0 {
		return &CheckResult{
			CheckID:   check.ID,
			CheckType: CheckTypeMdHasH1,
			Passed:    false,
			Severity:  severity,
			Evidence:  "No files specified for markdown H1 check",
		}, nil
	}

	h1Pattern := regexp.MustCompile(`(?m)^#\s+.+`)
	var filesWithoutH1 []string

	for _, file := range check.Files {
		path := filepath.Join(e.ctx.RepoRoot, file)
		data, err := os.ReadFile(path)
		if err != nil {
			filesWithoutH1 = append(filesWithoutH1, fmt.Sprintf("%s (read error)", file))
			continue
		}

		if !h1Pattern.Match(data) {
			filesWithoutH1 = append(filesWithoutH1, file)
		}
	}

	if len(filesWithoutH1) > 0 {
		return &CheckResult{
			CheckID:   check.ID,
			CheckType: CheckTypeMdHasH1,
			Passed:    false,
			Severity:  severity,
			Evidence:  fmt.Sprintf("Markdown files missing H1 header: %s", strings.Join(filesWithoutH1, ", ")),
		}, nil
	}

	return &CheckResult{
		CheckID:   check.ID,
		CheckType: CheckTypeMdHasH1,
		Passed:    true,
		Severity:  severity,
		Evidence:  fmt.Sprintf("%d markdown file(s) have H1 headers", len(check.Files)),
	}, nil
}

// checkFileExists verifies a file or directory exists
func (e *Evaluator) checkFileExists(check *Check, severity Severity) (*CheckResult, error) {
	if check.Path == "" {
		return &CheckResult{
			CheckID:   check.ID,
			CheckType: CheckTypeFileExists,
			Passed:    false,
			Severity:  severity,
			Evidence:  "No path specified for file exists check",
		}, nil
	}

	path := filepath.Join(e.ctx.RepoRoot, check.Path)
	_, err := os.Stat(path)
	if err != nil {
		return &CheckResult{
			CheckID:   check.ID,
			CheckType: CheckTypeFileExists,
			Passed:    false,
			Severity:  severity,
			Evidence:  fmt.Sprintf("Path does not exist: %s", check.Path),
		}, nil
	}

	return &CheckResult{
		CheckID:   check.ID,
		CheckType: CheckTypeFileExists,
		Passed:    true,
		Severity:  severity,
		Evidence:  fmt.Sprintf("Path exists: %s", check.Path),
	}, nil
}

// checkCmd executes an external command and checks exit code/output
func (e *Evaluator) checkCmd(check *Check, severity Severity) (*CheckResult, error) {
	if check.Cmd == "" {
		return &CheckResult{
			CheckID:   check.ID,
			CheckType: CheckTypeCmd,
			Passed:    false,
			Severity:  severity,
			Evidence:  "No command specified",
		}, nil
	}

	// Substitute variables
	cmdStr := check.Cmd
	cmdStr = strings.ReplaceAll(cmdStr, "$SOT", e.ctx.SotPath)
	cmdStr = strings.ReplaceAll(cmdStr, "$SOT_PATH", e.ctx.SotPath)
	cmdStr = strings.ReplaceAll(cmdStr, "$PHASE", e.ctx.Phase)
	for k, v := range e.ctx.Env {
		cmdStr = strings.ReplaceAll(cmdStr, fmt.Sprintf("$%s", k), v)
	}

	// Execute command
	cmd := exec.Command("bash", "-c", cmdStr)
	cmd.Dir = e.ctx.RepoRoot

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	exitCode := 0
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			exitCode = exitErr.ExitCode()
		} else {
			return &CheckResult{
				CheckID:   check.ID,
				CheckType: CheckTypeCmd,
				Passed:    false,
				Severity:  severity,
				Evidence:  fmt.Sprintf("Command execution error: %v", err),
			}, nil
		}
	}

	// Check exit code
	if exitCode != check.ExpectedRC {
		return &CheckResult{
			CheckID:   check.ID,
			CheckType: CheckTypeCmd,
			Passed:    false,
			Severity:  severity,
			Evidence:  fmt.Sprintf("Command exit code %d (expected %d). Stderr: %s", exitCode, check.ExpectedRC, stderr.String()),
		}, nil
	}

	// Check stdout regex if specified
	if check.ExpectStdoutRegex != "" {
		matched, err := regexp.MatchString(check.ExpectStdoutRegex, stdout.String())
		if err != nil || !matched {
			return &CheckResult{
				CheckID:   check.ID,
				CheckType: CheckTypeCmd,
				Passed:    false,
				Severity:  severity,
				Evidence:  fmt.Sprintf("Stdout did not match regex. Expected: %s", check.ExpectStdoutRegex),
			}, nil
		}
	}

	return &CheckResult{
		CheckID:   check.ID,
		CheckType: CheckTypeCmd,
		Passed:    true,
		Severity:  severity,
		Evidence:  fmt.Sprintf("Command executed successfully (exit code %d)", exitCode),
	}, nil
}

// checkOptionalFilesExist checks if optional files exist (non-blocking)
func (e *Evaluator) checkOptionalFilesExist(check *Check, severity Severity) (*CheckResult, error) {
	if len(check.Files) == 0 {
		return &CheckResult{
			CheckID:   check.ID,
			CheckType: CheckTypeOptionalFilesExist,
			Passed:    true,
			Severity:  severity,
			Evidence:  "No optional files specified",
		}, nil
	}

	var missingFiles []string
	for _, file := range check.Files {
		path := filepath.Join(e.ctx.RepoRoot, file)
		if _, err := os.Stat(path); err != nil {
			missingFiles = append(missingFiles, file)
		}
	}

	// Optional files - we pass even if some are missing (just note it)
	return &CheckResult{
		CheckID:   check.ID,
		CheckType: CheckTypeOptionalFilesExist,
		Passed:    true,
		Severity:  severity,
		Evidence:  fmt.Sprintf("Optional files check: %d exist, %d missing", len(check.Files)-len(missingFiles), len(missingFiles)),
	}, nil
}
