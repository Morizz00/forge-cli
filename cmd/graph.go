package cmd

import (
	"fmt"
	"sort"
	"strings"

	"github.com/Morizz00/forge-cli/internal/depgraph"
	"github.com/Morizz00/forge-cli/internal/ui"
	"github.com/spf13/cobra"
)

var graphCmd = &cobra.Command{
	Use:   "graph",
	Short: "Visualize the service dependency graph",
	RunE:  runGraph,
}

func init() {
	rootCmd.AddCommand(graphCmd)
}

func runGraph(cmd *cobra.Command, args []string) error {
	cfg, err := requireConfig()
	if err != nil {
		return err
	}

	if len(cfg.Dependencies) > 0 {
		fmt.Println(ui.Section("Infrastructure"))
		for _, name := range sortedDepNames(cfg.Dependencies) {
			fmt.Println("  " + name)
		}
	}

	if len(cfg.Services) == 0 {
		fmt.Println(ui.Muted.Render("\nno services configured"))
		return nil
	}

	fmt.Println(ui.Section("Services"))
	for _, name := range sortedServiceNames(cfg.Services) {
		fmt.Println("  " + name)
		for _, dep := range cfg.Services[name].DependsOn {
			fmt.Println("    -> " + dep)
		}
	}

	order, ok := depgraph.TopoSort(cfg.Services)
	fmt.Println(ui.Section("Startup order"))
	fmt.Println("  " + strings.Join(order, "  ->  "))
	if !ok {
		fmt.Println(ui.Warn.Render("\n  warning:") + " circular depends_on detected — order falls back to alphabetical for the affected services")
	}
	return nil
}

func sortedDepNames(deps map[string]bool) []string {
	var names []string
	for n, enabled := range deps {
		if enabled {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	return names
}
