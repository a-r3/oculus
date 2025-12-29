package archaeology

import (
	"time"
)

// ArchaeologyReport represents the historical analysis of a code entity
type ArchaeologyReport struct {
	EntityName         string              `json:"entity_name"`
	EntityType         string              `json:"entity_type"` // function, class, module, file
	EntityPath         string              `json:"entity_path"`
	SignificantCommits []SignificantCommit `json:"significant_commits"`
	FirstCommit        *CommitInfo         `json:"first_commit,omitempty"`
	LastModified       *CommitInfo         `json:"last_modified,omitempty"`
	Contributors       []Contributor       `json:"contributors"`
	TotalCommits       int                 `json:"total_commits"`
	GeneratedAt        time.Time           `json:"generated_at"`
	GeneratedBy        string              `json:"generated_by"` // tool version
}

// SignificantCommit represents a commit that made significant changes to the entity
type SignificantCommit struct {
	SHA          string    `json:"sha"`
	Author       string    `json:"author"`
	AuthorEmail  string    `json:"author_email"`
	Date         time.Time `json:"date"`
	Message      string    `json:"message"`
	Significance string    `json:"significance"` // initial, major-refactor, bug-fix, feature-add, etc.
	LinesAdded   int       `json:"lines_added"`
	LinesDeleted int       `json:"lines_deleted"`
}

// CommitInfo represents basic commit metadata
type CommitInfo struct {
	SHA         string    `json:"sha"`
	Author      string    `json:"author"`
	AuthorEmail string    `json:"author_email"`
	Date        time.Time `json:"date"`
	Message     string    `json:"message"`
}

// Contributor represents a person who contributed to the entity
type Contributor struct {
	Name         string `json:"name"`
	Email        string `json:"email"`
	CommitCount  int    `json:"commit_count"`
	LinesAdded   int    `json:"lines_added"`
	LinesDeleted int    `json:"lines_deleted"`
}

// ArchaeologyOptions configures archaeology analysis
type ArchaeologyOptions struct {
	// MaxCommits limits the number of commits to analyze (0 = unlimited)
	MaxCommits int
	// SignificanceThreshold defines minimum LOC change % to be considered significant
	SignificanceThreshold float64
	// IncludeTests includes test file changes in analysis
	IncludeTests bool
}

// DefaultOptions returns sensible defaults for archaeology analysis
func DefaultOptions() *ArchaeologyOptions {
	return &ArchaeologyOptions{
		MaxCommits:            1000,
		SignificanceThreshold: 0.10, // 10% change
		IncludeTests:          false,
	}
}
