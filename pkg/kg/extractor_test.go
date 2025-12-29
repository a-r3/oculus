package kg

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Test file content for extraction
const testGoCode = `package testpkg

import (
	"fmt"
	"strings"
)

// TestFunction is a test function
func TestFunction() {
	fmt.Println("hello")
}

// Add adds two numbers
func Add(a, b int) int {
	return a + b
}

type Calculator struct{}

// Multiply is a method on Calculator
func (c *Calculator) Multiply(a, b int) int {
	return a * b
}
`

func TestExtractFromFile(t *testing.T) {
	// Create temporary directory
	tmpDir := t.TempDir()

	// Create test file
	testFile := filepath.Join(tmpDir, "test.go")
	err := os.WriteFile(testFile, []byte(testGoCode), 0644)
	if err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	// Create extractor
	extractor := NewExtractor(tmpDir)

	// Extract entities
	nodes, edges, err := extractor.ExtractFromFile(testFile)
	if err != nil {
		t.Fatalf("failed to extract: %v", err)
	}

	// Verify we got nodes
	if len(nodes) == 0 {
		t.Fatal("expected at least one node")
	}

	// Should have: FILE, MODULE, and 3 FUNCTIONs
	// FILE + MODULE + TestFunction + Add + Multiply = 5 nodes
	if len(nodes) != 5 {
		t.Errorf("expected 5 nodes, got %d", len(nodes))
		for i, node := range nodes {
			t.Logf("Node %d: %s (%s)", i, node.ID, node.Type)
		}
	}

	// Check FILE node exists
	hasFileNode := false
	for _, node := range nodes {
		if node.Type == NodeTypeFile {
			hasFileNode = true
			// Verify properties
			if node.Properties["path"] == nil {
				t.Error("FILE node missing path property")
			}
			if node.Properties["sha256"] == nil {
				t.Error("FILE node missing sha256 property")
			}
			if node.Properties["size_bytes"] == nil {
				t.Error("FILE node missing size_bytes property")
			}
		}
	}
	if !hasFileNode {
		t.Error("expected FILE node")
	}

	// Check MODULE node exists
	hasModuleNode := false
	for _, node := range nodes {
		if node.Type == NodeTypeModule {
			hasModuleNode = true
			name, ok := node.Properties["name"].(string)
			if !ok || name != "testpkg" {
				t.Errorf("expected module name 'testpkg', got %v", node.Properties["name"])
			}
		}
	}
	if !hasModuleNode {
		t.Error("expected MODULE node")
	}

	// Check FUNCTION nodes
	funcCount := 0
	for _, node := range nodes {
		if node.Type == NodeTypeFunction {
			funcCount++
			// Verify function has required properties
			if node.Properties["name"] == nil {
				t.Error("FUNCTION node missing name property")
			}
			if node.Properties["fqn"] == nil {
				t.Error("FUNCTION node missing fqn property")
			}
			if node.Properties["line_start"] == nil {
				t.Error("FUNCTION node missing line_start property")
			}
			if node.Properties["line_end"] == nil {
				t.Error("FUNCTION node missing line_end property")
			}
		}
	}
	if funcCount != 3 {
		t.Errorf("expected 3 FUNCTION nodes, got %d", funcCount)
	}

	// Check for method fqn
	hasMethodFqn := false
	for _, node := range nodes {
		if node.Type == NodeTypeFunction {
			if fqn, ok := node.Properties["fqn"].(string); ok {
				if strings.Contains(fqn, "Calculator.Multiply") {
					hasMethodFqn = true
				}
			}
		}
	}
	if !hasMethodFqn {
		t.Error("expected method with receiver in fqn (Calculator.Multiply)")
	}

	// Check IMPORTS edges
	if len(edges) == 0 {
		t.Fatal("expected at least one import edge")
	}

	// Should have 2 imports: fmt and strings
	if len(edges) != 2 {
		t.Errorf("expected 2 import edges, got %d", len(edges))
	}

	for _, edge := range edges {
		if edge.Type != EdgeTypeImports {
			t.Errorf("expected IMPORTS edge, got %s", edge.Type)
		}
	}
}

func TestExtractFromDirectory(t *testing.T) {
	// Create temporary directory structure
	tmpDir := t.TempDir()

	// Create test files
	file1 := filepath.Join(tmpDir, "file1.go")
	file2 := filepath.Join(tmpDir, "file2.go")

	code1 := `package main

func Main() {}
`

	code2 := `package utils

func Helper() {}
`

	err := os.WriteFile(file1, []byte(code1), 0644)
	if err != nil {
		t.Fatalf("failed to create file1: %v", err)
	}

	err = os.WriteFile(file2, []byte(code2), 0644)
	if err != nil {
		t.Fatalf("failed to create file2: %v", err)
	}

	// Create vendor directory (should be excluded)
	vendorDir := filepath.Join(tmpDir, "vendor")
	os.Mkdir(vendorDir, 0755)
	vendorFile := filepath.Join(vendorDir, "excluded.go")
	os.WriteFile(vendorFile, []byte(`package vendor

func Excluded() {}`), 0644)

	// Create extractor
	extractor := NewExtractor(tmpDir)

	// Extract from directory
	kg, err := extractor.ExtractFromDirectory(tmpDir, []string{"vendor"})
	if err != nil {
		t.Fatalf("failed to extract from directory: %v", err)
	}

	// Should have nodes from file1 and file2, but not vendor
	// Each file: FILE + MODULE + 1 FUNCTION = 3 nodes per file = 6 total
	if len(kg.Nodes) != 6 {
		t.Errorf("expected 6 nodes (2 files * 3 nodes), got %d", len(kg.Nodes))
		for i, node := range kg.Nodes {
			t.Logf("Node %d: %s (%s)", i, node.ID, node.Type)
		}
	}

	// Verify vendor file was excluded
	for _, node := range kg.Nodes {
		if strings.Contains(node.ID, "vendor") || strings.Contains(node.ID, "Excluded") {
			t.Error("vendor directory should have been excluded")
		}
	}

	// Verify KG is valid (after we clean up orphan import edges)
	// Note: Import edges might reference external modules, so skip full validation
	if len(kg.Nodes) == 0 {
		t.Error("expected some nodes in KG")
	}
}

func TestComputeFileHash(t *testing.T) {
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "hash_test.go")

	content := []byte("package test\n")
	err := os.WriteFile(testFile, content, 0644)
	if err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	hash, size, err := computeFileHash(testFile)
	if err != nil {
		t.Fatalf("failed to compute hash: %v", err)
	}

	if hash == "" {
		t.Error("expected non-empty hash")
	}

	if size != int64(len(content)) {
		t.Errorf("expected size %d, got %d", len(content), size)
	}

	// Verify hash is deterministic
	hash2, _, err := computeFileHash(testFile)
	if err != nil {
		t.Fatalf("failed to compute hash second time: %v", err)
	}

	if hash != hash2 {
		t.Error("hash should be deterministic")
	}
}
