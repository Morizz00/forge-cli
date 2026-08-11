// Package procmgr manages the lifecycle of Forge-run services: starting
// them as detached, log-capturing processes, tracking them in a local
// state file, and stopping them (including any child processes they spawn).
package procmgr

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"github.com/Morizz00/forge-cli/internal/forgedir"
)

const stateFileName = "state.json"

type ServiceState struct {
	Name      string    `json:"name"`
	PID       int       `json:"pid"`
	Command   string    `json:"command"`
	Port      int       `json:"port,omitempty"`
	LogFile   string    `json:"log_file"`
	StartedAt time.Time `json:"started_at"`
}

type State struct {
	Services map[string]ServiceState `json:"services"`
}

// LogDir returns the directory service logs are written to.
func LogDir(root string) string { return forgedir.LogDir(root) }

func statePath(root string) string { return filepath.Join(forgedir.Dir(root), stateFileName) }

// Load reads the state file, returning an empty State if none exists yet.
func Load(root string) (*State, error) {
	data, err := os.ReadFile(statePath(root))
	if os.IsNotExist(err) {
		return &State{Services: map[string]ServiceState{}}, nil
	}
	if err != nil {
		return nil, err
	}
	var s State
	if json.Unmarshal(data, &s) != nil || s.Services == nil {
		s.Services = map[string]ServiceState{}
	}
	return &s, nil
}

// Save writes the state file, creating .forge if needed.
func Save(root string, s *State) error {
	if err := forgedir.Ensure(root); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(statePath(root), data, 0o644)
}
