package cmd

import (
	"fmt"

	"github.com/Morizz00/forge-cli/internal/config"
	"github.com/Morizz00/forge-cli/internal/discover"
	"github.com/Morizz00/forge-cli/internal/ui"
	"github.com/spf13/cobra"
)

var initNoWrite bool

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Discover the project and build forge.toml",
	Long: `init scans the current project — languages, package managers, Docker
setup, services, infrastructure, environment files, and migrations —
and writes a forge.toml describing what it found.`,
	RunE: runInit,
}

func init() {
	initCmd.Flags().BoolVar(&initNoWrite, "no-write", false, "scan and report only; don't write forge.toml")
	rootCmd.AddCommand(initCmd)
}

func runInit(cmd *cobra.Command, args []string) error {
	fmt.Println(ui.Title.Render("FORGE") + ui.Muted.Render("  —  scanning workspace"))

	res, err := discover.Scan(projectDir)
	if err != nil {
		return fmt.Errorf("scanning workspace: %w", err)
	}

	printDiscovery(res)

	cfg := buildConfig(res)

	wrote := false
	if !initNoWrite {
		if config.Exists(projectDir) {
			fmt.Println(ui.Muted.Render("\nforge.toml already exists — leaving it untouched. Delete it and re-run `forge init` to regenerate."))
		} else {
			if err := config.Save(projectDir, cfg); err != nil {
				return fmt.Errorf("writing forge.toml: %w", err)
			}
			wrote = true
		}
	}

	fmt.Println(ui.Section("Workspace ready"))
	fmt.Printf("  %d service(s), %d infrastructure dependency(ies)\n", len(cfg.Services), len(cfg.Dependencies))
	if wrote {
		fmt.Println(ui.Muted.Render("  wrote forge.toml"))
	}
	fmt.Println("\n  Run:")
	fmt.Println("    forge doctor")
	fmt.Println("    forge up")
	fmt.Println("    forge dashboard")
	return nil
}

func printDiscovery(res *discover.Result) {
	fmt.Println(ui.Section("Project"))
	fmt.Println(ui.Row("Name", 20, res.ProjectName))
	fmt.Println(ui.Row("Files", 20, fmt.Sprintf("%d", res.FileCount)))

	if len(res.Languages) > 0 {
		fmt.Println(ui.Section("Languages"))
		for _, l := range res.Languages {
			fmt.Printf("  %s\n", l.Name)
		}
	}

	if len(res.PkgManagers) > 0 {
		fmt.Println(ui.Section("Package managers"))
		for _, p := range res.PkgManagers {
			fmt.Printf("  %s\n", p)
		}
	}

	if len(res.AppServices) > 0 {
		fmt.Println(ui.Section("Services"))
		for _, s := range res.AppServices {
			port := ""
			if s.Port > 0 {
				port = fmt.Sprintf(":%d", s.Port)
			}
			fmt.Println(ui.Row(s.Name, 18, port+"  "+s.Command))
		}
	}

	if len(res.InfraServices) > 0 {
		fmt.Println(ui.Section("Infrastructure"))
		for _, s := range res.InfraServices {
			fmt.Printf("  %s\n", s)
		}
	}

	if res.Docker {
		fmt.Println(ui.Section("Containerization"))
		if res.DockerFile {
			fmt.Println("  Dockerfile")
		}
		if res.ComposeFile != "" {
			fmt.Printf("  %s\n", res.ComposeFile)
		}
	}

	if len(res.EnvFiles) > 0 {
		fmt.Println(ui.Section("Environment"))
		for _, e := range res.EnvFiles {
			fmt.Printf("  %s\n", e)
		}
	}

	if res.MigrationDir != "" {
		fmt.Println(ui.Section("Migration system"))
		fmt.Printf("  %s (%d files)\n", res.MigrationDir, res.MigrationCnt)
	}
}

// buildConfig turns a discovery result into the forge.toml shape.
func buildConfig(res *discover.Result) *config.Config {
	cfg := &config.Config{
		Project:      config.Project{Name: res.ProjectName},
		Services:     map[string]config.Service{},
		Dependencies: map[string]bool{},
	}
	for _, s := range res.AppServices {
		cfg.Services[s.Name] = config.Service{
			Command: s.Command,
			Port:    s.Port,
			Lang:    s.Lang,
		}
	}
	for _, name := range res.InfraServices {
		cfg.Dependencies[name] = true
	}
	return cfg
}
