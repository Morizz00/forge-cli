//go:build !windows

package portscan

import (
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
)

var listenLine = regexp.MustCompile(`LISTEN\S*\s+\S+\s+\S+\s+\S*:(\d+)\s+\S+.*?users:\(\("([^"]+)",pid=(\d+)`)

// List shells out to `ss -tlnp`, the standard modern-Linux tool for
// listing listening sockets with owning PIDs.
func List() ([]Listener, error) {
	out, err := exec.Command("ss", "-tlnp").Output()
	if err != nil {
		return nil, fmt.Errorf("listing ports (requires `ss`): %w", err)
	}
	var listeners []Listener
	for _, line := range strings.Split(string(out), "\n") {
		m := listenLine.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		port, _ := strconv.Atoi(m[1])
		pid, _ := strconv.Atoi(m[3])
		listeners = append(listeners, Listener{Port: port, PID: pid, Proc: m[2]})
	}
	return listeners, nil
}

// ProcessName resolves a PID's command name via /proc, when available.
func ProcessName(pid int) string {
	data, err := os.ReadFile(fmt.Sprintf("/proc/%d/comm", pid))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(data))
}
