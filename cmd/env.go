package cmd

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/Morizz00/forge-cli/internal/doctor"
	"github.com/Morizz00/forge-cli/internal/ui"
	"github.com/spf13/cobra"
)

var envCmd = &cobra.Command{
	Use:   "env",
	Short: "Inspect required environment variables",
	RunE:  runEnvCheck,
}

var envCheckCmd = &cobra.Command{
	Use:   "check",
	Short: "Check required variables are present",
	RunE:  runEnvCheck,
}

var envDiffCmd = &cobra.Command{
	Use:   "diff",
	Short: "Diff .env against .env.example",
	RunE:  runEnvDiff,
}

var envExampleCmd = &cobra.Command{
	Use:   "example",
	Short: "Generate .env.example from .env",
	RunE:  runEnvExample,
}

func init() {
	envCmd.AddCommand(envCheckCmd, envDiffCmd, envExampleCmd)
	rootCmd.AddCommand(envCmd)
}

func runEnvCheck(cmd *cobra.Command, args []string) error {
	checks := doctor.CheckEnv(projectDir)
	if len(checks) == 0 {
		fmt.Println(ui.Muted.Render("no .env.example found — nothing to check"))
		return nil
	}
	fmt.Println(ui.Section("Required variables"))
	for _, c := range checks {
		word := "present"
		rendered := ui.Ok.Render(word)
		if c.Status != "OK" {
			rendered = ui.Fail.Render("missing")
		}
		fmt.Println(ui.Row(c.Name, 20, rendered))
	}
	return nil
}

func runEnvDiff(cmd *cobra.Command, args []string) error {
	examplePath := findEnvExample(projectDir)
	if examplePath == "" {
		return fmt.Errorf("no .env.example found in %s", projectDir)
	}
	exampleKeys := envKeySet(examplePath)
	envKeys := envKeySet(filepath.Join(projectDir, ".env"))

	var missing, undocumented []string
	for k := range exampleKeys {
		if !envKeys[k] {
			missing = append(missing, k)
		}
	}
	for k := range envKeys {
		if !exampleKeys[k] {
			undocumented = append(undocumented, k)
		}
	}
	sort.Strings(missing)
	sort.Strings(undocumented)

	if len(missing) == 0 && len(undocumented) == 0 {
		fmt.Println(ui.Ok.Render("in sync") + ui.Muted.Render("  .env matches .env.example"))
		return nil
	}
	if len(missing) > 0 {
		fmt.Println(ui.Section("Missing from .env"))
		for _, k := range missing {
			fmt.Println("  " + k)
		}
	}
	if len(undocumented) > 0 {
		fmt.Println(ui.Section("In .env but not .env.example"))
		for _, k := range undocumented {
			fmt.Println("  " + k)
		}
	}
	return nil
}

func runEnvExample(cmd *cobra.Command, args []string) error {
	envPath := filepath.Join(projectDir, ".env")
	envKeys := envKeySet(envPath)
	if len(envKeys) == 0 {
		return fmt.Errorf("no .env found in %s to derive keys from", projectDir)
	}

	examplePath := filepath.Join(projectDir, ".env.example")
	existing := envKeySet(examplePath)

	added := 0
	var lines []string
	for _, k := range sortedKeys(envKeys) {
		if existing[k] {
			continue
		}
		lines = append(lines, k+"=")
		added++
	}
	if added == 0 {
		fmt.Println(ui.Muted.Render(".env.example already covers every key in .env"))
		return nil
	}

	f, err := os.OpenFile(examplePath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	if _, err := f.WriteString(strings.Join(lines, "\n") + "\n"); err != nil {
		return err
	}
	fmt.Println(ui.Ok.Render("updated") + ui.Muted.Render(fmt.Sprintf("  added %d key(s) to .env.example", added)))
	return nil
}

func findEnvExample(root string) string {
	for _, name := range []string{".env.example", ".env.sample"} {
		p := filepath.Join(root, name)
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return ""
}

func envKeySet(path string) map[string]bool {
	keys := map[string]bool{}
	f, err := os.Open(path)
	if err != nil {
		return keys
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		idx := strings.IndexByte(line, '=')
		if idx <= 0 {
			continue
		}
		keys[strings.TrimSpace(line[:idx])] = true
	}
	return keys
}

func sortedKeys(m map[string]bool) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
