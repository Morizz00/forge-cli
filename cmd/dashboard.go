package cmd

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/Morizz00/forge-cli/internal/config"
	"github.com/Morizz00/forge-cli/internal/procmgr"
	"github.com/Morizz00/forge-cli/internal/ui"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"
)

var dashboardCmd = &cobra.Command{
	Use:   "dashboard",
	Short: "Open the interactive workspace dashboard",
	RunE:  runDashboard,
}

func init() {
	rootCmd.AddCommand(dashboardCmd)
}

func runDashboard(cmd *cobra.Command, args []string) error {
	if _, err := requireConfig(); err != nil {
		return err
	}
	p := tea.NewProgram(newDashboardModel(projectDir), tea.WithAltScreen())
	_, err := p.Run()
	return err
}

type dashRow struct {
	Name   string
	Status string // healthy, running, starting, stopped, crashed
	PID    int
	Port   int
	Uptime time.Duration
}

type dashModel struct {
	root       string
	rows       []dashRow
	cursor     int
	recent     []string
	err        error
	restarting string
	width      int
}

type dashTickMsg time.Time
type dashRefreshMsg struct {
	rows   []dashRow
	recent []string
	err    error
}
type dashRestartDoneMsg struct{ name string }

func newDashboardModel(root string) dashModel {
	return dashModel{root: root}
}

func (m dashModel) Init() tea.Cmd {
	return tea.Batch(dashRefreshCmd(m.root), dashTickCmd())
}

func dashTickCmd() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg { return dashTickMsg(t) })
}

func dashRefreshCmd(root string) tea.Cmd {
	return func() tea.Msg {
		rows, err := loadDashRows(root)
		recent := loadRecentLines(root, 10)
		return dashRefreshMsg{rows: rows, recent: recent, err: err}
	}
}

func dashRestartCmd(root, name string) tea.Cmd {
	return func() tea.Msg {
		_ = procmgr.Stop(root, name)
		if cfg, err := config.Load(root); err == nil {
			if svc, ok := cfg.Services[name]; ok {
				_, _ = procmgr.Start(root, name, svc.Command, svc.Port)
			}
		}
		return dashRestartDoneMsg{name: name}
	}
}

func (m dashModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		return m, nil

	case dashTickMsg:
		return m, tea.Batch(dashRefreshCmd(m.root), dashTickCmd())

	case dashRefreshMsg:
		m.rows = msg.rows
		m.recent = msg.recent
		m.err = msg.err
		if m.cursor >= len(m.rows) {
			m.cursor = maxInt(0, len(m.rows)-1)
		}
		return m, nil

	case dashRestartDoneMsg:
		m.restarting = ""
		return m, dashRefreshCmd(m.root)

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.rows)-1 {
				m.cursor++
			}
		case "r":
			if len(m.rows) > 0 && m.restarting == "" {
				name := m.rows[m.cursor].Name
				m.restarting = name
				return m, dashRestartCmd(m.root, name)
			}
		}
	}
	return m, nil
}

var (
	dashHeader   = lipgloss.NewStyle().Bold(true)
	dashSelected = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("6"))
	dashHelp     = lipgloss.NewStyle().Foreground(ui.ColorMuted)
	dashDotOK    = lipgloss.NewStyle().Foreground(ui.ColorOK)
	dashDotWarn  = lipgloss.NewStyle().Foreground(ui.ColorWarn)
	dashDotFail  = lipgloss.NewStyle().Foreground(ui.ColorFail)
)

func (m dashModel) View() string {
	var out string

	title := "FORGE"
	state := "WORKSPACE READY"
	healthy := 0
	for _, r := range m.rows {
		if r.Status == "healthy" || r.Status == "running" {
			healthy++
		}
	}
	if len(m.rows) > 0 && healthy < len(m.rows) {
		state = fmt.Sprintf("%d/%d SERVICES UP", healthy, len(m.rows))
	}
	out += dashHeader.Render(title) + "   " + ui.Muted.Render(state) + "\n\n"

	out += dashHeader.Render("SERVICES") + "\n"
	if len(m.rows) == 0 {
		out += ui.Muted.Render("  no services configured\n")
	}
	for i, r := range m.rows {
		cursor := "  "
		if i == m.cursor {
			cursor = dashSelected.Render("› ")
		}
		dot := statusDot(r.Status)
		name := r.Name
		if i == m.cursor {
			name = dashSelected.Render(name)
		}
		detail := r.Status
		if r.Name == m.restarting {
			detail = "restarting"
		}
		portStr := ""
		if r.Port > 0 {
			portStr = fmt.Sprintf(":%d", r.Port)
		}
		pidStr := ""
		if r.PID > 0 {
			pidStr = fmt.Sprintf("pid %d", r.PID)
			if r.Uptime > 0 {
				pidStr += "  up " + r.Uptime.String()
			}
		}
		out += fmt.Sprintf("%s%s %-16s %-9s %-8s %s\n", cursor, dot, name, detail, portStr, ui.Muted.Render(pidStr))
	}

	if len(m.recent) > 0 {
		out += "\n" + dashHeader.Render("RECENT") + "\n"
		for _, line := range m.recent {
			out += "  " + ui.Muted.Render(line) + "\n"
		}
	}

	if m.err != nil {
		out += "\n" + ui.Fail.Render("error: "+m.err.Error()) + "\n"
	}

	out += "\n" + dashHelp.Render("↑↓ navigate    r restart    q quit")
	return out
}

func statusDot(status string) string {
	switch status {
	case "healthy", "running":
		return dashDotOK.Render("●")
	case "starting":
		return dashDotWarn.Render("●")
	case "crashed":
		return dashDotFail.Render("●")
	default:
		return ui.Muted.Render("●")
	}
}

func loadDashRows(root string) ([]dashRow, error) {
	cfg, _ := config.Load(root)
	state, err := procmgr.Load(root)
	if err != nil {
		return nil, err
	}

	names := map[string]bool{}
	for n := range state.Services {
		names[n] = true
	}
	if cfg != nil {
		for n := range cfg.Services {
			names[n] = true
		}
	}
	sorted := make([]string, 0, len(names))
	for n := range names {
		sorted = append(sorted, n)
	}
	sort.Strings(sorted)

	rows := make([]dashRow, 0, len(sorted))
	for _, name := range sorted {
		st, running := state.Services[name]
		if !running {
			rows = append(rows, dashRow{Name: name, Status: "stopped"})
			continue
		}
		if !procmgr.IsAlive(st.PID) {
			rows = append(rows, dashRow{Name: name, Status: "crashed", PID: st.PID})
			continue
		}
		status := "running"
		if st.Port > 0 {
			if dialOK(fmt.Sprintf("127.0.0.1:%d", st.Port), 250*time.Millisecond) {
				status = "healthy"
			} else {
				status = "starting"
			}
		}
		rows = append(rows, dashRow{
			Name:   name,
			Status: status,
			PID:    st.PID,
			Port:   st.Port,
			Uptime: time.Since(st.StartedAt).Round(time.Second),
		})
	}
	return rows, nil
}

// loadRecentLines tails the last n lines across every service log file,
// each already labeled by the supervisor, and returns the most recent n
// overall (approximate ordering — good enough for a live glance panel).
func loadRecentLines(root string, n int) []string {
	logDir := procmgr.LogDir(root)
	entries, err := os.ReadDir(logDir)
	if err != nil {
		return nil
	}
	var all []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		lines := lastLines(filepath.Join(logDir, e.Name()), n)
		all = append(all, lines...)
	}
	sort.Strings(all) // lines are "HH:MM:SS  NAME  ...", so this sorts roughly chronologically
	if len(all) > n {
		all = all[len(all)-n:]
	}
	return all
}

func lastLines(path string, n int) []string {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()

	var lines []string
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 64*1024), 1024*1024)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
		if len(lines) > n {
			lines = lines[1:]
		}
	}
	return lines
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
