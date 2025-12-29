package cli

import (
	"fmt"
	"time"

	"github.com/oculus-project/oculus/pkg/pbt/executor"
	"github.com/urfave/cli/v2"
)

// RunCommand executes PBT suite
var RunCommand = &cli.Command{
	Name:  "run",
	Usage: "Execute property-based test suite",
	Flags: []cli.Flag{
		&cli.StringFlag{
			Name:    "pattern",
			Aliases: []string{"p"},
			Usage:   "Test pattern (e.g., ./pkg/...)",
			Value:   "./...",
		},
		&cli.Int64Flag{
			Name:    "seed",
			Aliases: []string{"s"},
			Usage:   "Seed for reproducibility (0 = random)",
			Value:   0,
		},
		&cli.IntFlag{
			Name:  "max-count",
			Usage: "Max iterations per property",
			Value: 100,
		},
		&cli.StringFlag{
			Name:  "evidence-dir",
			Usage: "Evidence output directory",
			Value: "./evidence",
		},
		&cli.DurationFlag{
			Name:  "timeout",
			Usage: "Test timeout duration",
			Value: 10 * time.Minute,
		},
	},
	Action: runAction,
}

func runAction(c *cli.Context) error {
	config := executor.RunConfig{
		TestPattern: c.String("pattern"),
		Seed:        c.Int64("seed"),
		MaxCount:    c.Int("max-count"),
		EvidenceDir: c.String("evidence-dir"),
		Timeout:     c.Duration("timeout"),
	}

	fmt.Println("Running PBT suite...")
	fmt.Printf("  Pattern: %s\n", config.TestPattern)
	if config.Seed != 0 {
		fmt.Printf("  Seed: %d (reproducible)\n", config.Seed)
	} else {
		fmt.Println("  Seed: random")
	}
	fmt.Printf("  Max iterations: %d\n", config.MaxCount)
	fmt.Println()

	// Create runner and execute tests
	runner := executor.NewRunner(config)
	report, err := runner.RunTests()
	if err != nil {
		return fmt.Errorf("running tests: %w", err)
	}

	// Generate evidence bundle
	evidencePath := fmt.Sprintf("%s/pbt-run-%s", config.EvidenceDir, report.RunID)
	if err := executor.GenerateEvidence(report, evidencePath); err != nil {
		return fmt.Errorf("generating evidence: %w", err)
	}

	// Save seed for replay
	seedPath := fmt.Sprintf("%s/seed.json", evidencePath)
	if err := runner.SaveSeed(seedPath); err != nil {
		fmt.Printf("Warning: failed to save seed: %v\n", err)
	}

	// Print results
	printReport(report, runner.GetSeed(), evidencePath)

	// Exit with failure if tests failed
	if report.Failed > 0 || report.Errored > 0 {
		return cli.Exit("Tests failed", 1)
	}

	return nil
}

func printReport(report *executor.ExecutionReport, seed int64, evidencePath string) {
	fmt.Println("Results:")
	for _, result := range report.Results {
		status := "✓"
		if result.Status == "FAIL" {
			status = "✗"
		} else if result.Status == "ERROR" {
			status = "!"
		}

		fmt.Printf("  %s %s (%d iterations, %.2fs)\n",
			status,
			result.TestName,
			result.Iterations,
			result.Duration.Seconds())

		if result.Status != "PASS" && result.ErrorMessage != "" {
			fmt.Printf("    Error: %s\n", result.ErrorMessage)
		}
	}

	fmt.Println()
	fmt.Printf("Summary: %d passed, %d failed, %d errors\n",
		report.Passed, report.Failed, report.Errored)
	fmt.Printf("Seed: %d\n", seed)
	fmt.Printf("Evidence: %s\n", evidencePath)

	if report.Failed > 0 || report.Errored > 0 {
		fmt.Println()
		fmt.Println("To replay failures:")
		fmt.Printf("  oculus pbt run --seed %d --pattern <test_name>\n", seed)
	}
}
