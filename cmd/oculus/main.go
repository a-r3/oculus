package main

import (
	"fmt"
	"os"

	"github.com/oculus-project/oculus/internal/version"
	"github.com/oculus-project/oculus/pkg/cli"
)

func main() {
	app := cli.NewApp(version.Version)
	
	if err := app.Run(os.Args); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
