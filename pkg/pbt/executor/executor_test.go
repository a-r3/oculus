package executor

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestSeedManager(t *testing.T) {
	seed := int64(12345)
	sm := NewSeedManager(seed)

	if sm.GetSeed() != seed {
		t.Errorf("Expected seed %d, got %d", seed, sm.GetSeed())
	}

	// Test save/load
	tmpDir := t.TempDir()
	seedPath := filepath.Join(tmpDir, "seed.json")

	if err := sm.SaveSeed(seedPath); err != nil {
		t.Fatalf("SaveSeed failed: %v", err)
	}

	sm2 := NewSeedManager(0)
	if err := sm2.LoadSeed(seedPath); err != nil {
		t.Fatalf("LoadSeed failed: %v", err)
	}

	if sm2.GetSeed() != seed {
		t.Errorf("Expected loaded seed %d, got %d", seed, sm2.GetSeed())
	}
}

func TestExecutionReport(t *testing.T) {
	report := NewExecutionReport()

	if report.RunID == "" {
		t.Error("Expected non-empty RunID")
	}

	if report.TotalTests != 0 {
		t.Errorf("Expected TotalTests 0, got %d", report.TotalTests)
	}

	// Add passing result
	report.AddResult(TestResult{
		TestName: "TestExample",
		Status:   "PASS",
		Seed:     12345,
		Duration: time.Second,
	})

	if report.TotalTests != 1 {
		t.Errorf("Expected TotalTests 1, got %d", report.TotalTests)
	}

	if report.Passed != 1 {
		t.Errorf("Expected Passed 1, got %d", report.Passed)
	}

	// Add failing result
	report.AddResult(TestResult{
		TestName:     "TestFailing",
		Status:       "FAIL",
		Seed:         67890,
		ErrorMessage: "Test failed",
		Duration:     time.Second * 2,
	})

	if report.Failed != 1 {
		t.Errorf("Expected Failed 1, got %d", report.Failed)
	}
}

func TestRunnerCreation(t *testing.T) {
	config := RunConfig{
		TestPattern: "./...",
		Seed:        42,
		MaxCount:    100,
	}

	runner := NewRunner(config)

	if runner == nil {
		t.Fatal("Expected non-nil runner")
	}

	if runner.GetSeed() != 42 {
		t.Errorf("Expected seed 42, got %d", runner.GetSeed())
	}
}

func TestEvidenceGeneration(t *testing.T) {
	report := NewExecutionReport()
	report.AddResult(TestResult{
		TestName: "TestExample",
		Status:   "PASS",
		Seed:     12345,
		Duration: time.Second,
	})

	tmpDir := t.TempDir()
	evidenceDir := filepath.Join(tmpDir, "evidence")

	if err := GenerateEvidence(report, evidenceDir); err != nil {
		t.Fatalf("GenerateEvidence failed: %v", err)
	}

	// Verify files exist
	manifestPath := filepath.Join(evidenceDir, "MANIFEST.json")
	if _, err := os.Stat(manifestPath); os.IsNotExist(err) {
		t.Error("MANIFEST.json not created")
	}

	reportPath := filepath.Join(evidenceDir, "execution_report.json")
	if _, err := os.Stat(reportPath); os.IsNotExist(err) {
		t.Error("execution_report.json not created")
	}

	checksumsPath := filepath.Join(evidenceDir, "CHECKSUMS.txt")
	if _, err := os.Stat(checksumsPath); os.IsNotExist(err) {
		t.Error("CHECKSUMS.txt not created")
	}

	// Verify evidence path updated
	if report.Evidence != evidenceDir {
		t.Errorf("Expected evidence path %s, got %s", evidenceDir, report.Evidence)
	}
}

func TestSeedReproducibility(t *testing.T) {
	seed := int64(99999)

	config1 := RunConfig{Seed: seed, MaxCount: 10}
	runner1 := NewRunner(config1)

	config2 := RunConfig{Seed: seed, MaxCount: 10}
	runner2 := NewRunner(config2)

	if runner1.GetSeed() != runner2.GetSeed() {
		t.Error("Same seed should produce same runner seed")
	}
}
