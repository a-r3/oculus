package archaeology

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// VCSClient abstracts version control system operations
type VCSClient interface {
	// GetHistory returns commit history for a given path
	GetHistory(path string, maxCommits int) ([]CommitInfo, error)
	// GetFileBlame returns line-by-line commit info for a file
	GetFileBlame(path string) (map[int]*CommitInfo, error)
	// GetCommitStats returns detailed stats for a commit affecting a path
	GetCommitStats(sha, path string) (*CommitStats, error)
}

// CommitStats represents statistics for a single commit
type CommitStats struct {
	SHA          string
	LinesAdded   int
	LinesDeleted int
	FilesChanged int
}

// GitClient implements VCSClient for Git repositories
type GitClient struct {
	repoPath string
}

// NewGitClient creates a new Git VCS client
func NewGitClient(repoPath string) (*GitClient, error) {
	// Verify git is available
	if _, err := exec.LookPath("git"); err != nil {
		return nil, fmt.Errorf("git not found in PATH: %w", err)
	}

	// Verify repoPath is a git repository
	cmd := exec.Command("git", "rev-parse", "--git-dir")
	cmd.Dir = repoPath
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("not a git repository: %s", repoPath)
	}

	return &GitClient{repoPath: repoPath}, nil
}

// GetHistory returns commit history for the given path
func (g *GitClient) GetHistory(path string, maxCommits int) ([]CommitInfo, error) {
	// Build git log command
	args := []string{
		"log",
		"--follow",                   // Follow file renames
		"--format=%H|%an|%ae|%at|%s", // SHA|Author|Email|Timestamp|Subject
	}

	if maxCommits > 0 {
		args = append(args, fmt.Sprintf("-n%d", maxCommits))
	}

	args = append(args, "--", path)

	cmd := exec.Command("git", args...)
	cmd.Dir = g.repoPath

	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git log failed: %w", err)
	}

	return parseGitLog(string(output))
}

// GetFileBlame returns line-by-line blame information
func (g *GitClient) GetFileBlame(path string) (map[int]*CommitInfo, error) {
	cmd := exec.Command("git", "blame", "--porcelain", "--", path)
	cmd.Dir = g.repoPath

	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git blame failed: %w", err)
	}

	return parseGitBlame(string(output))
}

// GetCommitStats returns statistics for a specific commit
func (g *GitClient) GetCommitStats(sha, path string) (*CommitStats, error) {
	cmd := exec.Command("git", "show", "--numstat", "--format=", sha, "--", path)
	cmd.Dir = g.repoPath

	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git show failed: %w", err)
	}

	return parseGitNumstat(sha, string(output))
}

// parseGitLog parses git log output into CommitInfo structs
func parseGitLog(output string) ([]CommitInfo, error) {
	lines := strings.Split(strings.TrimSpace(output), "\n")
	commits := make([]CommitInfo, 0, len(lines))

	for _, line := range lines {
		if line == "" {
			continue
		}

		parts := strings.SplitN(line, "|", 5)
		if len(parts) != 5 {
			continue
		}

		timestamp, err := strconv.ParseInt(parts[3], 10, 64)
		if err != nil {
			continue
		}

		commits = append(commits, CommitInfo{
			SHA:         parts[0],
			Author:      parts[1],
			AuthorEmail: parts[2],
			Date:        time.Unix(timestamp, 0).UTC(),
			Message:     parts[4],
		})
	}

	return commits, nil
}

// parseGitBlame parses git blame porcelain output
func parseGitBlame(output string) (map[int]*CommitInfo, error) {
	blame := make(map[int]*CommitInfo)
	lines := strings.Split(output, "\n")

	var currentSHA string
	var currentLine int
	commitCache := make(map[string]*CommitInfo)

	for _, line := range lines {
		if line == "" {
			continue
		}

		// Parse SHA and line number from commit line
		if !strings.HasPrefix(line, "\t") && len(strings.Fields(line)) >= 3 {
			fields := strings.Fields(line)
			currentSHA = fields[0]
			lineNum, _ := strconv.Atoi(fields[2])
			currentLine = lineNum
		}

		// Extract commit metadata
		if strings.HasPrefix(line, "author ") {
			author := strings.TrimPrefix(line, "author ")
			if commitCache[currentSHA] == nil {
				commitCache[currentSHA] = &CommitInfo{SHA: currentSHA}
			}
			commitCache[currentSHA].Author = author
		}

		if strings.HasPrefix(line, "author-mail ") {
			email := strings.Trim(strings.TrimPrefix(line, "author-mail "), "<>")
			if commitCache[currentSHA] != nil {
				commitCache[currentSHA].AuthorEmail = email
			}
		}

		if strings.HasPrefix(line, "author-time ") {
			timestampStr := strings.TrimPrefix(line, "author-time ")
			timestamp, _ := strconv.ParseInt(timestampStr, 10, 64)
			if commitCache[currentSHA] != nil {
				commitCache[currentSHA].Date = time.Unix(timestamp, 0).UTC()
			}
		}

		if strings.HasPrefix(line, "summary ") {
			message := strings.TrimPrefix(line, "summary ")
			if commitCache[currentSHA] != nil {
				commitCache[currentSHA].Message = message
			}
		}

		// Assign commit to line
		if currentLine > 0 && commitCache[currentSHA] != nil {
			blame[currentLine] = commitCache[currentSHA]
		}
	}

	return blame, nil
}

// parseGitNumstat parses git show --numstat output
func parseGitNumstat(sha, output string) (*CommitStats, error) {
	stats := &CommitStats{SHA: sha}

	lines := strings.Split(strings.TrimSpace(output), "\n")
	for _, line := range lines {
		if line == "" {
			continue
		}

		fields := strings.Fields(line)
		if len(fields) < 3 {
			continue
		}

		added, _ := strconv.Atoi(fields[0])
		deleted, _ := strconv.Atoi(fields[1])

		stats.LinesAdded += added
		stats.LinesDeleted += deleted
		stats.FilesChanged++
	}

	return stats, nil
}

// resolveAbsolutePath converts a relative path to absolute within the repo
func (g *GitClient) resolveAbsolutePath(path string) string {
	if filepath.IsAbs(path) {
		return path
	}
	return filepath.Join(g.repoPath, path)
}
