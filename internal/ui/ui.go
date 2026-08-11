// Package ui holds the shared, restrained terminal styling used across
// Forge's commands: a technical, Unix-style look with no gradients or
// heavy ASCII art.
package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

var (
	ColorOK     = lipgloss.Color("2") // green
	ColorWarn   = lipgloss.Color("3") // yellow
	ColorFail   = lipgloss.Color("1") // red
	ColorMuted  = lipgloss.Color("8") // grey
	ColorAccent = lipgloss.Color("6") // cyan

	Title  = lipgloss.NewStyle().Bold(true)
	Muted  = lipgloss.NewStyle().Foreground(ColorMuted)
	Ok     = lipgloss.NewStyle().Foreground(ColorOK).Bold(true)
	Warn   = lipgloss.NewStyle().Foreground(ColorWarn).Bold(true)
	Fail   = lipgloss.NewStyle().Foreground(ColorFail).Bold(true)
	Accent = lipgloss.NewStyle().Foreground(ColorAccent).Bold(true)
)

// Section prints a section header like "RUNTIME" in bold with a blank line
// before it.
func Section(name string) string {
	return "\n" + Title.Render(strings.ToUpper(name))
}

// Row renders a "label ..... value" line, right-padding label to width so
// values line up, matching the README's diagnostic examples.
func Row(label string, width int, value string) string {
	dots := width - len(label)
	if dots < 1 {
		dots = 1
	}
	return fmt.Sprintf("  %s %s %s", label, strings.Repeat(".", dots), value)
}

// StatusLabel renders a status word ("OK", "MISSING", "CONFLICT", ...) in
// the appropriate color.
func StatusLabel(status string) string {
	switch status {
	case "OK", "AVAILABLE", "HEALTHY":
		return Ok.Render(status)
	case "MISSING", "CONFLICT", "FAIL", "OUT OF DATE", "UNHEALTHY":
		return Fail.Render(status)
	case "PENDING", "UNKNOWN":
		return Warn.Render(status)
	default:
		return status
	}
}
