// Package envmerge builds the environment Forge injects into services it
// runs (via `up`, `start`, `run`, `exec`): the process environment,
// layered with .env, layered with Forge's local secrets — so a developer
// never has to manually export variables or copy them into their shell.
package envmerge

import (
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/Morizz00/forge-cli/internal/secret"
)

// Build returns the merged environment as a []string suitable for
// exec.Cmd.Env. Precedence, lowest to highest: the current process
// environment, then root/.env, then Forge secrets.
func Build(root string) []string {
	merged := map[string]string{}
	for _, kv := range os.Environ() {
		if i := strings.IndexByte(kv, '='); i > 0 {
			merged[kv[:i]] = kv[i+1:]
		}
	}
	for k, v := range parseDotEnv(filepath.Join(root, ".env")) {
		merged[k] = v
	}
	if store, err := secret.Load(root); err == nil {
		for k, v := range store.Values {
			merged[k] = v
		}
	}

	keys := make([]string, 0, len(merged))
	for k := range merged {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	out := make([]string, 0, len(keys))
	for _, k := range keys {
		out = append(out, k+"="+merged[k])
	}
	return out
}

// Get resolves a single key through the same layering Build uses
// (process env < .env < secrets), without building the full environment.
func Get(root, key string) (string, bool) {
	if store, err := secret.Load(root); err == nil {
		if v, ok := store.Values[key]; ok {
			return v, true
		}
	}
	if v, ok := parseDotEnv(filepath.Join(root, ".env"))[key]; ok {
		return v, true
	}
	if v, ok := os.LookupEnv(key); ok {
		return v, true
	}
	return "", false
}

func parseDotEnv(path string) map[string]string {
	result := map[string]string{}
	data, err := os.ReadFile(path)
	if err != nil {
		return result
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		idx := strings.IndexByte(line, '=')
		if idx <= 0 {
			continue
		}
		key := strings.TrimSpace(line[:idx])
		val := strings.TrimSpace(line[idx+1:])
		val = strings.Trim(val, `"'`)
		result[key] = val
	}
	return result
}
