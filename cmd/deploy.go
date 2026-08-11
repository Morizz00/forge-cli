package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Morizz00/forge-cli/internal/infra"
	"github.com/Morizz00/forge-cli/internal/ui"
	"github.com/spf13/cobra"
)

var deployCmd = &cobra.Command{
	Use:   "deploy",
	Short: "Build, migrate, and start everything for local deployment",
	Long: `deploy runs the full local deployment sequence: build every
buildable service, start configured infrastructure, apply pending
database migrations (if a postgresql dependency and migrations/ are
present), then start all services — the same steps you'd otherwise run
by hand as "forge build", "forge infra start", "forge db migrate",
and "forge up".`,
	RunE: runDeploy,
}

func init() {
	rootCmd.AddCommand(deployCmd)
}

func runDeploy(cmd *cobra.Command, args []string) error {
	cfg, err := requireConfig()
	if err != nil {
		return err
	}

	fmt.Println(ui.Section("Build"))
	if err := runBuild(cmd, nil); err != nil {
		return fmt.Errorf("build failed: %w", err)
	}

	if len(cfg.Dependencies) > 0 {
		fmt.Println(ui.Section("Infrastructure"))
		for _, name := range sortedDepNames(cfg.Dependencies) {
			container, err := infra.Start(cfg.Project.Name, name)
			if err != nil {
				fmt.Println(ui.Row(name, 18, ui.Fail.Render("failed")))
				return fmt.Errorf("starting %s: %w", name, err)
			}
			fmt.Println(ui.Row(name, 18, ui.Ok.Render("healthy")+ui.Muted.Render("  "+container)))
		}
	}

	hasPostgres := false
	for name, enabled := range cfg.Dependencies {
		if enabled && strings.EqualFold(name, "postgresql") {
			hasPostgres = true
		}
	}
	if hasPostgres {
		if _, err := os.Stat(filepath.Join(projectDir, "migrations")); err == nil {
			fmt.Println(ui.Section("Migrations"))
			if err := runDbMigrate(cmd, nil); err != nil {
				return fmt.Errorf("migrations failed: %w", err)
			}
		}
	}

	fmt.Println(ui.Section("Services"))
	if err := runUp(cmd, nil); err != nil {
		return fmt.Errorf("starting services failed: %w", err)
	}

	fmt.Println()
	fmt.Println(ui.Ok.Render("DEPLOYMENT READY"))
	return nil
}
