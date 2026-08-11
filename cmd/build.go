package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/Morizz00/forge-cli/internal/forgedir"
	"github.com/Morizz00/forge-cli/internal/ui"
	"github.com/spf13/cobra"
)

var buildCmd = &cobra.Command{
	Use:   "build",
	Short: "Build all services",
	Long: `build compiles every service whose forge.toml command is a plain
"go run <package>" invocation into .forge/bin/<service>. Services run
through Docker Compose or another language's toolchain are skipped —
build isn't a universal concept across runtimes, so Forge only builds
what it can build deterministically.`,
	RunE: runBuild,
}

func init() {
	rootCmd.AddCommand(buildCmd)
}

func runBuild(cmd *cobra.Command, args []string) error {
	cfg, err := requireConfig()
	if err != nil {
		return err
	}
	if len(cfg.Services) == 0 {
		fmt.Println(ui.Muted.Render("no services configured in forge.toml"))
		return nil
	}

	binDir := filepath.Join(forgedir.Dir(projectDir), "bin")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		return err
	}

	built := 0
	for _, name := range sortedServiceNames(cfg.Services) {
		svc := cfg.Services[name]
		pkg, ok := strings.CutPrefix(svc.Command, "go run ")
		if !ok {
			fmt.Println(ui.Row(name, 18, ui.Muted.Render("skipped (not `go run <package>`)")))
			continue
		}

		out := filepath.Join(binDir, name)
		if runtime.GOOS == "windows" {
			out += ".exe"
		}

		build := exec.Command("go", "build", "-o", out, strings.TrimSpace(pkg))
		build.Dir = projectDir
		output, err := build.CombinedOutput()
		if err != nil {
			fmt.Println(ui.Row(name, 18, ui.Fail.Render("failed")))
			if len(output) > 0 {
				fmt.Println(ui.Muted.Render(strings.TrimRight(string(output), "\n")))
			}
			continue
		}
		built++
		fmt.Println(ui.Row(name, 18, ui.Ok.Render("built")+ui.Muted.Render("  "+out)))
	}

	if built == 0 {
		fmt.Println(ui.Muted.Render("\nnothing built"))
	}
	return nil
}
