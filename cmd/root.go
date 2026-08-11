// Package cmd wires up Forge's command tree.
package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var (
	projectDir string
	version    = "0.1.0-dev"
)

var rootCmd = &cobra.Command{
	Use:   "forge",
	Short: "The local development and infrastructure control plane",
	Long: `Forge understands how your project is supposed to run, what it
depends on, how its components communicate, and what state the
environment is currently in.

    forge init
    forge up

discovers, configures, starts, monitors, and connects your development
environment.`,
	Version:       version,
	SilenceUsage:  true,
	SilenceErrors: true,
}

// Execute runs the root command and exits(1) on error.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVar(&projectDir, "dir", ".", "project directory")
}
