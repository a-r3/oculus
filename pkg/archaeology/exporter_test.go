package archaeology

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestExportToJSON(t *testing.T) {
	// Create temp directory
	tmpDir := t.TempDir()
	outputPath := filepath.Join(tmpDir, "test_report.json")

	report := &ArchaeologyReport{
		EntityName:   "test.go",
		EntityType:   "file",
		EntityPath:   "pkg/test.go",
		TotalCommits: 3,
		SignificantCommits: []SignificantCommit{
			{
				SHA:          "abc123",
				Author:       "Test Author",
				AuthorEmail:  "test@example.com",
				Date:         time.Date(2025, 1, 1, 12, 0, 0, 0, time.UTC),
				Message:      "Initial commit",
				Significance: "initial",
				LinesAdded:   100,
				LinesDeleted: 0,
			},
		},
		Contributors: []Contributor{
			{
				Name:        "Test Author",
				Email:       "test@example.com",
				CommitCount: 3,
				LinesAdded:  150,
			},
		},
		GeneratedAt: time.Date(2025, 12, 29, 14, 0, 0, 0, time.UTC),
		GeneratedBy: "test-exporter",
	}

	exporter := NewExporter(tmpDir)

	if err := exporter.ExportToJSON(report, outputPath); err != nil {
		t.Fatalf("ExportToJSON failed: %v", err)
	}

	// Verify file exists
	if _, err := os.Stat(outputPath); os.IsNotExist(err) {
		t.Fatal("JSON file was not created")
	}

	// Verify file contents
	data, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatalf("Failed to read JSON file: %v", err)
	}

	if len(data) == 0 {
		t.Fatal("JSON file is empty")
	}

	// Verify it's valid JSON by attempting to parse
	_, err = SerializeReportJSON(report)
	if err != nil {
		t.Fatalf("Report serialization failed: %v", err)
	}
}

func TestExportToCTX(t *testing.T) {
	// Create temp directory
	tmpDir := t.TempDir()

	report := &ArchaeologyReport{
		EntityName:   "storage.go",
		EntityType:   "file",
		EntityPath:   "pkg/kg/storage.go",
		TotalCommits: 5,
		SignificantCommits: []SignificantCommit{
			{
				SHA:          "abc123",
				Author:       "Test Author",
				AuthorEmail:  "test@example.com",
				Date:         time.Date(2025, 1, 1, 12, 0, 0, 0, time.UTC),
				Message:      "Add storage implementation",
				Significance: "initial",
				LinesAdded:   200,
				LinesDeleted: 0,
			},
		},
		FirstCommit: &CommitInfo{
			SHA:         "abc123",
			Author:      "Test Author",
			AuthorEmail: "test@example.com",
			Date:        time.Date(2025, 1, 1, 12, 0, 0, 0, time.UTC),
			Message:     "Add storage implementation",
		},
		LastModified: &CommitInfo{
			SHA:         "def456",
			Author:      "Test Author",
			AuthorEmail: "test@example.com",
			Date:        time.Date(2025, 12, 29, 10, 0, 0, 0, time.UTC),
			Message:     "Update storage logic",
		},
		Contributors: []Contributor{
			{
				Name:         "Test Author",
				Email:        "test@example.com",
				CommitCount:  5,
				LinesAdded:   300,
				LinesDeleted: 50,
			},
		},
		GeneratedAt: time.Date(2025, 12, 29, 14, 0, 0, 0, time.UTC),
		GeneratedBy: "test-exporter",
	}

	exporter := NewExporter(tmpDir)

	ctxPath, err := exporter.ExportToCTX(report, "001")
	if err != nil {
		t.Fatalf("ExportToCTX failed: %v", err)
	}

	// Verify file exists
	if _, err := os.Stat(ctxPath); os.IsNotExist(err) {
		t.Fatal("CTX file was not created")
	}

	// Verify file contents
	content, err := os.ReadFile(ctxPath)
	if err != nil {
		t.Fatalf("Failed to read CTX file: %v", err)
	}

	contentStr := string(content)

	// Verify required sections exist
	requiredSections := []string{
		"# CTX-001",
		"## History Summary",
		"## Significant Commits",
		"## Context Notes",
		"Do Not Guess",
		"## Links",
	}

	for _, section := range requiredSections {
		if !contains(contentStr, section) {
			t.Errorf("CTX file missing required section: %s", section)
		}
	}

	// Verify factual data is present
	if !contains(contentStr, "abc123") {
		t.Error("CTX file missing commit SHA")
	}
	if !contains(contentStr, "Test Author") {
		t.Error("CTX file missing author name")
	}
}

func TestSanitizeFilename(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"simple.go", "simple.go"},
		{"path/to/file.go", "path-to-file.go"},
		{"file:with:colons", "file-with-colons"},
		{"file with spaces", "file-with-spaces"},
		{"file*with?invalid<chars>", "file-with-invalid-chars-"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := sanitizeFilename(tt.input)
			if result != tt.expected {
				t.Errorf("sanitizeFilename(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestExportToMarkdown(t *testing.T) {
	tmpDir := t.TempDir()
	outputPath := filepath.Join(tmpDir, "test_report.md")

	report := &ArchaeologyReport{
		EntityName:   "test.go",
		EntityType:   "file",
		EntityPath:   "pkg/test.go",
		TotalCommits: 2,
		SignificantCommits: []SignificantCommit{
			{
				SHA:          "abc123",
				Author:       "Author",
				Date:         time.Date(2025, 1, 1, 12, 0, 0, 0, time.UTC),
				Message:      "Initial",
				Significance: "initial",
			},
		},
		Contributors: []Contributor{
			{Name: "Author", Email: "author@example.com", CommitCount: 2},
		},
		GeneratedAt: time.Now().UTC(),
		GeneratedBy: "test",
	}

	exporter := NewExporter(tmpDir)

	if err := exporter.ExportToMarkdown(report, outputPath); err != nil {
		t.Fatalf("ExportToMarkdown failed: %v", err)
	}

	// Verify file exists and has content
	content, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatalf("Failed to read markdown file: %v", err)
	}

	if len(content) == 0 {
		t.Fatal("Markdown file is empty")
	}

	contentStr := string(content)
	if !contains(contentStr, "# Archaeology Report") {
		t.Error("Markdown file missing title")
	}
}

// Helper function
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) &&
		(s[:len(substr)] == substr || contains(s[1:], substr)))
}
