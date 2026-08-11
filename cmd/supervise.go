package cmd

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/Morizz00/forge-cli/internal/envmerge"
	"github.com/spf13/cobra"
)

var (
	superviseName string
	superviseCmd  string
	superviseDir  string
	superviseLog  string
)

// superviseCommand is launched detached by procmgr.Start. It runs the
// service's command, and labels+timestamps every line of its output into
// the service's log file — this is what gives `forge logs` a unified,
// per-service stream instead of raw redirected output.
var superviseCommand = &cobra.Command{
	Use:    "__supervise",
	Hidden: true,
	RunE:   runSupervise,
}

func init() {
	superviseCommand.Flags().StringVar(&superviseName, "name", "", "service name")
	superviseCommand.Flags().StringVar(&superviseCmd, "cmd", "", "shell command to run")
	superviseCommand.Flags().StringVar(&superviseDir, "dir", ".", "working directory")
	superviseCommand.Flags().StringVar(&superviseLog, "log", "", "log file to write to")
	rootCmd.AddCommand(superviseCommand)
}

func runSupervise(cmd *cobra.Command, args []string) error {
	logFile, err := os.OpenFile(superviseLog, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer logFile.Close()

	var mu sync.Mutex
	logLine := func(format string, a ...any) {
		mu.Lock()
		defer mu.Unlock()
		fmt.Fprintf(logFile, "%s  %-10s %s\n", time.Now().Format("15:04:05"), strings.ToUpper(superviseName), fmt.Sprintf(format, a...))
	}

	shell, shellArgs := shellCommand(superviseCmd)
	child := exec.Command(shell, append(shellArgs, superviseCmd)...)
	child.Dir = superviseDir
	child.Env = envmerge.Build(superviseDir)

	stdout, err := child.StdoutPipe()
	if err != nil {
		return err
	}
	stderr, err := child.StderrPipe()
	if err != nil {
		return err
	}

	if err := child.Start(); err != nil {
		logLine("[forge] failed to start: %v", err)
		return err
	}
	logLine("[forge] started (pid %d)", child.Process.Pid)

	var wg sync.WaitGroup
	wg.Add(2)
	pipeLines := func(r io.Reader) {
		defer wg.Done()
		scanner := bufio.NewScanner(r)
		scanner.Buffer(make([]byte, 64*1024), 1024*1024)
		for scanner.Scan() {
			logLine("%s", scanner.Text())
		}
	}
	go pipeLines(stdout)
	go pipeLines(stderr)
	wg.Wait()

	err = child.Wait()
	if err != nil {
		logLine("[forge] exited: %v", err)
	} else {
		logLine("[forge] exited")
	}
	return err
}

func shellCommand(command string) (string, []string) {
	// The command itself is appended by the caller so it's passed as a
	// single argument, not word-split by this function.
	if runtime.GOOS == "windows" {
		return "cmd", []string{"/C"}
	}
	return "sh", []string{"-c"}
}
