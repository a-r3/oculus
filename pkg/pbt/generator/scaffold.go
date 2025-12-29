package generator

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"strings"
	"text/template"

	"github.com/oculus-project/oculus/pkg/pbt/types"
)

// GenerateScaffold generates PBT scaffolding code based on configuration
func GenerateScaffold(config types.ScaffoldConfig) (string, error) {
	if config.Framework == "" {
		config.Framework = "testing/quick"
	}

	var buf bytes.Buffer

	// 1. Write file header
	headerData := map[string]string{"Package": config.Package}
	if err := renderTemplate(&buf, FileHeader, headerData); err != nil {
		return "", fmt.Errorf("rendering header: %w", err)
	}

	// 2. Generate property tests for each function
	for _, funcName := range config.Functions {
		// For minimal scaffolding, use template approach
		testData := map[string]string{
			"FunctionName": funcName,
			"InputParams":  "/* TODO: add function parameters */",
			"InputArgs":    "/* TODO: add function arguments */",
		}

		if err := renderTemplate(&buf, PropertyTestTemplate, testData); err != nil {
			return "", fmt.Errorf("rendering test for %s: %w", funcName, err)
		}
	}

	// 3. Add example templates if requested
	if config.IncludeExamples {
		buf.WriteString("\n// ========== Examples ==========\n")
		buf.WriteString(GeneratorExampleTemplate)
		buf.WriteString("\n")

		exampleData := map[string]string{"FunctionName": "Example"}
		if err := renderTemplate(&buf, StatefulPropertyTemplate, exampleData); err != nil {
			return "", fmt.Errorf("rendering stateful example: %w", err)
		}
	}

	return buf.String(), nil
}

// AnalyzeFunction extracts function information from Go source code
// This is a simplified version for Option A
func AnalyzeFunction(sourceFile, functionName string) (*types.FunctionInfo, error) {
	fset := token.NewFileSet()
	node, err := parser.ParseFile(fset, sourceFile, nil, 0)
	if err != nil {
		return nil, fmt.Errorf("parsing file: %w", err)
	}

	for _, decl := range node.Decls {
		funcDecl, ok := decl.(*ast.FuncDecl)
		if !ok || funcDecl.Name.Name != functionName {
			continue
		}

		return extractFunctionInfo(funcDecl), nil
	}

	return nil, fmt.Errorf("function %s not found in %s", functionName, sourceFile)
}

// extractFunctionInfo converts AST function declaration to FunctionInfo
func extractFunctionInfo(funcDecl *ast.FuncDecl) *types.FunctionInfo {
	info := &types.FunctionInfo{
		Name:       funcDecl.Name.Name,
		IsExported: ast.IsExported(funcDecl.Name.Name),
		Params:     make([]types.Param, 0),
		Returns:    make([]types.Return, 0),
	}

	// Extract parameters
	if funcDecl.Type.Params != nil {
		for _, field := range funcDecl.Type.Params.List {
			typeStr := exprToString(field.Type)
			if len(field.Names) == 0 {
				// Unnamed parameter
				info.Params = append(info.Params, types.Param{
					Name: "_",
					Type: typeStr,
				})
			} else {
				for _, name := range field.Names {
					info.Params = append(info.Params, types.Param{
						Name: name.Name,
						Type: typeStr,
					})
				}
			}
		}
	}

	// Extract returns
	if funcDecl.Type.Results != nil {
		for _, field := range funcDecl.Type.Results.List {
			typeStr := exprToString(field.Type)
			if len(field.Names) == 0 {
				// Unnamed return
				info.Returns = append(info.Returns, types.Return{
					Name: "",
					Type: typeStr,
				})
			} else {
				for _, name := range field.Names {
					info.Returns = append(info.Returns, types.Return{
						Name: name.Name,
						Type: typeStr,
					})
				}
			}
		}
	}

	return info
}

// exprToString converts an AST expression to a string
func exprToString(expr ast.Expr) string {
	switch e := expr.(type) {
	case *ast.Ident:
		return e.Name
	case *ast.SelectorExpr:
		return exprToString(e.X) + "." + e.Sel.Name
	case *ast.StarExpr:
		return "*" + exprToString(e.X)
	case *ast.ArrayType:
		return "[]" + exprToString(e.Elt)
	case *ast.MapType:
		return "map[" + exprToString(e.Key) + "]" + exprToString(e.Value)
	default:
		return "interface{}"
	}
}

// renderTemplate renders a template with given data
func renderTemplate(buf *bytes.Buffer, tmplStr string, data interface{}) error {
	tmpl, err := template.New("scaffold").Parse(tmplStr)
	if err != nil {
		return fmt.Errorf("parsing template: %w", err)
	}

	return tmpl.Execute(buf, data)
}

// FormatInputParams formats function parameters for property signature
func FormatInputParams(params []types.Param) string {
	parts := make([]string, len(params))
	for i, p := range params {
		parts[i] = fmt.Sprintf("%s %s", p.Name, p.Type)
	}
	return strings.Join(parts, ", ")
}

// FormatInputArgs formats function parameters as arguments
func FormatInputArgs(params []types.Param) string {
	parts := make([]string, len(params))
	for i, p := range params {
		parts[i] = p.Name
	}
	return strings.Join(parts, ", ")
}
