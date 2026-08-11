package cmd

import (
	"fmt"
	"sort"

	"github.com/Morizz00/forge-cli/internal/config"
)

// requireConfig loads forge.toml or returns a clear error pointing at
// `forge init` — used by commands that need a project to already be
// configured (up, down, start, stop, restart, status).
func requireConfig() (*config.Config, error) {
	if !config.Exists(projectDir) {
		return nil, fmt.Errorf("no forge.toml found in %s — run `forge init` first", projectDir)
	}
	return config.Load(projectDir)
}

func sortedServiceNames(services map[string]config.Service) []string {
	names := make([]string, 0, len(services))
	for name := range services {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}
