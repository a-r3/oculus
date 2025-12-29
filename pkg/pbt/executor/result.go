package executor

import (
	"time"
)

// TestResult represents the result of a single property test execution
type TestResult struct {
	TestName     string        `json:"test_name"`
	Status       string        `json:"status"` // "PASS", "FAIL", "ERROR"
	Seed         int64         `json:"seed"`
	Iterations   int           `json:"iterations"`
	FailureInput interface{}   `json:"failure_input,omitempty"`
	ShrunkInput  interface{}   `json:"shrunk_input,omitempty"`
	ErrorMessage string        `json:"error_message,omitempty"`
	Duration     time.Duration `json:"duration"`
}

// ExecutionReport contains the overall results of a PBT test run
type ExecutionReport struct {
	RunID      string       `json:"run_id"`
	Timestamp  time.Time    `json:"timestamp"`
	Results    []TestResult `json:"results"`
	TotalTests int          `json:"total_tests"`
	Passed     int          `json:"passed"`
	Failed     int          `json:"failed"`
	Errored    int          `json:"errored"`
	Evidence   string       `json:"evidence_path"` // Path to evidence bundle
}

// NewExecutionReport creates a new execution report with a generated run ID
func NewExecutionReport() *ExecutionReport {
	return &ExecutionReport{
		RunID:     generateRunID(),
		Timestamp: time.Now().UTC(),
		Results:   make([]TestResult, 0),
	}
}

// AddResult adds a test result to the report and updates counters
func (r *ExecutionReport) AddResult(result TestResult) {
	r.Results = append(r.Results, result)
	r.TotalTests++

	switch result.Status {
	case "PASS":
		r.Passed++
	case "FAIL":
		r.Failed++
	case "ERROR":
		r.Errored++
	}
}

// generateRunID creates a unique run ID based on timestamp
func generateRunID() string {
	return time.Now().UTC().Format("20060102-150405-000")
}
