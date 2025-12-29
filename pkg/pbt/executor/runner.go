package executor

import (
	"fmt"
	"math/rand"
	"os/exec"
	"strings"
	"time"
)

// RunConfig defines configuration for PBT test execution
type RunConfig struct {
	TestPattern string // Go test pattern (e.g., "./pkg/...")
	Seed        int64  // Seed for reproducibility (0 = random)
	MaxCount    int    // Max number of iterations per property
	Timeout     time.Duration
	EvidenceDir string // Directory for evidence bundles
}

// Runner orchestrates PBT test execution
type Runner struct {
	config      RunConfig
	seedManager *SeedManager
	report      *ExecutionReport
}

// New Runner creates a new test runner
func NewRunner(config RunConfig) *Runner {
	seed := config.Seed
	if seed == 0 {
		seed = time.Now().UnixNano()
	}

	return &Runner{
		config:      config,
		seedManager: NewSeedManager(seed),
		report:      NewExecutionReport(),
	}
}

// RunTests executes the PBT test suite
func (r *Runner) RunTests() (*ExecutionReport, error) {
	startTime := time.Now()

	// Build test command
	args := []string{"test", "-v"}

	// Add test pattern
	if r.config.TestPattern != "" {
		args = append(args, r.config.TestPattern)
	}

	// Add timeout if specified
	if r.config.Timeout > 0 {
		args = append(args, fmt.Sprintf("-timeout=%s", r.config.Timeout))
	}

	// Execute tests
	cmd := exec.Command("go", args...)
	output, err := cmd.CombinedOutput()

	// Parse output and create results
	result := r.parseTestOutput(string(output), err)
	result.Seed = r.seedManager.GetSeed()
	result.Duration = time.Since(startTime)

	r.report.AddResult(result)

	return r.report, nil
}

// RunSingleTest runs a specific test with a given seed
func (r *Runner) RunSingleTest(testName string, seed int64) (*TestResult, error) {
	r.seedManager.CurrentSeed = seed

	startTime := time.Now()

	// Run specific test
	cmd := exec.Command("go", "test", "-run", testName, "-v")
	output, err := cmd.CombinedOutput()

	result := r.parseTestOutput(string(output), err)
	result.TestName = testName
	result.Seed = seed
	result.Duration = time.Since(startTime)

	return &result, nil
}

// ReplayFailure replays a test with a specific seed
func (r *Runner) ReplayFailure(testName string, seed int64) (*TestResult, error) {
	// Same as RunSingleTest, but explicitly for replay purposes
	return r.RunSingleTest(testName, seed)
}

// GetSeed returns the current seed
func (r *Runner) GetSeed() int64 {
	return r.seedManager.GetSeed()
}

// SaveSeed saves the current seed for later replay
func (r *Runner) SaveSeed(path string) error {
	return r.seedManager.SaveSeed(path)
}

// parseTestOutput parses Go test output into a TestResult
func (r *Runner) parseTestOutput(output string, cmdErr error) TestResult {
	result := TestResult{
		Iterations: r.config.MaxCount,
	}

	// Determine status from output and error
	if cmdErr != nil {
		if strings.Contains(output, "FAIL") {
			result.Status = "FAIL"
			result.ErrorMessage = extractFailureMessage(output)
		} else {
			result.Status = "ERROR"
			result.ErrorMessage = cmdErr.Error()
		}
	} else {
		result.Status = "PASS"
	}

	return result
}

// extractFailureMessage extracts the failure message from test output
func extractFailureMessage(output string) string {
	lines := strings.Split(output, "\n")
	for _, line := range lines {
		if strings.Contains(line, "Error:") || strings.Contains(line, "FAIL:") {
			return strings.TrimSpace(line)
		}
	}
	return "Test failed (see output for details)"
}

// GenerateSeed generates a new random seed
func GenerateSeed() int64 {
	return rand.New(rand.NewSource(time.Now().UnixNano())).Int63()
}
