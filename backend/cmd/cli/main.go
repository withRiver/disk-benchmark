// Package main is the entry point for the disk-benchmark CLI tool.
package main

import (
	"os"

	"disk-benchmark/internal/cli"
)

// Version information (set via ldflags)
var (
	Version   = "1.0.0"
	BuildDate = "unknown"
	GoVersion = "unknown"
)

func main() {
	app := cli.NewApp(Version, BuildDate, GoVersion)
	if err := app.Run(); err != nil {
		os.Exit(1)
	}
}
