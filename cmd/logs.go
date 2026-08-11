package cmd

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/Morizz00/forge-cli/internal/procmgr"
	"github.com/Morizz00/forge-cli/internal/ui"
	"github.com/spf13/cobra"
)

var (
	logsFollow bool
	logsSince  string
)

var logsCmd = &cobra.Command{
	Use:   "logs [service]",
	Short: "Stream unified service logs",
	Args:  cobra.MaximumNArgs(1),
	RunE:  runLogs,
}

func init() {
	logsCmd.Flags().BoolVarP(&logsFollow, "follow", "f", false, "keep streaming new log lines")
	logsCmd.Flags().StringVar(&logsSince, "since", "", "only show lines newer than this duration, e.g. 10m")
	rootCmd.AddCommand(logsCmd)
}

func runLogs(cmd *cobra.Command, args []string) error {
	var since time.Duration
	if logsSince != "" {
		d, err := time.ParseDuration(logsSince)
		if err != nil {
			return fmt.Errorf("invalid --since %q: %w", logsSince, err)
		}
		since = d
	}

	logDir := procmgr.LogDir(projectDir)
	var files []string
	if len(args) == 1 {
		path := filepath.Join(logDir, args[0]+".log")
		if _, err := os.Stat(path); err != nil {
			return fmt.Errorf("no log file for service %q — has it been started with `forge up`/`forge start`?", args[0])
		}
		files = []string{path}
	} else {
		entries, err := os.ReadDir(logDir)
		if err != nil {
			fmt.Println(ui.Muted.Render("no logs yet — start a service with `forge up` or `forge start <service>`"))
			return nil
		}
		for _, e := range entries {
			if !e.IsDir() && strings.HasSuffix(e.Name(), ".log") {
				files = append(files, filepath.Join(logDir, e.Name()))
			}
		}
		sort.Strings(files)
		if len(files) == 0 {
			fmt.Println(ui.Muted.Render("no logs yet — start a service with `forge up` or `forge start <service>`"))
			return nil
		}
	}

	var wg sync.WaitGroup
	for _, f := range files {
		wg.Add(1)
		go func(path string) {
			defer wg.Done()
			tailFile(path, since, logsFollow, os.Stdout)
		}(f)
	}
	wg.Wait()
	return nil
}

// tailFile prints path's content newer than `since` (all of it if since is
// zero), then, if follow is set, polls for and prints newly appended
// content until the process is interrupted.
func tailFile(path string, since time.Duration, follow bool, out io.Writer) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()

	var cutoff time.Time
	if since > 0 {
		cutoff = time.Now().Add(-since)
	}

	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 64*1024), 1024*1024)
	for scanner.Scan() {
		line := scanner.Text()
		if !cutoff.IsZero() {
			if t, ok := parseLineTime(line); ok && t.Before(cutoff) {
				continue
			}
		}
		fmt.Fprintln(out, line)
	}

	if !follow {
		return
	}
	offset, _ := f.Seek(0, io.SeekCurrent)
	for {
		time.Sleep(500 * time.Millisecond)
		info, err := os.Stat(path)
		if err != nil {
			return
		}
		if info.Size() <= offset {
			continue
		}
		if _, err := f.Seek(offset, io.SeekStart); err != nil {
			return
		}
		buf := make([]byte, info.Size()-offset)
		n, _ := f.Read(buf)
		out.Write(buf[:n])
		offset += int64(n)
	}
}

// parseLineTime pulls the "HH:MM:SS" timestamp Forge's supervisor prefixes
// every log line with and resolves it against today's date. Same-day only
// — good enough for a local dev log tail.
func parseLineTime(line string) (time.Time, bool) {
	if len(line) < 8 {
		return time.Time{}, false
	}
	t, err := time.Parse("15:04:05", line[:8])
	if err != nil {
		return time.Time{}, false
	}
	now := time.Now()
	return time.Date(now.Year(), now.Month(), now.Day(), t.Hour(), t.Minute(), t.Second(), 0, now.Location()), true
}
