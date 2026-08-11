package cmd

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/Morizz00/forge-cli/internal/envmerge"
	"github.com/spf13/cobra"
)

var runServiceCmd = &cobra.Command{
	Use:   "run <service>",
	Short: "Run a single service in the foreground",
	Long: `run executes a service's command directly, in the foreground, with
its output and input connected to your terminal — unlike "forge up",
which detaches it. The command's environment is layered from the
process environment, .env, and Forge's local secrets.`,
	Args: cobra.ExactArgs(1),
	RunE: runRunService,
}

func init() {
	rootCmd.AddCommand(runServiceCmd)
}

func runRunService(cmd *cobra.Command, args []string) error {
	name := args[0]
	cfg, err := requireConfig()
	if err != nil {
		return err
	}
	svc, ok := cfg.Services[name]
	if !ok {
		return fmt.Errorf("no service named %q in forge.toml", name)
	}

	shell, shellArgs := shellCommand(svc.Command)
	child := exec.Command(shell, append(shellArgs, svc.Command)...)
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
