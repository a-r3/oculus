package types

// ScaffoldConfig defines configuration for PBT scaffolding generation
type ScaffoldConfig struct {
	// Package name for the generated test file
	Package string

	// Functions to generate property tests for
	Functions []string

	// OutputPath for the generated test file
	OutputPath string

	// Framework specifies which PBT framework to use
	// Supported: "testing/quick" (default), "gopter", "rapid"
	Framework string

	// IncludeExamples adds example property tests
	IncludeExamples bool
}

// FunctionInfo represents extracted information about a function
type FunctionInfo struct {
	Name       string
	Params     []Param
	Returns    []Return
	IsExported bool
}

// Param represents a function parameter
type Param struct {
	Name string
	Type string
}

// Return represents a function return value
type Return struct {
	Name string // May be empty for unnamed returns
	Type string
}

// GeneratorSuggestion suggests a generator for a given type
type GeneratorSuggestion struct {
	ParamName string
	ParamType string
	Code      string // Generator code snippet
	Comment   string // Explanation
}
