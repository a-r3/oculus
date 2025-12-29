package cli

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/oculus-project/oculus/pkg/blast"
	"github.com/oculus-project/oculus/pkg/kg"
	"github.com/oculus-project/oculus/pkg/tui"
	"github.com/urfave/cli/v2"
)

// NewApp creates a new Oculus CLI application
func NewApp(version string) *cli.App {
	return &cli.App{
		Name:    "oculus",
		Usage:   "Anti-speed CLI/TUI agent for code understanding and verification",
		Version: version,
		Commands: []*cli.Command{
			initCommand(),
			indexCommand(),
			queryCommand(),
			blastRadiusCommand(),
			viewCommand(),
			gateCommand(),
			PBTCommand,
			archeologyCommand(),
		},
		Flags: []cli.Flag{
			&cli.BoolFlag{
				Name:    "verbose",
				Usage:   "Enable verbose output",
				EnvVars: []string{"OCULUS_VERBOSE"},
			},
		},
	}
}

func initCommand() *cli.Command {
	return &cli.Command{
		Name:  "init",
		Usage: "Initialize Oculus workspace and configuration",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    "config",
				Aliases: []string{"c"},
				Usage:   "Path to config file",
				Value:   ".oculus/config.yml",
			},
		},
		Action: func(c *cli.Context) error {
			configPath := c.String("config")

			// Create .oculus directory
			oculusDir := filepath.Dir(configPath)
			if err := os.MkdirAll(oculusDir, 0755); err != nil {
				return fmt.Errorf("failed to create directory %s: %w", oculusDir, err)
			}

			// Create default config
			defaultConfig := `# Oculus Configuration
# Version: 0.1.0

workspace:
  root: .
  
indexer:
  language: go
  include: ["**/*.go"]
  exclude: 
    - "vendor/"
    - "node_modules/"
    - ".git/"
  
output:
  kg_path: "artifacts/kg/kg.json"
  deterministic: true
  
gates:
  enabled: true
  fail_on_block: true
`

			if err := os.WriteFile(configPath, []byte(defaultConfig), 0644); err != nil {
				return fmt.Errorf("failed to write config: %w", err)
			}

			fmt.Printf("✓ Initialized Oculus workspace\n")
			fmt.Printf("✓ Created config: %s\n", configPath)
			fmt.Printf("\nNext steps:\n")
			fmt.Printf("  1. Run 'oculus index' to build the knowledge graph\n")
			fmt.Printf("  2. Run 'oculus query deps <symbol>' to explore dependencies\n")

			return nil
		},
	}
}

func indexCommand() *cli.Command {
	return &cli.Command{
		Name:  "index",
		Usage: "Build knowledge graph from repository",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    "output",
				Aliases: []string{"o"},
				Usage:   "Output KG JSON path",
				Value:   "artifacts/kg/kg.json",
			},
			&cli.StringFlag{
				Name:    "language",
				Aliases: []string{"l"},
				Usage:   "Target language (go|rust|python)",
				Value:   "go",
			},
			&cli.StringFlag{
				Name:  "root",
				Usage: "Repository root path",
				Value: ".",
			},
			&cli.StringSliceFlag{
				Name:  "exclude",
				Usage: "Exclude patterns (can be specified multiple times)",
				Value: cli.NewStringSlice("vendor", "node_modules", ".git"),
			},
		},
		Action: func(c *cli.Context) error {
			outputPath := c.String("output")
			language := c.String("language")
			repoRoot := c.String("root")
			excludePatterns := c.StringSlice("exclude")

			// Validate language
			if language != "go" {
				return fmt.Errorf("unsupported language: %s (only 'go' supported in Phase 1 MVP)", language)
			}

			// Get absolute repo root
			absRoot, err := filepath.Abs(repoRoot)
			if err != nil {
				return fmt.Errorf("failed to get absolute path: %w", err)
			}

			fmt.Printf("Indexing repository: %s\n", absRoot)
			fmt.Printf("Language: %s\n", language)
			fmt.Printf("Exclude patterns: %v\n", excludePatterns)

			// Create extractor
			extractor := kg.NewExtractor(absRoot)

			// Extract from directory
			fmt.Printf("\nExtracting entities...\n")
			kgraph, err := extractor.ExtractFromDirectory(absRoot, excludePatterns)
			if err != nil {
				return fmt.Errorf("extraction failed: %w", err)
			}

			fmt.Printf("✓ Extracted %d nodes and %d edges\n", len(kgraph.Nodes), len(kgraph.Edges))

			// Create output directory if needed
			outputDir := filepath.Dir(outputPath)
			if err := os.MkdirAll(outputDir, 0755); err != nil {
				return fmt.Errorf("failed to create output directory: %w", err)
			}

			// Save to file
			fmt.Printf("\nWriting KG to: %s\n", outputPath)
			if err := kgraph.SaveToFile(outputPath); err != nil {
				return fmt.Errorf("failed to save KG: %w", err)
			}

			// Compute and save hash
			hashPath := outputPath + ".sha256"
			if err := computeAndSaveHash(outputPath, hashPath); err != nil {
				return fmt.Errorf("failed to compute hash: %w", err)
			}

			fmt.Printf("✓ Knowledge graph saved\n")
			fmt.Printf("✓ SHA256 hash: %s\n", hashPath)
			fmt.Printf("\nNext steps:\n")
			fmt.Printf("  1. Run 'oculus query deps <symbol>' to explore dependencies\n")
			fmt.Printf("  2. Verify determinism: rerun index and compare hashes\n")

			return nil
		},
	}
}

func computeAndSaveHash(filePath, hashPath string) error {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return err
	}

	hash := sha256.Sum256(data)
	hashStr := fmt.Sprintf("%x  %s\n", hash, filepath.Base(filePath))

	return os.WriteFile(hashPath, []byte(hashStr), 0644)
}

func queryCommand() *cli.Command {
	return &cli.Command{
		Name:  "query",
		Usage: "Query knowledge graph",
		Subcommands: []*cli.Command{
			{
				Name:      "deps",
				Usage:     "Show dependencies of a symbol",
				ArgsUsage: "<symbol>",
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:    "kg",
						Aliases: []string{"k"},
						Usage:   "Path to KG JSON file",
						Value:   "artifacts/kg/kg.json",
					},
				},
				Action: func(c *cli.Context) error {
					if c.NArg() < 1 {
						return fmt.Errorf("missing required argument: <symbol>")
					}
					symbol := c.Args().First()
					kgPath := c.String("kg")

					// Load KG
					kgraph, err := kg.LoadFromFile(kgPath)
					if err != nil {
						return fmt.Errorf("failed to load KG from %s: %w", kgPath, err)
					}

					query := kg.NewQuery(kgraph)

					// Find node(s) by symbol
					matches := query.FindNodesByName(symbol)
					if len(matches) == 0 {
						fmt.Printf("No matches found for: %s\n", symbol)
						return nil
					}

					// If multiple matches, show all and use first
					if len(matches) > 1 {
						fmt.Printf("Found %d matches for '%s':\n", len(matches), symbol)
						for i, node := range matches {
							fmt.Printf("  %d. %s\n", i+1, kg.FormatNodeSummary(node))
						}
						fmt.Printf("\nShowing dependencies for first match: %s\n\n", matches[0].ID)
					}

					node := matches[0]
					deps := query.GetDependencies(node.ID)

					fmt.Printf("Dependencies of %s:\n", kg.FormatNodeSummary(node))
					if len(deps) == 0 {
						fmt.Printf("  (no dependencies)\n")
					} else {
						for _, dep := range deps {
							fmt.Printf("  → %s\n", kg.FormatNodeSummary(dep))
						}
					}
					fmt.Printf("\nTotal: %d dependencies\n", len(deps))

					return nil
				},
			},
			{
				Name:      "rdeps",
				Usage:     "Show reverse dependencies of a symbol (what depends on it)",
				ArgsUsage: "<symbol>",
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:    "kg",
						Aliases: []string{"k"},
						Usage:   "Path to KG JSON file",
						Value:   "artifacts/kg/kg.json",
					},
				},
				Action: func(c *cli.Context) error {
					if c.NArg() < 1 {
						return fmt.Errorf("missing required argument: <symbol>")
					}
					symbol := c.Args().First()
					kgPath := c.String("kg")

					// Load KG
					kgraph, err := kg.LoadFromFile(kgPath)
					if err != nil {
						return fmt.Errorf("failed to load KG from %s: %w", kgPath, err)
					}

					query := kg.NewQuery(kgraph)

					// Find node(s) by symbol
					matches := query.FindNodesByName(symbol)
					if len(matches) == 0 {
						fmt.Printf("No matches found for: %s\n", symbol)
						return nil
					}

					// If multiple matches, show all and use first
					if len(matches) > 1 {
						fmt.Printf("Found %d matches for '%s':\n", len(matches), symbol)
						for i, node := range matches {
							fmt.Printf("  %d. %s\n", i+1, kg.FormatNodeSummary(node))
						}
						fmt.Printf("\nShowing reverse dependencies for first match: %s\n\n", matches[0].ID)
					}

					node := matches[0]
					rdeps := query.GetReverseDependencies(node.ID)

					fmt.Printf("Reverse dependencies of %s:\n", kg.FormatNodeSummary(node))
					if len(rdeps) == 0 {
						fmt.Printf("  (nothing depends on this)\n")
					} else {
						for _, rdep := range rdeps {
							fmt.Printf("  ← %s\n", kg.FormatNodeSummary(rdep))
						}
					}
					fmt.Printf("\nTotal: %d reverse dependencies\n", len(rdeps))

					return nil
				},
			},
		},
	}
}

func blastRadiusCommand() *cli.Command {
	return &cli.Command{
		Name:      "blast-radius",
		Usage:     "Compute blast radius (change impact) for a symbol",
		ArgsUsage: "<symbol>",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    "kg",
				Aliases: []string{"k"},
				Usage:   "Path to KG JSON file",
				Value:   "artifacts/kg/kg.json",
			},
			&cli.StringFlag{
				Name:  "direction",
				Usage: "Blast direction: forward (what breaks) or backward (what causes change)",
				Value: "forward",
			},
			&cli.IntFlag{
				Name:  "max-depth",
				Usage: "Maximum traversal depth",
				Value: 5,
			},
			&cli.StringFlag{
				Name:    "output",
				Aliases: []string{"o"},
				Usage:   "Output file path (default: stdout)",
			},
		},
		Action: func(c *cli.Context) error {
			if c.NArg() < 1 {
				return fmt.Errorf("missing required argument: <symbol>")
			}

			symbol := c.Args().First()
			kgPath := c.String("kg")
			direction := c.String("direction")
			maxDepth := c.Int("max-depth")
			outputPath := c.String("output")

			// Validate direction
			if direction != "forward" && direction != "backward" {
				return fmt.Errorf("invalid direction: %s (must be 'forward' or 'backward')", direction)
			}

			// Load KG
			kgraph, err := kg.LoadFromFile(kgPath)
			if err != nil {
				return fmt.Errorf("failed to load KG from %s: %w", kgPath, err)
			}

			// Find target node
			query := kg.NewQuery(kgraph)
			matches := query.FindNodesByName(symbol)
			if len(matches) == 0 {
				return fmt.Errorf("no matches found for: %s", symbol)
			}

			targetNode := matches[0]
			if len(matches) > 1 {
				fmt.Fprintf(os.Stderr, "Warning: Found %d matches for '%s', using first: %s\n",
					len(matches), symbol, targetNode.ID)
			}

			// Compute blast radius
			var br *blast.BlastRadius
			if direction == "forward" {
				br, err = blast.ComputeForwardBlast(kgraph, targetNode.ID, maxDepth)
			} else {
				br, err = blast.ComputeBackwardBlast(kgraph, targetNode.ID, maxDepth)
			}

			if err != nil {
				return fmt.Errorf("failed to compute blast radius: %w", err)
			}

			// Serialize to JSON
			jsonData, err := json.MarshalIndent(br, "", "  ")
			if err != nil {
				return fmt.Errorf("failed to serialize result: %w", err)
			}

			// Output
			if outputPath != "" {
				if err := os.WriteFile(outputPath, jsonData, 0644); err != nil {
					return fmt.Errorf("failed to write output: %w", err)
				}
				fmt.Printf("✓ Blast radius saved to: %s\n", outputPath)
				fmt.Printf("  Target: %s\n", br.TargetNodeID)
				fmt.Printf("  Direction: %s\n", br.Direction)
				fmt.Printf("  Impacted: %d nodes\n", br.TotalImpacted)
			} else {
				fmt.Println(string(jsonData))
			}

			return nil
		},
	}
}

func viewCommand() *cli.Command {
	return &cli.Command{
		Name:  "view",
		Usage: "Interactive TUI for exploring knowledge graph",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    "kg",
				Aliases: []string{"k"},
				Usage:   "Path to KG JSON file",
				Value:   "artifacts/kg/kg.json",
			},
		},
		Action: func(c *cli.Context) error {
			kgPath := c.String("kg")

			// Load KG
			kgraph, err := kg.LoadFromFile(kgPath)
			if err != nil {
				return fmt.Errorf("failed to load KG from %s: %w", kgPath, err)
			}

			// Create and run TUI
			m := tui.NewModel(kgraph)
			p := tea.NewProgram(m, tea.WithAltScreen())

			if _, err := p.Run(); err != nil {
				return fmt.Errorf("TUI error: %w", err)
			}

			return nil
		},
	}
}
