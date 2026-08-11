// Package portscan enumerates TCP listeners on the local machine and
// resolves the process bound to a given port — the data behind `forge
// ports` and `forge process inspect`. Implementations are OS-specific
// (see portscan_windows.go / portscan_other.go); this file only holds
// the shared type.
package portscan

// Listener describes a single TCP socket in the LISTEN state.
type Listener struct {
	Port int
	PID  int
	Proc string // best-effort process/image name; empty if unresolved
}
