package pbt

import (
	"testing"

	"github.com/oculus-project/oculus/pkg/pbt/generator"
	"github.com/oculus-project/oculus/pkg/pbt/types"
)

func TestScaffoldGeneration(t *testing.T) {
	config := types.ScaffoldConfig{
		Package:   "example",
		Functions: []string{"Add"},
		Framework: "testing/quick",
	}

	output, err := generator.GenerateScaffold(config)
	if err != nil {
		t.Fatalf("GenerateScaffold failed: %v", err)
	}

	// Verify basic structure
	if output == "" {
		t.Error("Expected non-empty output")
	}

	// Check for key elements
	expectedStrings := []string{
		"package example",
		"func TestAddProperties(t *testing.T)",
		"quick.Check",
		"testing/quick",
	}

	for _, expected := range expectedStrings {
		if !contains(output, expected) {
			t.Errorf("Output missing expected string: %s", expected)
		}
	}
}

func TestScaffoldWithExamples(t *testing.T) {
	config := types.ScaffoldConfig{
		Package:         "test",
		Functions:       []string{"Foo"},
		IncludeExamples: true,
	}

	output, err := generator.GenerateScaffold(config)
	if err != nil {
		t.Fatalf("GenerateScaffold with examples failed: %v", err)
	}

	// Verify example sections included
	if !contains(output, "Examples") {
		t.Error("Expected examples section")
	}

	if !contains(output, "Custom generator") {
		t.Error("Expected generator example")
	}
}

func TestGeneratorSuggestions(t *testing.T) {
	params := []types.Param{
		{Name: "x", Type: "int"},
		{Name: "y", Type: "int"},
		{Name: "s", Type: "string"},
		{Name: "b", Type: "bool"},
	}

	suggestions := generator.SuggestGenerators(params)

	if len(suggestions) != len(params) {
		t.Errorf("Expected %d suggestions, got %d", len(params), len(suggestions))
	}

	// Verify int suggestion
	if suggestions[0].ParamType != "int" {
		t.Errorf("Expected int type, got %s", suggestions[0].ParamType)
	}
	if !contains(suggestions[0].Code, "rand.Intn") {
		t.Error("Expected rand.Intn in int generator")
	}

	// Verify string suggestion
	if suggestions[2].ParamType != "string" {
		t.Errorf("Expected string type, got %s", suggestions[2].ParamType)
	}
	if !contains(suggestions[2].Code, "randomString") {
		t.Error("Expected randomString in string generator")
	}
}

func TestFormatInputParams(t *testing.T) {
	params := []types.Param{
		{Name: "a", Type: "int"},
		{Name: "b", Type: "string"},
	}

	result := generator.FormatInputParams(params)
	expected := "a int, b string"

	if result != expected {
		t.Errorf("Expected %q, got %q", expected, result)
	}
}

func TestFormatInputArgs(t *testing.T) {
	params := []types.Param{
		{Name: "x", Type: "int"},
		{Name: "y", Type: "int"},
	}

	result := generator.FormatInputArgs(params)
	expected := "x, y"

	if result != expected {
		t.Errorf("Expected %q, got %q", expected, result)
	}
}

// Helper function
func contains(s, substr string) bool {
	return len(s) > 0 && len(substr) > 0 && findSubstring(s, substr)
}

func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
