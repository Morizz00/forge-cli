package cmd

import (
	"fmt"
	"strconv"
	"time"

	"github.com/Morizz00/forge-cli/internal/config"
	"github.com/Morizz00/forge-cli/internal/infra"
	"github.com/Morizz00/forge-cli/internal/ui"
	"github.com/spf13/cobra"
)

var infraCmd = &cobra.Command{
	Use:   "infra",
	Short: "Manage development infrastructure (Postgres, Redis, ...)",
}

var infraListCmd = &cobra.Command{
	Use:   "list",
	Short: "List configured infrastructure",
	RunE:  runInfraList,
}

var infraAddCmd = &cobra.Command{
	Use:   "add <name>",
	Short: "Add an infrastructure dependency to forge.toml",
	Args:  cobra.ExactArgs(1),
	RunE:  runInfraAdd,
}

var infraStartCmd = &cobra.Command{
	Use:   "start <name>",
	Short: "Start an infrastructure dependency's container",
	Args:  cobra.ExactArgs(1),
	RunE:  runInfraStart,
}

var infraStopCmd = &cobra.Command{
	Use:   "stop <name>",
	Short: "Stop an infrastructure dependency's container",
	Args:  cobra.ExactArgs(1),
	RunE:  runInfraStop,
}

var infraStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show infrastructure status",
	RunE:  runInfraStatus,
}

func init() {
	infraCmd.AddCommand(infraListCmd, infraAddCmd, infraStartCmd, infraStopCmd, infraStatusCmd)
	rootCmd.AddCommand(infraCmd)
}

func runInfraList(cmd *cobra.Command, args []string) error {
	cfg, err := requireConfig()
	if err != nil {
		return err
	}
	names := sortedDepNames(cfg.Dependencies)
	if len(names) == 0 {
		fmt.Println(ui.Muted.Render("no infrastructure configured — add some with `forge infra add <name>`"))
		return nil
	}
	for _, name := range names {
		spec, ok := infra.Get(name)
		if !ok {
			fmt.Println(ui.Row(name, 18, ui.Muted.Render("no catalog entry — managed elsewhere")))
			continue
		}
		fmt.Println(ui.Row(name, 18, fmt.Sprintf("%s  :%d", spec.Image, spec.Port)))
	}
	return nil
}

func runInfraAdd(cmd *cobra.Command, args []string) error {
	name := args[0]
	canon, ok := infra.Canonical(name)
	if !ok {
		return fmt.Errorf("unknown infrastructure %q — known: %v", name, infra.Names())
	}
	cfg, err := requireConfig()
	if err != nil {
		return err
	}
	if cfg.Dependencies == nil {
		cfg.Dependencies = map[string]bool{}
	}
	cfg.Dependencies[canon] = true
	if err := config.Save(projectDir, cfg); err != nil {
		return err
	}
	fmt.Println(ui.Ok.Render("added") + ui.Muted.Render("  "+canon+" to forge.toml"))
	return nil
}

func runInfraStart(cmd *cobra.Command, args []string) error {
	name := args[0]
	cfg, err := requireConfig()
	if err != nil {
		return err
	}
	container, err := infra.Start(cfg.Project.Name, name)
	if err != nil {
		return err
	}
	canon, _ := infra.Canonical(name)
	if cfg.Dependencies == nil {
		cfg.Dependencies = map[string]bool{}
	}
	if !cfg.Dependencies[canon] {
		cfg.Dependencies[canon] = true
		_ = config.Save(projectDir, cfg)
	}
	fmt.Println(ui.Ok.Render("started") + ui.Muted.Render("  "+container))
	return nil
}

func runInfraStop(cmd *cobra.Command, args []string) error {
	name := args[0]
	cfg, err := requireConfig()
	if err != nil {
		return err
	}
	container, err := infra.Stop(cfg.Project.Name, name)
	if err != nil {
		return err
	}
	fmt.Println(ui.Ok.Render("stopped") + ui.Muted.Render("  "+container))
	return nil
}

func runInfraStatus(cmd *cobra.Command, args []string) error {
	cfg, err := requireConfig()
	if err != nil {
		return err
	}
	names := sortedDepNames(cfg.Dependencies)
	if len(names) == 0 {
		fmt.Println(ui.Muted.Render("no infrastructure configured"))
		return nil
	}
	for _, name := range names {
		spec, known := infra.Get(name)
		container := "?"
		status := "UNKNOWN"
		if known {
			container = infra.ContainerName(cfg.Project.Name, name)
			state := infra.Inspect(container)
			switch {
			case state.Running:
				status = "OK"
			case state.Exists:
				status = "PENDING"
			default:
				status = "MISSING"
			}
		}
		portInfo := ""
		if known && dialOK("127.0.0.1:"+strconv.Itoa(spec.Port), 500*time.Millisecond) {
			portInfo = "  :" + strconv.Itoa(spec.Port) + " reachable"
		}
		fmt.Println(ui.Row(name, 18, ui.StatusLabel(status)+ui.Muted.Render("  "+container+portInfo)))
	}
	return nil
}
