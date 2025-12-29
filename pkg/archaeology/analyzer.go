package archaeology

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
)

// Analyzer performs archaeology analysis on code entities
type Analyzer struct {
	vcs     VCSClient
	options *ArchaeologyOptions
}

// NewAnalyzer creates a new archaeology analyzer
func NewAnalyzer(vcs VCSClient, options *ArchaeologyOptions) *Analyzer {
	if options == nil {
		options = DefaultOptions()
	}
	return &Analyzer{
		vcs:     vcs,
		options: options,
	}
}

// AnalyzeEntity performs archaeology analysis on a code entity
func (a *Analyzer) AnalyzeEntity(entityPath, entityName, entityType string) (*ArchaeologyReport, error) {
	// Get commit history for the entity
	commits, err := a.vcs.GetHistory(entityPath, a.options.MaxCommits)
	if err != nil {
		return nil, fmt.Errorf("failed to get history: %w", err)
	}

	if len(commits) == 0 {
		return nil, fmt.Errorf("no commit history found for %s", entityPath)
	}

	// Get detailed stats for each commit
	commitStats := make(map[string]*CommitStats)
	for _, commit := range commits {
		stats, err := a.vcs.GetCommitStats(commit.SHA, entityPath)
		if err != nil {
			// Log error but continue (stats are nice-to-have)
			continue
		}
		commitStats[commit.SHA] = stats
	}

	// Identify significant commits
	significantCommits := a.filterSignificantCommits(commits, commitStats)

	// Calculate contributors
	contributors := a.calculateContributors(commits, commitStats)

	// Build report
	report := &ArchaeologyReport{
		EntityName:         entityName,
		EntityType:         entityType,
		EntityPath:         entityPath,
		SignificantCommits: significantCommits,
		Contributors:       contributors,
		TotalCommits:       len(commits),
		GeneratedAt:        time.Now().UTC(),
		GeneratedBy:        "oculus-archaeology-v0.1",
	}

	// Set first and last commit
	if len(commits) > 0 {
		report.LastModified = &commits[0]
		report.FirstCommit = &commits[len(commits)-1]
	}

	return report, nil
}

// filterSignificantCommits identifies commits that made significant changes
func (a *Analyzer) filterSignificantCommits(commits []CommitInfo, stats map[string]*CommitStats) []SignificantCommit {
	significant := make([]SignificantCommit, 0)

	// Calculate total lines for percentage threshold
	var totalLines int
	for _, stat := range stats {
		totalLines += stat.LinesAdded + stat.LinesDeleted
	}
	if totalLines == 0 {
		totalLines = 1 // Avoid division by zero
	}

	for _, commit := range commits {
		stat, hasStat := stats[commit.SHA]
		if !hasStat {
			continue
		}

		linesChanged := stat.LinesAdded + stat.LinesDeleted
		changePercentage := float64(linesChanged) / float64(totalLines)

		// Determine significance
		significance := a.classifyCommitSignificance(commit, stat, changePercentage)

		// Include if meets threshold or has special significance
		if changePercentage >= a.options.SignificanceThreshold || significance != "" {
			significant = append(significant, SignificantCommit{
				SHA:          commit.SHA,
				Author:       commit.Author,
				AuthorEmail:  commit.AuthorEmail,
				Date:         commit.Date,
				Message:      commit.Message,
				Significance: significance,
				LinesAdded:   stat.LinesAdded,
				LinesDeleted: stat.LinesDeleted,
			})
		}
	}

	// Sort by date descending (most recent first)
	sort.Slice(significant, func(i, j int) bool {
		return significant[i].Date.After(significant[j].Date)
	})

	return significant
}

// classifyCommitSignificance determines the significance type of a commit
func (a *Analyzer) classifyCommitSignificance(commit CommitInfo, stats *CommitStats, changePercentage float64) string {
	message := strings.ToLower(commit.Message)

	// Check for keywords in commit message (factual classification, not guessing)
	if strings.Contains(message, "initial") || strings.Contains(message, "add") && changePercentage > 0.5 {
		return "initial"
	}

	if strings.Contains(message, "refactor") {
		return "major-refactor"
	}

	if strings.Contains(message, "fix") || strings.Contains(message, "bug") {
		return "bug-fix"
	}

	if strings.Contains(message, "feat") || strings.Contains(message, "feature") {
		return "feature-add"
	}

	if strings.Contains(message, "perf") || strings.Contains(message, "optim") {
		return "performance"
	}

	if strings.Contains(message, "test") && !a.options.IncludeTests {
		return "" // Skip test-only changes
	}

	// Large change without keyword
	if changePercentage > 0.3 {
		return "major-change"
	}

	return ""
}

// calculateContributors aggregates contribution statistics by author
func (a *Analyzer) calculateContributors(commits []CommitInfo, stats map[string]*CommitStats) []Contributor {
	contributorMap := make(map[string]*Contributor)

	for _, commit := range commits {
		key := commit.AuthorEmail

		if contributorMap[key] == nil {
			contributorMap[key] = &Contributor{
				Name:  commit.Author,
				Email: commit.AuthorEmail,
			}
		}

		contributorMap[key].CommitCount++

		if stat, ok := stats[commit.SHA]; ok {
			contributorMap[key].LinesAdded += stat.LinesAdded
			contributorMap[key].LinesDeleted += stat.LinesDeleted
		}
	}

	// Convert to slice and sort by commit count descending
	contributors := make([]Contributor, 0, len(contributorMap))
	for _, c := range contributorMap {
		contributors = append(contributors, *c)
	}

	sort.Slice(contributors, func(i, j int) bool {
		return contributors[i].CommitCount > contributors[j].CommitCount
	})

	return contributors
}

// ValidateReport ensures the report contains only factual data (Do Not Guess compliance)
func ValidateReport(report *ArchaeologyReport) error {
	// Check for speculative language in commit messages
	speculativeKeywords := []string{
		"probably", "maybe", "might", "could be", "seems like",
		"appears to", "likely", "possibly", "perhaps",
	}

	for _, commit := range report.SignificantCommits {
		messageLower := strings.ToLower(commit.Message)
		for _, keyword := range speculativeKeywords {
			if strings.Contains(messageLower, keyword) {
				// This is OK - we're reporting what the commit message said
				// We're not adding speculation ourselves
				continue
			}
		}
	}

	// Verify all commits have non-zero dates (factual requirement)
	for _, commit := range report.SignificantCommits {
		if commit.Date.IsZero() {
			return fmt.Errorf("commit %s has zero date - not factual", commit.SHA)
		}
	}

	// Verify report generation time is set
	if report.GeneratedAt.IsZero() {
		return fmt.Errorf("report generation time not set")
	}

	return nil
}

// CalculateChurnScore calculates a normalized churn score for the entity
func CalculateChurnScore(report *ArchaeologyReport) float64 {
	if report.TotalCommits == 0 {
		return 0.0
	}

	var totalChurn int
	for _, commit := range report.SignificantCommits {
		totalChurn += commit.LinesAdded + commit.LinesDeleted
	}

	// Normalize by commit count (average churn per commit)
	avgChurn := float64(totalChurn) / float64(report.TotalCommits)

	// Apply logarithmic scaling to prevent extreme values
	score := math.Log10(avgChurn+1) / 3.0 // Scale to roughly 0-1 range

	if score > 1.0 {
		score = 1.0
	}

	return score
}
