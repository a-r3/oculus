package generator

const (
	// PropertyTestTemplate is the main property test template
	PropertyTestTemplate = `
func Test{{.FunctionName}}Properties(t *testing.T) {
	// Property: TODO - Define your property invariant here
	// Example: "function is commutative", "output is always positive", etc.
	property := func({{.InputParams}}) bool {
		result := {{.FunctionName}}({{.InputArgs}})
		
		// TODO: Add your property check here
		// Examples:
		// - Check result bounds: result >= 0
		// - Check invariants: f(a,b) == f(b,a) 
		// - Check consistency: result meets expected conditions
		
		_ = result // Remove this once you add actual checks
		return true // Replace with actual property validation
	}
	
	config := &quick.Config{
		MaxCount: 100, // Number of test cases to generate
	}
	
	if err := quick.Check(property, config); err != nil {
		t.Error(err)
	}
}
`

	// GeneratorExampleTemplate shows how to define custom generators
	GeneratorExampleTemplate = `
// Example: Custom generator for constrained values
// Uncomment and adapt as needed:
/*
type constrainedInt int

func (constrainedInt) Generate(rand *rand.Rand, size int) reflect.Value {
	// Generate integer in specific range
	value := rand.Intn(100) // 0-99
	return reflect.ValueOf(constrainedInt(value))
}
*/
`

	// StatefulPropertyTemplate is for stateful property testing
	StatefulPropertyTemplate = `
// Stateful property test example (for testing sequences of operations)
// Uncomment and adapt as needed:
/*
func Test{{.FunctionName}}StatefulProperties(t *testing.T) {
	property := func(operations []Operation) bool {
		// 1. Initialize state
		state := NewState()
		
		// 2. Apply operations
		for _, op := range operations {
			state = state.Apply(op)
		}
		
		// 3. Check invariants hold
		return state.IsValid()
	}
	
	if err := quick.Check(property, nil); err != nil {
		t.Error(err)
	}
}
*/
`

	// FileHeader is the standard test file header
	FileHeader = `package {{.Package}}

import (
	"testing"
	"testing/quick"
)
`
)
