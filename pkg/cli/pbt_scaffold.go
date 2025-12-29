package cli

import (
	"fmt"
	"os"

	"github.com/oculus-project/oculus/pkg/pbt/generator"
	"github.com/oculus-project/oculus/pkg/pbt/types"
	"github.com/urfave/cli/v2"
)

// ScaffoldCommand generates PBT scaffolding
var ScaffoldCommand = &cli.Command{
	Name:  "scaffold",
	Usage: "Generate property-based test scaffolding",
	Flags: []cli.Flag{
		&cli.StringFlag{
			Name:     "package",
			Aliases:  []string{"p"},
			Usage:    "Package name for generated tests",
			Required: true,
		},
		&cli.StringFlag{
			Name:     "function",
			Aliases:  []string{"f"},
			Usage:    "Function name to scaffold",
			Required: true,
		},
		&cli.StringFlag{
			Name:    "output",
			Aliases: []string{"o"},
			Usage:   "Output file path (default: <func>_pbt_test.go)",
		},
		&cli.BoolFlag{
			Name:    "examples",
			Aliases: []string{"e"},
			Usage:   "Include example templates",
		},
	},
	Action: scaffoldAction,
}

func scaffoldAction(c *cli.Context) error {
	config := types.ScaffoldConfig{
		Package:         c.String("package"),
		Functions:       []string{c.String("function")},
		IncludeExamples: c.Bool("examples"),
		Framework:       "testing/quick",
	}

	// Generate scaffolding
	output, err := generator.GenerateScaffold(config)
	if err != nil {
		return fmt.Errorf("generating scaffold: %w", err)
	}

	// Determine output path
	outputPath := c.String("output")
	if outputPath == "" {
		outputPath = fmt.Sprintf("%s_pbt_test.go", c.String("function"))
	}

	// Write to file
	if err := os.WriteFile(outputPath, []byte(output), 0644); err != nil {
		return fmt.Errorf("writing file: %w", err)
	}

	fmt.Printf("✓ Generated: %s\n", outputPath)
	fmt.Printf("  Package: %s\n", config.Package)
	fmt.Printf("  Function: %s\n", c.String("function"))
	if config.IncludeExamples {
		fmt.Println("  Examples: included")
	}

	return nil
}
