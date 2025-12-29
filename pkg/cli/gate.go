package cli

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/oculus-project/oculus/pkg/policy"
	"github.com/oculus-project/oculus/pkg/report"
	"github.com/urfave/cli/v2"
)

func gateCommand() *cli.Command {
	return &cli.Command{
		Name:  "gate",
		Usage: "Evaluate policy gates and generate reports",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    "policy",
				Aliases: []string{"p"},
				Usage:   "Path to policy profile YAML",
				Value:   "policy/oculus-policy.yaml",
			},
			&cli.StringFlag{
				Name:    "mode",
				Aliases: []string{"m"},
				Usage:   "Validation mode to run",
				Value:   "standard",
			},
			&cli.StringFlag{
				Name:    "json-out",
				Aliases: []string{"j"},
				Usage:   "Path to write JSON report (optional)",
			},
			&cli.BoolFlag{
				Name:    "summary",
				Aliases: []string{"s"},
				Usage:   "Show markdown summary",
				Value:   true,
			},
		},
		Action: func(c *cli.Context) error {
			policyPath := c.String("policy")
			mode := c.String("mode")
			jsonOut := c.String("json-out")
			showSummary := c.Bool("summary")

			cwd, err := os.Getwd()
			if err != nil {
				return fmt.Errorf("failed to get current working directory: %w", err)
			}

			// Load Profile
			// If path is relative, make it absolute relative to cwd
			absPolicyPath := policyPath
			if !filepath.IsAbs(policyPath) {
				absPolicyPath = filepath.Join(cwd, policyPath)
			}

			profile, err := policy.LoadProfile(absPolicyPath)
			if err != nil {
				return fmt.Errorf("failed to load policy profile from %s: %w", absPolicyPath, err)
			}

			// Initialize Evaluator
			ctx := policy.EvaluationContext{
				RepoRoot: cwd,
				SotPath:  "", // Optional, can be derived or passed if needed
				Phase:    profile.PhaseID,
				Env:      getEnvMap(),
			}
			evaluator := policy.NewEvaluator(ctx)

			// Evaluate
			result, err := evaluator.Evaluate(profile, mode)
			if err != nil {
				return fmt.Errorf("evaluation failed: %w", err)
			}

			// Generate Report
			rpt, err := report.GenerateReport(result)
			if err != nil {
				return fmt.Errorf("report generation failed: %w", err)
			}

			// Output JSON
			if jsonOut != "" {
				if err := rpt.WriteJSONFile(jsonOut); err != nil {
					return fmt.Errorf("failed to write JSON report: %w", err)
				}
				fmt.Printf("✓ JSON report written to: %s\n", jsonOut)
			}

			// Output Summary
			if showSummary {
				fmt.Println(rpt.ToMarkdown())
			}

			// Exit with error if blocked or critical violations
			if rpt.Summary.Verdict == policy.VerdictBlocked || rpt.Summary.Verdict == policy.VerdictCriticalViolations {
				return cli.Exit("Gate check FAILED", 1)
			}

			return nil
		},
	}
}

func getEnvMap() map[string]string {
	env := make(map[string]string)
	for _, e := range os.Environ() {
		// basic splitting, simplistic but sufficient for now
		// strictly could use strings.Cut like functionality
		// but simple implementation is fine
		var key, val string
		for i := 0; i < len(e); i++ {
			if e[i] == '=' {
				key = e[:i]
				val = e[i+1:]
				break
			}
		}
		if key != "" {
			env[key] = val
		}
	}
	return env
}
