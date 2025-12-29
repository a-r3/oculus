package generator

import (
	"fmt"

	"github.com/oculus-project/oculus/pkg/pbt/types"
)

// SuggestGenerators suggests generators for function parameters
func SuggestGenerators(params []types.Param) []types.GeneratorSuggestion {
	suggestions := make([]types.GeneratorSuggestion, 0, len(params))

	for _, param := range params {
		suggestion := suggestForType(param)
		suggestions = append(suggestions, suggestion)
	}

	return suggestions
}

// suggestForType returns a generator suggestion for a specific type
func suggestForType(param types.Param) types.GeneratorSuggestion {
	suggestion := types.GeneratorSuggestion{
		ParamName: param.Name,
		ParamType: param.Type,
	}

	switch param.Type {
	case "int", "int8", "int16", "int32", "int64":
		suggestion.Code = fmt.Sprintf("rand.Intn(1000) // %s", param.Name)
		suggestion.Comment = "Generates random integers in range [0, 1000)"

	case "uint", "uint8", "uint16", "uint32", "uint64":
		suggestion.Code = fmt.Sprintf("uint(rand.Intn(1000)) // %s", param.Name)
		suggestion.Comment = "Generates random unsigned integers"

	case "float32", "float64":
		suggestion.Code = fmt.Sprintf("rand.Float64() * 1000 // %s", param.Name)
		suggestion.Comment = "Generates random floats"

	case "string":
		suggestion.Code = fmt.Sprintf("randomString(rand, 20) // %s", param.Name)
		suggestion.Comment = "Generates random strings (helper needed)"

	case "bool":
		suggestion.Code = fmt.Sprintf("rand.Intn(2) == 1 // %s", param.Name)
		suggestion.Comment = "Generates random booleans"

	case "[]byte":
		suggestion.Code = fmt.Sprintf("randomBytes(rand, 32) // %s", param.Name)
		suggestion.Comment = "Generates random byte slices (helper needed)"

	default:
		// For complex types, provide placeholder
		if len(param.Type) > 2 && param.Type[:2] == "[]" {
			// Slice type
			elemType := param.Type[2:]
			suggestion.Code = fmt.Sprintf("make(%s, rand.Intn(10)) // %s", param.Type, param.Name)
			suggestion.Comment = fmt.Sprintf("Generates slice of %s (populate manually)", elemType)
		} else {
			// Struct or custom type
			suggestion.Code = fmt.Sprintf("%s{} // TODO: populate fields", param.Type)
			suggestion.Comment = fmt.Sprintf("Custom generator needed for %s", param.Type)
		}
	}

	return suggestion
}

// GeneratorHelpers returns common helper functions for generators
func GeneratorHelpers() string {
	return `
// Helper functions for generators

func randomString(rand *rand.Rand, maxLen int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	length := rand.Intn(maxLen) + 1
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[rand.Intn(len(charset))]
	}
	return string(b)
}

func randomBytes(rand *rand.Rand, maxLen int) []byte {
	length := rand.Intn(maxLen) + 1
	b := make([]byte, length)
	rand.Read(b)
	return b
}
`
}
