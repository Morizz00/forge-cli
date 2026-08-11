package procmgr

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/Morizz00/forge-cli/internal/forgedir"
)

// Start launches command under Forge's supervisor (see the __supervise
// hidden command), which timestamps and labels its output into
// LogDir(root)/<name>.log. The supervisor is fully detached — it and the
// command it launches keep running after this process exits. Start
// returns once the supervisor has been launched; it does not wait for
// the underlying command to become healthy.
func Start(root, name, command string, port int) (ServiceState, error) {
	if err := forgedir.Ensure(root); err != nil {
		return ServiceState{}, err
	}
	logPath := filepath.Join(LogDir(root), name+".log")

	exePath, err := os.Executable()
	if err != nil {
		return ServiceState{}, err
	}

	cmd := exec.Command(exePath, "__supervise",
		"--name", name,
		"--cmd", command,
		"--dir", root,
		"--log", logPath,
	)
	cmd.Dir = root
	prepareDetached(cmd)

	if err := cmd.Start(); err != nil {
		return ServiceState{}, fmt.Errorf("starting %s: %w", name, err)
	}

	st := ServiceState{
		Name:      name,
		PID:       cmd.Process.Pid,
		Command:   command,
		Port:      port,
		LogFile:   logPath,
		StartedAt: time.Now(),
	}

	state, err := Load(root)
	if err != nil {
		return st, err
	}
	state.Services[name] = st
	return st, Save(root, state)
}

// Stop kills the supervisor — and transitively the command it launched —
// for the named service, and removes it from state.
func Stop(root, name string) error {
	state, err := Load(root)
	if err != nil {
		return err
	}
	st, ok := state.Services[name]
	if !ok {
		return fmt.Errorf("%s is not running", name)
	}
	if IsAlive(st.PID) {
		if err := killTree(st.PID); err != nil {
			return fmt.Errorf("stopping %s (pid %d): %w", name, st.PID, err)
		}
	}
	delete(state.Services, name)
	return Save(root, state)
}

// StopAll stops every service currently tracked in state and clears it.
func StopAll(root string) ([]string, error) {
	state, err := Load(root)
	if err != nil {
		return nil, err
	}
	var stopped []string
	for name, st := range state.Services {
		if IsAlive(st.PID) {
			_ = killTree(st.PID)
		}
		stopped = append(stopped, name)
	}
	state.Services = map[string]ServiceState{}
	return stopped, Save(root, state)
}

// Kill force-stops an arbitrary PID and its process tree, independent of
// Forge's own state tracking — used by `forge ports free` / `forge
// process inspect` to stop processes Forge didn't start.
func Kill(pid int) error {
	return killTree(pid)
}
