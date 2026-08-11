package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Morizz00/forge-cli/internal/config"
	"github.com/Morizz00/forge-cli/internal/discover"
	"github.com/Morizz00/forge-cli/internal/doctor"
	"github.com/Morizz00/forge-cli/internal/ui"
	"github.com/spf13/cobra"
)

var doctorFix bool

var doctorCmd = &cobra.Command{
	Use:   "doctor",
	Short: "Check the environment for problems",
	Long: `doctor checks runtimes, infrastructure reachability, port conflicts,
required environment variables, and basic project health, then reports
an overall score.`,
	RunE: runDoctor,
}

func init() {
	doctorCmd.Flags().BoolVar(&doctorFix, "fix", false, "apply safe, deterministic fixes (currently: fill in missing .env keys from .env.example)")
	rootCmd.AddCommand(doctorCmd)
}

func runDoctor(cmd *cobra.Command, args []string) error {
	var cfg *config.Config
	if config.Exists(projectDir) {
		loaded, err := config.Load(projectDir)
		if err != nil {
			return fmt.Errorf("forge.toml is invalid: %w", err)
		}
		cfg = loaded
	}
	// cfg stays nil if there's no forge.toml — doctor degrades gracefully

	var langs []string
	var dockerDetected bool
	if cfg == nil {
		res, err := discover.Scan(projectDir)
		if err != nil {
			return fmt.Errorf("scanning workspace: %w", err)
		}
		for _, l := range res.Languages {
			langs = append(langs, l.Name)
		}
		dockerDetected = res.Docker
	} else {
		for _, s := range cfg.Services {
			if s.Lang != "" {
				langs = append(langs, s.Lang)
			}
		}
		dockerDetected = len(cfg.Dependencies) > 0
	}

	if doctorFix {
		fixed := fixMissingEnv(projectDir)
		if fixed > 0 {
			fmt.Println(ui.Ok.Render(fmt.Sprintf("fixed: added %d missing key(s) to .env from .env.example", fixed)))
		} else {
			fmt.Println(ui.Muted.Render("nothing to fix"))
		}
	}

	report := doctor.Run(doctor.Options{
		Root:      projectDir,
		Languages: langs,
		Docker:    dockerDetected,
		Cfg:       cfg,
	})

	fmt.Println(ui.Title.Render("FORGE DOCTOR"))
	for _, section := range report.Sections {
		if len(section.Checks) == 0 {
			continue
		}
		fmt.Println(ui.Section(section.Name))
		for _, c := range section.Checks {
			label := c.Detail
			if label == "" {
				label = ui.StatusLabel(c.Status)
			} else {
				label = ui.StatusLabel(c.Status) + "  " + ui.Muted.Render(c.Detail)
			}
			fmt.Println(ui.Row(c.Name, 20, label))
		}
	}

	fmt.Println()
	if report.Health < 0 {
		fmt.Println(ui.Muted.Render("Health: n/a (nothing to check — run `forge init` first)"))
	} else {
		fmt.Printf("Health: %s\n", healthLabel(report.Health))
	}
	return nil
}

func healthLabel(pct int) string {
	s := fmt.Sprintf("%d%%", pct)
	switch {
	case pct >= 90:
		return ui.Ok.Render(s)
	case pct >= 60:
		return ui.Warn.Render(s)
	default:
		return ui.Fail.Render(s)
	}
}

// fixMissingEnv appends keys present in .env.example but missing from .env,
// creating .env if necessary. It never overwrites an existing value.
func fixMissingEnv(root string) int {
	examplePath := filepath.Join(root, ".env.example")
	data, err := os.ReadFile(examplePath)
	if err != nil {
		return 0
	}

	existing := map[string]bool{}
	envPath := filepath.Join(root, ".env")
	if raw, err := os.ReadFile(envPath); err == nil {
		for _, line := range strings.Split(string(raw), "\n") {
			line = strings.TrimSpace(line)
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			if idx := strings.IndexByte(line, '='); idx > 0 {
				existing[strings.TrimSpace(line[:idx])] = true
			}
		}
	}

	var toAdd []string
	for _, line := range strings.Split(string(data), "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		idx := strings.IndexByte(trimmed, '=')
		if idx <= 0 {
			continue
		}
		key := strings.TrimSpace(trimmed[:idx])
		if !existing[key] {
			toAdd = append(toAdd, line)
		}
	}
	if len(toAdd) == 0 {
		return 0
	}

	f, err := os.OpenFile(envPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return 0
	}
	defer f.Close()
	if _, err := f.WriteString("\n" + strings.Join(toAdd, "\n") + "\n"); err != nil {
		return 0
	}
	return len(toAdd)
}
