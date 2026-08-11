// Package scaffold generates new, runnable projects from Forge's
// built-in templates — the data behind `forge new`.
package scaffold

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

type Options struct {
	Type   string // "api", "service", "monorepo"
	Name   string
	Dir    string // parent directory the project is created inside
	Module string // Go module path; defaults to Name
}

// Names lists the known template types, sorted.
func Names() []string {
	keys := make([]string, 0, len(templates))
	for k := range templates {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// New creates opts.Name inside opts.Dir from the named template and
// returns the created project's path. The target directory must not
// already exist.
func New(opts Options) (string, error) {
	build, ok := templates[opts.Type]
	if !ok {
		return "", fmt.Errorf("unknown template %q (known: %v)", opts.Type, Names())
	}
	if opts.Module == "" {
		opts.Module = opts.Name
	}

	root := filepath.Join(opts.Dir, opts.Name)
	if _, err := os.Stat(root); err == nil {
		return "", fmt.Errorf("%s already exists", root)
	}

	files := build(opts)
	for relPath, content := range files {
		full := filepath.Join(root, relPath)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			return "", err
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			return "", err
		}
	}
	return root, nil
}

var templates = map[string]func(Options) map[string]string{
	"api":      serviceTemplate,
	"service":  serviceTemplate,
	"monorepo": monorepoTemplate,
}
