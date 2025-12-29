package archaeology

import (
	"testing"
	"time"
)

func TestValidateReport_Success(t *testing.T) {
	report := &ArchaeologyReport{
		EntityName:   "test.go",
		EntityType:   "file",
		EntityPath:   "pkg/test.go",
		TotalCommits: 5,
		SignificantCommits: []SignificantCommit{
			{
				SHA:          "abc123",
				Author:       "Test Author",
				AuthorEmail:  "test@example.com",
				Date:         time.Now().UTC(),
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
				CommitCount: 5,
			},
		},
		GeneratedAt: time.Now().UTC(),
		GeneratedBy: "test",
	}

	if err := ValidateReport(report); err != nil {
		t.Errorf("ValidateReport failed for valid report: %v", err)
	}
}

func TestValidateReport_ZeroDate(t *testing.T) {
	report := &ArchaeologyReport{
		EntityName:   "test.go",
		EntityType:   "file",
		EntityPath:   "pkg/test.go",
		TotalCommits: 1,
		SignificantCommits: []SignificantCommit{
			{
				SHA:          "abc123",
				Author:       "Test Author",
				AuthorEmail:  "test@example.com",
				Date:         time.Time{}, // Zero date - should fail
				Message:      "Test commit",
				Significance: "initial",
			},
		},
		Contributors: []Contributor{},
		GeneratedAt:  time.Now().UTC(),
		GeneratedBy:  "test",
	}

	if err := ValidateReport(report); err == nil {
		t.Error("ValidateReport should fail for commit with zero date")
	}
}

func TestValidateReport_ZeroGeneratedAt(t *testing.T) {
	report := &ArchaeologyReport{
		EntityName:         "test.go",
		EntityType:         "file",
		EntityPath:         "pkg/test.go",
		TotalCommits:       0,
		SignificantCommits: []SignificantCommit{},
		Contributors:       []Contributor{},
		GeneratedAt:        time.Time{}, // Zero time - should fail
		GeneratedBy:        "test",
	}

	if err := ValidateReport(report); err == nil {
		t.Error("ValidateReport should fail for report with zero generation time")
	}
}

func TestCalculateChurnScore(t *testing.T) {
	tests := []struct {
		name     string
		report   *ArchaeologyReport
		minScore float64
		maxScore float64
	}{
		{
			name: "zero commits",
			report: &ArchaeologyReport{
				TotalCommits:       0,
				SignificantCommits: []SignificantCommit{},
			},
			minScore: 0.0,
			maxScore: 0.0,
		},
		{
			name: "low churn",
			report: &ArchaeologyReport{
				TotalCommits: 5,
				SignificantCommits: []SignificantCommit{
					{LinesAdded: 10, LinesDeleted: 5},
				},
			},
			minScore: 0.0,
			maxScore: 1.0,
		},
		{
			name: "high churn",
			report: &ArchaeologyReport{
				TotalCommits: 10,
				SignificantCommits: []SignificantCommit{
					{LinesAdded: 1000, LinesDeleted: 500},
					{LinesAdded: 800, LinesDeleted: 400},
				},
			},
			minScore: 0.0,
			maxScore: 1.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			score := CalculateChurnScore(tt.report)
			if score < tt.minScore || score > tt.maxScore {
				t.Errorf("CalculateChurnScore() = %v, want between %v and %v",
					score, tt.minScore, tt.maxScore)
			}
		})
	}
}

func TestFilterSignificantCommits(t *testing.T) {
	analyzer := NewAnalyzer(nil, DefaultOptions())

	commits := []CommitInfo{
		{
			SHA:         "abc123",
			Author:      "Author 1",
			AuthorEmail: "author1@example.com",
			Date:        time.Now().UTC(),
			Message:     "Initial commit",
		},
		{
			SHA:         "def456",
			Author:      "Author 2",
			AuthorEmail: "author2@example.com",
			Date:        time.Now().UTC(),
			Message:     "Refactor core logic",
		},
		{
			SHA:         "ghi789",
			Author:      "Author 3",
			AuthorEmail: "author3@example.com",
			Date:        time.Now().UTC(),
			Message:     "Fix bug in parser",
		},
	}

	stats := map[string]*CommitStats{
		"abc123": {SHA: "abc123", LinesAdded: 100, LinesDeleted: 0},
		"def456": {SHA: "def456", LinesAdded: 50, LinesDeleted: 30},
		"ghi789": {SHA: "ghi789", LinesAdded: 5, LinesDeleted: 3},
	}

	significant := analyzer.filterSignificantCommits(commits, stats)

	// Should identify commits based on keywords and LOC
	if len(significant) == 0 {
		t.Error("filterSignificantCommits returned no significant commits")
	}

	// Check that significance is classified
	hasInitial := false
	hasRefactor := false
	hasBugFix := false

	for _, commit := range significant {
		switch commit.Significance {
		case "initial":
			hasInitial = true
		case "major-refactor":
			hasRefactor = true
		case "bug-fix":
			hasBugFix = true
		}
	}

	if !hasInitial {
		t.Error("Expected to find 'initial' significance")
	}
	if !hasRefactor {
		t.Error("Expected to find 'major-refactor' significance")
	}
	if !hasBugFix {
		t.Error("Expected to find 'bug-fix' significance")
	}
}

func TestCalculateContributors(t *testing.T) {
	analyzer := NewAnalyzer(nil, DefaultOptions())

	commits := []CommitInfo{
		{
			SHA:         "abc123",
			Author:      "Author 1",
			AuthorEmail: "author1@example.com",
			Date:        time.Now().UTC(),
			Message:     "First commit",
		},
		{
			SHA:         "def456",
			Author:      "Author 1",
			AuthorEmail: "author1@example.com",
			Date:        time.Now().UTC(),
			Message:     "Second commit",
		},
		{
			SHA:         "ghi789",
			Author:      "Author 2",
			AuthorEmail: "author2@example.com",
			Date:        time.Now().UTC(),
			Message:     "Third commit",
		},
	}

	stats := map[string]*CommitStats{
		"abc123": {SHA: "abc123", LinesAdded: 100, LinesDeleted: 0},
		"def456": {SHA: "def456", LinesAdded: 50, LinesDeleted: 10},
		"ghi789": {SHA: "ghi789", LinesAdded: 30, LinesDeleted: 5},
	}

	contributors := analyzer.calculateContributors(commits, stats)

	if len(contributors) != 2 {
		t.Errorf("Expected 2 contributors, got %d", len(contributors))
	}

	// Verify Author 1 (most commits) is first
	if contributors[0].Email != "author1@example.com" {
		t.Error("Expected Author 1 to be first (sorted by commit count)")
	}

	if contributors[0].CommitCount != 2 {
		t.Errorf("Expected Author 1 to have 2 commits, got %d", contributors[0].CommitCount)
	}

	if contributors[0].LinesAdded != 150 {
		t.Errorf("Expected Author 1 to have 150 lines added, got %d", contributors[0].LinesAdded)
	}
}

func TestDefaultOptions(t *testing.T) {
	opts := DefaultOptions()

	if opts.MaxCommits != 1000 {
		t.Errorf("Expected MaxCommits=1000, got %d", opts.MaxCommits)
	}

	if opts.SignificanceThreshold != 0.10 {
		t.Errorf("Expected SignificanceThreshold=0.10, got %f", opts.SignificanceThreshold)
	}

	if opts.IncludeTests != false {
		t.Error("Expected IncludeTests=false")
	}
}
