package cli

import (
	"github.com/urfave/cli/v2"
)

// PBTCommand is the top-level PBT command group
var PBTCommand = &cli.Command{
	Name:  "pbt",
	Usage: "Property-Based Testing tools",
	Subcommands: []*cli.Command{
		ScaffoldCommand,
		RunCommand,
	},
}
