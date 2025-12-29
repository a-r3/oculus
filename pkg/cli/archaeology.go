package cli

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/oculus-project/oculus/pkg/archaeology"
	"github.com/urfave/cli/v2"
)

// archaeology command provides software archaeology capabilities
func archeologyCommand() *cli.Command {
	return &cli.Command{
		Name:      "archaeology",
		Usage:     "Analyze code history and generate archaeology reports",
		ArgsUsage: "<entity-path>",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:     "entity",
				Aliases:  []string{"e"},
				Usage:    "Entity path to analyze (file or symbol)",
				Required: true,
			},
			&cli.StringFlag{
				Name:    "type",
				Aliases: []string{"t"},
				Usage:   "Entity type: file, function, class, module",
				Value:   "file",
			},
			&cli.StringFlag{
				Name:  "repo",
				Usage: "Repository root path",
				Value: ".",
			},
			&cli.StringFlag{
				Name:    "output",
				Aliases: []string{"o"},
				Usage:   "Output format: json, markdown, ctx",
				Value:   "json",
			},
			&cli.StringFlag{
				Name:  "output-path",
				Usage: "Output file path (default: stdout for json/md)",
			},
			&cli.BoolFlag{
				Name:    "export-ctx",
				Aliases: []string{"ctx"},
				Usage:   "Export as CTX-###.md note to ssot/context/",
			},
			&cli.StringFlag{
				Name:  "ctx-id",
				Usage: "CTX ID for context note (auto-generated if not specified)",
				Value: "001",
			},
			&cli.IntFlag{
				Name:  "max-commits",
				Usage: "Maximum commits to analyze (0 = unlimited)",
				Value: 1000,
			},
			&cli.Float64Flag{
				Name:  "significance-threshold",
				Usage: "Minimum change percentage to be considered significant (0.0-1.0)",
				Value: 0.10,
			},
		},
		Action: runArchaeologyCommand,
	}
}

func runArchaeologyCommand(c *cli.Context) error {
	entityPath := c.String("entity")
	entityType := c.String("type")
	repoPath := c.String("repo")
	outputFormat := c.String("output")
	outputPath := c.String("output-path")
	exportCTX := c.Bool("export-ctx")
	ctxID := c.String("ctx-id")
	maxCommits := c.Int("max-commits")
	significanceThreshold := c.Float64("significance-threshold")

	// Validate entity type
	validTypes := map[string]bool{"file": true, "function": true, "class": true, "module": true}
	if !validTypes[entityType] {
		return fmt.Errorf("invalid entity type: %s (must be file, function, class, or module)", entityType)
	}

	// Validate output format
	validFormats := map[string]bool{"json": true, "markdown": true, "ctx": true}
	if !validFormats[outputFormat] {
		return fmt.Errorf("invalid output format: %s (must be json, markdown, or ctx)", outputFormat)
	}

	// Get absolute repo path
	absRepoPath, err := filepath.Abs(repoPath)
	if err != nil {
		return fmt.Errorf("failed to get absolute repo path: %w", err)
	}

	fmt.Fprintf(os.Stderr, "Analyzing %s: %s\n", entityType, entityPath)
	fmt.Fprintf(os.Stderr, "Repository: %s\n", absRepoPath)

	// Create VCS client (Git only for MVP)
	vcs, err := archaeology.NewGitClient(absRepoPath)
	if err != nil {
		return fmt.Errorf("failed to create VCS client: %w", err)
	}

	// Configure analysis options
	options := &archaeology.ArchaeologyOptions{
		MaxCommits:            maxCommits,
		SignificanceThreshold: significanceThreshold,
		IncludeTests:          false, // Exclude test-only changes by default
	}

	// Create analyzer
	analyzer := archaeology.NewAnalyzer(vcs, options)

	// Perform analysis
	fmt.Fprintf(os.Stderr, "\nAnalyzing commit history...\n")

	// Extract entity name from path
	entityName := filepath.Base(entityPath)

	report, err := analyzer.AnalyzeEntity(entityPath, entityName, entityType)
	if err != nil {
		return fmt.Errorf("archaeology analysis failed: %w", err)
	}

	fmt.Fprintf(os.Stderr, "✓ Analyzed %d commits\n", report.TotalCommits)
	fmt.Fprintf(os.Stderr, "✓ Found %d significant commits\n", len(report.SignificantCommits))
	fmt.Fprintf(os.Stderr, "✓ Identified %d contributors\n\n", len(report.Contributors))

	// Create exporter
	ctxOutputDir := filepath.Join(absRepoPath, "ssot", "context")
	exporter := archaeology.NewExporter(ctxOutputDir)

	// Export based on format
	switch outputFormat {
	case "json":
		if outputPath == "" {
			// Print to stdout (already validated JSON)
			jsonData, err := archaeology.SerializeReportJSON(report)
			if err != nil {
				return fmt.Errorf("failed to serialize JSON: %w", err)
			}
			fmt.Println(string(jsonData))
		} else {
			if err := exporter.ExportToJSON(report, outputPath); err != nil {
				return fmt.Errorf("failed to export JSON: %w", err)
			}
			fmt.Fprintf(os.Stderr, "✓ Saved JSON report to: %s\n", outputPath)
		}

	case "markdown":
		if outputPath == "" {
			return fmt.Errorf("--output-path required for markdown format")
		}
		if err := exporter.ExportToMarkdown(report, outputPath); err != nil {
			return fmt.Errorf("failed to export markdown: %w", err)
		}
		fmt.Fprintf(os.Stderr, "✓ Saved markdown report to: %s\n", outputPath)

	case "ctx":
		exportCTX = true // Force CTX export when format is ctx
	}

	// Export CTX if requested
	if exportCTX {
		ctxPath, err := exporter.ExportToCTX(report, ctxID)
		if err != nil {
			return fmt.Errorf("failed to export CTX: %w", err)
		}
		fmt.Fprintf(os.Stderr, "✓ Saved CTX note to: %s\n", ctxPath)
	}

	return nil
}
