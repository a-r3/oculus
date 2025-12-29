package policy

import (
	"os"
	"path/filepath"
	"testing"
)

func TestEvaluatorSotExists(t *testing.T) {
	tmpDir := t.TempDir()
	sotPath := filepath.Join(tmpDir, "sot.md")

	// Create SOT file
	if err := os.WriteFile(sotPath, []byte("# SOT"), 0644); err != nil {
		t.Fatal(err)
	}

	ctx := EvaluationContext{
		RepoRoot: tmpDir,
		SotPath:  sotPath,
		Phase:    "TEST",
	}

	evaluator := NewEvaluator(ctx)

	check := &Check{
		ID:             "TEST-SOT",
		Type:           string(CheckTypeSotExists),
		SeverityOnFail: string(SeverityS0),
	}

	result, err := evaluator.checkSotExists(check, SeverityS0)
	if err != nil {
		t.Fatalf("checkSotExists failed: %v", err)
	}

	if !result.Passed {
		t.Errorf("Expected check to pass, got: %s", result.Evidence)
	}
}

func TestEvaluatorFileExists(t *testing.T) {
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.txt")

	// Create test file
	if err := os.WriteFile(testFile, []byte("test"), 0644); err != nil {
		t.Fatal(err)
	}

	ctx := EvaluationContext{
		RepoRoot: tmpDir,
		SotPath:  "",
		Phase:    "TEST",
	}

	evaluator := NewEvaluator(ctx)

	check := &Check{
		ID:             "TEST-FILE",
		Type:           string(CheckTypeFileExists),
		SeverityOnFail: string(SeverityS1),
		Path:           "test.txt",
	}

	result, err := evaluator.checkFileExists(check, SeverityS1)
	if err != nil {
		t.Fatalf("checkFileExists failed: %v", err)
	}

	if !result.Passed {
		t.Errorf("Expected check to pass, got: %s", result.Evidence)
	}
}

func TestEvaluatorYamlParse(t *testing.T) {
	tmpDir := t.TempDir()
	yamlFile := filepath.Join(tmpDir, "test.yaml")

	// Create valid YAML
	yamlContent := `version: 1
description: Test
`
	if err := os.WriteFile(yamlFile, []byte(yamlContent), 0644); err != nil {
		t.Fatal(err)
	}

	ctx := EvaluationContext{
		RepoRoot: tmpDir,
		SotPath:  "",
		Phase:    "TEST",
	}

	evaluator := NewEvaluator(ctx)

	check := &Check{
		ID:             "TEST-YAML",
		Type:           string(CheckTypeYamlParse),
		SeverityOnFail: string(SeverityS1),
		Files:          []string{"test.yaml"},
	}

	result, err := evaluator.checkYamlParse(check, SeverityS1)
	if err != nil {
		t.Fatalf("checkYamlParse failed: %v", err)
	}

	if !result.Passed {
		t.Errorf("Expected YAML parse to pass, got: %s", result.Evidence)
	}
}

func TestEvaluatorJsonParse(t *testing.T) {
	tmpDir := t.TempDir()
	jsonFile := filepath.Join(tmpDir, "test.json")

	// Create valid JSON
	jsonContent := `{"key": "value"}`
	if err := os.WriteFile(jsonFile, []byte(jsonContent), 0644); err != nil {
		t.Fatal(err)
	}

	ctx := EvaluationContext{
		RepoRoot: tmpDir,
		SotPath:  "",
		Phase:    "TEST",
	}

	evaluator := NewEvaluator(ctx)

	check := &Check{
		ID:             "TEST-JSON",
		Type:           string(CheckTypeJsonParse),
		SeverityOnFail: string(SeverityS1),
		Files:          []string{"test.json"},
	}

	result, err := evaluator.checkJsonParse(check, SeverityS1)
	if err != nil {
		t.Fatalf("checkJsonParse failed: %v", err)
	}

	if !result.Passed {
		t.Errorf("Expected JSON parse to pass, got: %s", result.Evidence)
	}
}

func TestCalculateVerdict(t *testing.T) {
	tests := []struct {
		name    string
		results []*CheckResult
		want    Verdict
	}{
		{
			name: "all passed",
			results: []*CheckResult{
				{Passed: true, Severity: SeverityS1},
				{Passed: true, Severity: SeverityS2},
			},
			want: VerdictPass,
		},
		{
			name: "S0 failure",
			results: []*CheckResult{
				{Passed: false, Severity: SeverityS0},
				{Passed: true, Severity: SeverityS1},
			},
			want: VerdictCriticalViolations,
		},
		{
			name: "S1 failure",
			results: []*CheckResult{
				{Passed: false, Severity: SeverityS1},
				{Passed: true, Severity: SeverityS2},
			},
			want: VerdictBlocked,
		},
		{
			name: "S2 failure",
			results: []*CheckResult{
				{Passed: false, Severity: SeverityS2},
				{Passed: true, Severity: SeverityS1},
			},
			want: VerdictPassWithWarnings,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CalculateVerdict(tt.results)
			if got != tt.want {
				t.Errorf("CalculateVerdict() = %v, want %v", got, tt.want)
			}
		})
	}
}
