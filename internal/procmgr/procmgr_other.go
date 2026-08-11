//go:build !windows

package procmgr

import (
	"os/exec"
	"syscall"
)

// prepareDetached makes the supervisor process the leader of a new
// process group. Its shell child inherits that group, so killTree can
// terminate the whole tree with a single group-wide signal.
func prepareDetached(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
}

func killTree(pid int) error {
	return syscall.Kill(-pid, syscall.SIGKILL)
}

func IsAlive(pid int) bool {
	return syscall.Kill(pid, 0) == nil
}
