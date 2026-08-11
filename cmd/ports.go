package cmd

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"

	"github.com/Morizz00/forge-cli/internal/config"
	"github.com/Morizz00/forge-cli/internal/portscan"
	"github.com/Morizz00/forge-cli/internal/procmgr"
	"github.com/Morizz00/forge-cli/internal/ui"
	"github.com/spf13/cobra"
)

var portsForce bool

var portsCmd = &cobra.Command{
	Use:   "ports",
	Short: "List ports in use and the processes bound to them",
	RunE:  runPorts,
}

var portsInspectCmd = &cobra.Command{
	Use:   "inspect <port>",
	Short: "Inspect what's bound to a port",
	Args:  cobra.ExactArgs(1),
	RunE:  runPortsInspect,
}

var portsFreeCmd = &cobra.Command{
	Use:   "free <port>",
	Short: "Terminate the process bound to a port",
	Args:  cobra.ExactArgs(1),
	RunE:  runPortsFree,
}

var processCmd = &cobra.Command{
	Use:   "process",
	Short: "Inspect running processes",
}

var processInspectCmd = &cobra.Command{
	Use:   "inspect <pid>",
	Short: "Inspect a running process",
	Args:  cobra.ExactArgs(1),
	RunE:  runProcessInspect,
}

func init() {
	portsFreeCmd.Flags().BoolVar(&portsForce, "force", false, "skip the confirmation prompt")
	portsCmd.AddCommand(portsInspectCmd, portsFreeCmd)
	processCmd.AddCommand(processInspectCmd)
	rootCmd.AddCommand(portsCmd, processCmd)
}

func runPorts(cmd *cobra.Command, args []string) error {
	listeners, err := portscan.List()
	if err != nil {
		return err
	}
	if len(listeners) == 0 {
		fmt.Println(ui.Muted.Render("no listening TCP ports found"))
		return nil
	}
	sort.Slice(listeners, func(i, j int) bool { return listeners[i].Port < listeners[j].Port })

	serviceByPort := map[int]string{}
	if cfg, _ := config.Load(projectDir); cfg != nil {
		for name, svc := range cfg.Services {
			if svc.Port > 0 {
				serviceByPort[svc.Port] = name
			}
		}
	}

	fmt.Println(ui.Row("PORT", 8, "PID       PROCESS              SERVICE"))
	for _, l := range listeners {
		proc := l.Proc
		if proc == "" {
			proc = "?"
		}
		svc := serviceByPort[l.Port]
		fmt.Printf("  %-8d%-10d%-21s%s\n", l.Port, l.PID, proc, svc)
	}
	return nil
}

func runPortsInspect(cmd *cobra.Command, args []string) error {
	port, err := strconv.Atoi(args[0])
	if err != nil {
		return fmt.Errorf("invalid port %q", args[0])
	}
	listeners, err := portscan.List()
	if err != nil {
		return err
	}
	found := false
	for _, l := range listeners {
		if l.Port != port {
			continue
		}
		found = true
		fmt.Println(ui.Section(fmt.Sprintf("Port %d", port)))
		fmt.Println(ui.Row("PID", 12, strconv.Itoa(l.PID)))
		fmt.Println(ui.Row("Process", 12, l.Proc))
	}
	if !found {
		fmt.Println(ui.Muted.Render(fmt.Sprintf("nothing is listening on :%d", port)))
	}
	return nil
}

func runPortsFree(cmd *cobra.Command, args []string) error {
	port, err := strconv.Atoi(args[0])
	if err != nil {
		return fmt.Errorf("invalid port %q", args[0])
	}
	listeners, err := portscan.List()
	if err != nil {
		return err
	}
	var target *portscan.Listener
	for i := range listeners {
		if listeners[i].Port == port {
			target = &listeners[i]
			break
		}
	}
	if target == nil {
		fmt.Println(ui.Muted.Render(fmt.Sprintf("nothing is listening on :%d", port)))
		return nil
	}

	proc := target.Proc
	if proc == "" {
		proc = "unknown"
	}
	if !portsForce && !confirm(fmt.Sprintf("Kill process %d (%s) on port %d? [y/N] ", target.PID, proc, port)) {
		fmt.Println(ui.Muted.Render("cancelled"))
		return nil
	}
	if err := procmgr.Kill(target.PID); err != nil {
		return fmt.Errorf("killing pid %d: %w", target.PID, err)
	}
	fmt.Println(ui.Ok.Render("killed") + ui.Muted.Render(fmt.Sprintf("  pid %d, freed :%d", target.PID, port)))
	return nil
}

func runProcessInspect(cmd *cobra.Command, args []string) error {
	pid, err := strconv.Atoi(args[0])
	if err != nil {
		return fmt.Errorf("invalid pid %q", args[0])
	}
	name := portscan.ProcessName(pid)
	if name == "" {
		fmt.Println(ui.Muted.Render(fmt.Sprintf("no process found with pid %d", pid)))
		return nil
	}
	fmt.Println(ui.Section(fmt.Sprintf("Process %d", pid)))
	fmt.Println(ui.Row("Name", 12, name))

	listeners, err := portscan.List()
	if err == nil {
		var ports []string
		for _, l := range listeners {
			if l.PID == pid {
				ports = append(ports, ":"+strconv.Itoa(l.Port))
			}
		}
		if len(ports) > 0 {
			fmt.Println(ui.Row("Ports", 12, strings.Join(ports, ", ")))
		}
	}
	return nil
}

func confirm(prompt string) bool {
	fmt.Print(prompt)
	reader := bufio.NewReader(os.Stdin)
	line, _ := reader.ReadString('\n')
	line = strings.TrimSpace(strings.ToLower(line))
	return line == "y" || line == "yes"
}
