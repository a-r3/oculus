package kg

import (
	"crypto/sha256"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Extractor extracts code entities from source files
type Extractor struct {
	repoRoot string
}

// NewExtractor creates a new code entity extractor
func NewExtractor(repoRoot string) *Extractor {
	return &Extractor{
		repoRoot: repoRoot,
	}
}

// ExtractFromFile extracts nodes and edges from a single Go file
func (e *Extractor) ExtractFromFile(filePath string) ([]Node, []Edge, error) {
	// Make path relative to repo root
	relPath, err := filepath.Rel(e.repoRoot, filePath)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get relative path: %w", err)
	}

	// Compute file hash
	hash, size, err := computeFileHash(filePath)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to compute file hash: %w", err)
	}

	// Parse the file
	fset := token.NewFileSet()
	node, err := parser.ParseFile(fset, filePath, nil, parser.ParseComments)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to parse file: %w", err)
	}

	nodes := []Node{}
	edges := []Edge{}

	// Create FILE node
	fileNode := NewFileNode(relPath, hash, "go", size)
	nodes = append(nodes, fileNode)

	// Create MODULE node (Go package)
	if node.Name != nil {
		moduleName := node.Name.Name
		moduleNode := NewModuleNode(relPath, moduleName, "go")
		nodes = append(nodes, moduleNode)
	}

	// Extract imports
	for _, imp := range node.Imports {
		if imp.Path != nil {
			importPath := strings.Trim(imp.Path.Value, "\"")
			// Create edge from this module to imported module
			// For now, we'll use a simplified ID (would need full resolution in production)
			importID := fmt.Sprintf("module:%s", importPath)

			edge := NewImportsEdge(fileNode.ID, importID)
			edges = append(edges, edge)
		}
	}

	// Extract functions
	ast.Inspect(node, func(n ast.Node) bool {
		switch decl := n.(type) {
		case *ast.FuncDecl:
			if decl.Name != nil {
				funcName := decl.Name.Name
				fqn := funcName

				// If it's a method, include receiver type
				if decl.Recv != nil && len(decl.Recv.List) > 0 {
					if recvType := decl.Recv.List[0].Type; recvType != nil {
						receiverName := extractTypeName(recvType)
						fqn = fmt.Sprintf("%s.%s", receiverName, funcName)
					}
				}

				// Get line numbers
				startPos := fset.Position(decl.Pos())
				endPos := fset.Position(decl.End())

				funcNode := NewFunctionNode(
					relPath,
					funcName,
					fqn,
					fileNode.ID,
					startPos.Line,
					endPos.Line,
				)
				nodes = append(nodes, funcNode)
			}
		}
		return true
	})

	return nodes, edges, nil
}

// ExtractFromDirectory recursively extracts entities from all Go files in a directory
func (e *Extractor) ExtractFromDirectory(dirPath string, excludePatterns []string) (*KnowledgeGraph, error) {
	kg := NewKnowledgeGraph(e.repoRoot)

	err := filepath.Walk(dirPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Skip directories
		if info.IsDir() {
			// Check if directory should be excluded
			for _, pattern := range excludePatterns {
				matched, _ := filepath.Match(pattern, info.Name())
				if matched || strings.Contains(path, pattern) {
					return filepath.SkipDir
				}
			}
			return nil
		}

		// Only process .go files
		if !strings.HasSuffix(path, ".go") {
			return nil
		}

		// Extract from file
		nodes, edges, err := e.ExtractFromFile(path)
		if err != nil {
			// Log error but continue processing other files
			fmt.Fprintf(os.Stderr, "Warning: failed to extract from %s: %v\n", path, err)
			return nil
		}

		// Add nodes
		for _, node := range nodes {
			if err := kg.AddNode(node); err != nil {
				// Ignore duplicate node errors (might be package-level duplicates)
				if !strings.Contains(err.Error(), "duplicate node ID") {
					return fmt.Errorf("failed to add node: %w", err)
				}
			}
		}

		// Add edges
		for _, edge := range edges {
			// For imports, we might reference nodes that don't exist yet
			// So we skip referential integrity check here and validate later
			kg.Edges = append(kg.Edges, edge)
		}

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to walk directory: %w", err)
	}

	return kg, nil
}

// Helper functions

func computeFileHash(filePath string) (string, int64, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return "", 0, err
	}
	defer f.Close()

	h := sha256.New()
	size, err := io.Copy(h, f)
	if err != nil {
		return "", 0, err
	}

	return fmt.Sprintf("%x", h.Sum(nil)), size, nil
}

func extractTypeName(expr ast.Expr) string {
	switch t := expr.(type) {
	case *ast.Ident:
		return t.Name
	case *ast.StarExpr:
		return extractTypeName(t.X)
	case *ast.SelectorExpr:
		return extractTypeName(t.Sel)
	default:
		return "unknown"
	}
}
