//go:build windows

package portscan

import (
	"os/exec"
	"regexp"
	"strconv"
	"strings"
)

var listenLine = regexp.MustCompile(`^\s*TCP6?\s+\S+:(\d+)\s+\S+\s+LISTENING\s+(\d+)\s*$`)

// List shells out to `netstat -ano` (available without elevation on every
// Windows install) and cross-references PIDs against `tasklist` to name
// the owning process.
func List() ([]Listener, error) {
	out, err := exec.Command("netstat", "-ano", "-p", "TCP").Output()
	if err != nil {
		return nil, err
	}
	names := tasklistMap()

	var listeners []Listener
	for _, line := range strings.Split(string(out), "\n") {
		m := listenLine.FindStringSubmatch(strings.TrimRight(line, "\r"))
		if m == nil {
			continue
		}
		port, _ := strconv.Atoi(m[1])
		pid, _ := strconv.Atoi(m[2])
		listeners = append(listeners, Listener{Port: port, PID: pid, Proc: names[pid]})
	}
	return listeners, nil
}

// ProcessName resolves a PID to its image name via `tasklist`.
func ProcessName(pid int) string {
	return tasklistMap()[pid]
}

func tasklistMap() map[int]string {
	out, err := exec.Command("tasklist", "/FO", "CSV", "/NH").Output()
	m := map[int]string{}
	if err != nil {
		return m
	}
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		fields := splitCSV(line)
		if len(fields) < 2 {
			continue
		}
		pid, err := strconv.Atoi(fields[1])
		if err != nil {
			continue
		}
		m[pid] = fields[0]
	}
	return m
}

func splitCSV(line string) []string {
	var out []string
	for _, f := range strings.Split(line, ",") {
		out = append(out, strings.Trim(f, "\" "))
	}
	return out
}
