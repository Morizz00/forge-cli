package cmd

import (
	"fmt"
	"net"
	"sort"
	"time"

	"github.com/Morizz00/forge-cli/internal/config"
	"github.com/Morizz00/forge-cli/internal/depgraph"
	"github.com/Morizz00/forge-cli/internal/doctor"
	"github.com/Morizz00/forge-cli/internal/procmgr"
	"github.com/Morizz00/forge-cli/internal/ui"
	"github.com/spf13/cobra"
)

var upCmd = &cobra.Command{
	Use:   "up",
	Short: "Start every service in forge.toml",
	RunE:  runUp,
}

var downCmd = &cobra.Command{
	Use:   "down",
	Short: "Stop every running service",
	RunE:  runDown,
}

var startCmd = &cobra.Command{
	Use:   "start <service>",
	Short: "Start a single service",
	Args:  cobra.ExactArgs(1),
	RunE:  runStart,
}

var stopCmd = &cobra.Command{
	Use:   "stop <service>",
	Short: "Stop a single service",
	Args:  cobra.ExactArgs(1),
	RunE:  runStop,
}

var restartCmd = &cobra.Command{
	Use:   "restart <service>",
	Short: "Restart a single service",
	Args:  cobra.ExactArgs(1),
	RunE:  runRestart,
}

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show the status of all services",
	RunE:  runStatus,
}

func init() {
	rootCmd.AddCommand(upCmd, downCmd, startCmd, stopCmd, restartCmd, statusCmd)
}

func runUp(cmd *cobra.Command, args []string) error {
	cfg, err := requireConfig()
	if err != nil {
		return err
	}
	if len(cfg.Services) == 0 {
		fmt.Println(ui.Muted.Render("no services configured in forge.toml"))
		return nil
	}

	warnUnreachableInfra(cfg)

	state, err := procmgr.Load(projectDir)
	if err != nil {
		return err
	}

	order, ok := depgraph.TopoSort(cfg.Services)
	if !ok {
		fmt.Println(ui.Warn.Render("warning:") + " circular depends_on detected — starting the affected services alphabetically")
	}

	for _, name := range order {
		svc := cfg.Services[name]
		if st, ok := state.Services[name]; ok && procmgr.IsAlive(st.PID) {
			fmt.Println(ui.Row(name, 18, ui.Muted.Render(fmt.Sprintf("already running (pid %d)", st.PID))))
			continue
		}
		st, err := procmgr.Start(projectDir, name, svc.Command, svc.Port)
		if err != nil {
			fmt.Println(ui.Row(name, 18, ui.Fail.Render("failed: "+err.Error())))
			continue
		}
		fmt.Println(ui.Row(name, 18, ui.Ok.Render("started")+ui.Muted.Render(fmt.Sprintf("  pid %d", st.PID))))
	}

	fmt.Println(ui.Muted.Render("\nrun `forge status` to check health, `forge logs` to tail output"))
	return nil
}

func runDown(cmd *cobra.Command, args []string) error {
	stopped, err := procmgr.StopAll(projectDir)
	if err != nil {
		return err
	}
	if len(stopped) == 0 {
		fmt.Println(ui.Muted.Render("nothing running"))
		return nil
	}
	for _, name := range stopped {
		fmt.Println(ui.Row(name, 18, ui.Ok.Render("stopped")))
	}
	return nil
}

func runStart(cmd *cobra.Command, args []string) error {
	name := args[0]
	cfg, err := requireConfig()
	if err != nil {
		return err
	}
	svc, ok := cfg.Services[name]
	if !ok {
		return fmt.Errorf("no service named %q in forge.toml", name)
	}

	state, err := procmgr.Load(projectDir)
	if err != nil {
		return err
	}
	if st, ok := state.Services[name]; ok && procmgr.IsAlive(st.PID) {
		fmt.Println(ui.Muted.Render(fmt.Sprintf("%s is already running (pid %d)", name, st.PID)))
		return nil
	}

	st, err := procmgr.Start(projectDir, name, svc.Command, svc.Port)
	if err != nil {
		return err
	}
	fmt.Println(ui.Ok.Render("started") + ui.Muted.Render(fmt.Sprintf("  %s  pid %d", name, st.PID)))
	return nil
}

func runStop(cmd *cobra.Command, args []string) error {
	name := args[0]
	if err := procmgr.Stop(projectDir, name); err != nil {
		return err
	}
	fmt.Println(ui.Ok.Render("stopped") + ui.Muted.Render("  "+name))
	return nil
}

func runRestart(cmd *cobra.Command, args []string) error {
	name := args[0]
	cfg, err := requireConfig()
	if err != nil {
		return err
	}
	svc, ok := cfg.Services[name]
	if !ok {
		return fmt.Errorf("no service named %q in forge.toml", name)
	}

	if err := procmgr.Stop(projectDir, name); err != nil {
		fmt.Println(ui.Muted.Render(err.Error()))
	}
	st, err := procmgr.Start(projectDir, name, svc.Command, svc.Port)
	if err != nil {
		return err
	}
	fmt.Println(ui.Ok.Render("restarted") + ui.Muted.Render(fmt.Sprintf("  %s  pid %d", name, st.PID)))
	return nil
}

func runStatus(cmd *cobra.Command, args []string) error {
	cfg, _ := config.Load(projectDir) // degrade gracefully; status works even without forge.toml
	state, err := procmgr.Load(projectDir)
	if err != nil {
		return err
	}

	names := map[string]bool{}
	for name := range state.Services {
		names[name] = true
	}
	if cfg != nil {
		for name := range cfg.Services {
			names[name] = true
		}
	}
	if len(names) == 0 {
		fmt.Println(ui.Muted.Render("no services configured or running"))
		return nil
	}

	sorted := make([]string, 0, len(names))
	for name := range names {
		sorted = append(sorted, name)
	}
	sort.Strings(sorted)

	dirty := false
	for _, name := range sorted {
		st, running := state.Services[name]
		if !running {
			fmt.Println(ui.Row(name, 18, ui.Muted.Render("stopped")))
			continue
		}
		if !procmgr.IsAlive(st.PID) {
			fmt.Println(ui.Row(name, 18, ui.Fail.Render("crashed")+ui.Muted.Render(fmt.Sprintf("  pid %d no longer running", st.PID))))
			delete(state.Services, name)
			dirty = true
			continue
		}
		health := "running"
		if st.Port > 0 {
			if dialOK(fmt.Sprintf("127.0.0.1:%d", st.Port), 300*time.Millisecond) {
				health = "healthy"
			} else {
				health = "starting"
			}
		}
		uptime := time.Since(st.StartedAt).Round(time.Second)
		detail := fmt.Sprintf("pid %d", st.PID)
		if st.Port > 0 {
			detail += fmt.Sprintf("  :%d", st.Port)
		}
		detail += "  up " + uptime.String()
		fmt.Println(ui.Row(name, 18, ui.StatusLabel(healthStatusWord(health))+ui.Muted.Render("  "+detail)))
	}

	if dirty {
		_ = procmgr.Save(projectDir, state)
	}
	return nil
}

func healthStatusWord(health string) string {
	switch health {
	case "healthy":
		return "OK"
	case "starting":
		return "PENDING"
	default:
		return "OK"
	}
}

func warnUnreachableInfra(cfg *config.Config) {
	if len(cfg.Dependencies) == 0 {
		return
	}
	var unreachable []string
	for _, c := range doctor.CheckInfra(cfg.Dependencies) {
		if c.Status == "UNAVAILABLE" {
			unreachable = append(unreachable, c.Name)
		}
	}
	if len(unreachable) == 0 {
		return
	}
	fmt.Println(ui.Warn.Render("warning:") + " infrastructure dependency unreachable — start it first (`forge infra start <name>` once implemented, or bring it up manually):")
	for _, name := range unreachable {
		fmt.Println("  " + name)
	}
	fmt.Println()
}

func dialOK(addr string, timeout time.Duration) bool {
	conn, err := net.DialTimeout("tcp", addr, timeout)
	if err != nil {
		return false
	}
	conn.Close()
	return true
}
