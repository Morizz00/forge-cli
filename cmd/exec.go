package cmd

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/Morizz00/forge-cli/internal/envmerge"
	"github.com/spf13/cobra"
)

var execServiceCmd = &cobra.Command{
	Use:   "exec <service> -- <command> [args...]",
	Short: "Run a command inside a service's environment",
	Long: `exec runs an arbitrary command with the same environment Forge would
give the named service (.env + secrets layered over your shell's
environment), without starting the service itself. Useful for one-off
commands that need the project's configuration, e.g.:

    forge exec api -- psql "$DATABASE_URL"`,
	Args: cobra.MinimumNArgs(2),
	RunE: runExecService,
}

func init() {
	rootCmd.AddCommand(execServiceCmd)
}

func runExecService(cmd *cobra.Command, args []string) error {
	name := args[0]
	command := args[1:]

	cfg, err := requireConfig()
	if err != nil {
		return err
	}
	if _, ok := cfg.Services[name]; !ok {
		return fmt.Errorf("no service named %q in forge.toml", name)
	}

	child := exec.Command(command[0], command[1:]...)
	child.Dir = projectDir
	child.Env = envmerge.Build(projectDir)
	child.Stdin = os.Stdin
	child.Stdout = os.Stdout
	child.Stderr = os.Stderr

	if err := child.Run(); err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			os.Exit(exitErr.ExitCode())
		}
		return err
	}
	return nil
}
