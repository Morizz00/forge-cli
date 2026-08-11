//go:build windows

package procmgr

import (
	"os/exec"
	"strconv"
	"strings"
)

// prepareDetached is a no-op on Windows: a child process already outlives
// its parent by default, so no special process-group setup is needed to
// start it. killTree below relies on Windows' own parent/child PID
// bookkeeping instead of process groups.
func prepareDetached(cmd *exec.Cmd) {}

func killTree(pid int) error {
	return exec.Command("taskkill", "/PID", strconv.Itoa(pid), "/T", "/F").Run()
}

func IsAlive(pid int) bool {
	out, err := exec.Command("tasklist", "/FI", "PID eq "+strconv.Itoa(pid), "/FO", "CSV", "/NH").Output()
	if err != nil {
		return false
	}
	return strings.Contains(string(out), "\""+strconv.Itoa(pid)+"\"")
}
