// Package doctor implements Forge's environment diagnostics: runtime
// versions, infrastructure reachability, port conflicts, required
// environment variables, and basic project health.
package doctor

import (
	"bufio"
	"context"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/Morizz00/forge-cli/internal/config"
)

type Check struct {
	Name      string
	Status    string // OK, MISSING, CONFLICT, AVAILABLE, FAIL, PENDING, UNAVAILABLE
	Detail    string
	Countable bool // whether this check contributes to the health score
}

type Section struct {
	Name   string
	Checks []Check
}

type Report struct {
	Sections []Section
	Health   int // 0-100, -1 if no countable checks
}

type Options struct {
	Root      string
	Languages []string
	Docker    bool
	Cfg       *config.Config // nil if no forge.toml
}

// infraPorts maps a lowercased dependency name — as produced by
// discover.Result.InfraServices — to its conventional default port.
var infraPorts = map[string]int{
	"postgresql": 5432, "redis": 6379, "mysql": 3306,
	"mongodb": 27017, "rabbitmq": 5672, "minio": 9000,
	"elasticsearch": 9200, "kafka": 9092, "memcached": 11211,
}

func Run(opts Options) Report {
	var report Report

	report.Sections = append(report.Sections, Section{Name: "Runtime", Checks: runtimeChecks(opts.Languages, opts.Docker)})

	if opts.Cfg != nil && len(opts.Cfg.Dependencies) > 0 {
		report.Sections = append(report.Sections, Section{Name: "Infrastructure", Checks: infraChecks(opts.Cfg.Dependencies)})
	}
	if opts.Cfg != nil && len(opts.Cfg.Services) > 0 {
		report.Sections = append(report.Sections, Section{Name: "Ports", Checks: portChecks(opts.Cfg.Services)})
	}

	if env := envChecks(opts.Root); len(env) > 0 {
		report.Sections = append(report.Sections, Section{Name: "Environment", Checks: env})
	}

	report.Sections = append(report.Sections, Section{Name: "Project", Checks: projectChecks(opts.Root)})

	ok, total := 0, 0
	for _, s := range report.Sections {
		for _, c := range s.Checks {
			if !c.Countable {
				continue
			}
			total++
			if c.Status == "OK" || c.Status == "AVAILABLE" {
				ok++
			}
		}
	}
	if total == 0 {
		report.Health = -1
	} else {
		report.Health = ok * 100 / total
	}
	return report
}

func runtimeChecks(langs []string, docker bool) []Check {
	want := map[string]bool{}
	for _, l := range langs {
		switch l {
		case "Go":
			want["go"] = true
		case "TypeScript", "JavaScript":
			want["node"] = true
		case "Python":
			want["python"] = true
		case "Rust":
			want["rust"] = true
		}
	}
	var checks []Check
	if want["go"] {
		checks = append(checks, versionCheck("Go", "go", "version"))
	}
	if want["node"] {
		checks = append(checks, versionCheck("Node", "node", "--version"))
	}
	if want["python"] {
		checks = append(checks, pythonCheck())
	}
	if want["rust"] {
		checks = append(checks, versionCheck("Rust", "rustc", "--version"))
	}
	if docker {
		checks = append(checks, versionCheck("Docker", "docker", "--version"))
		checks = append(checks, dockerDaemonCheck())
	}
	return checks
}

func versionCheck(label, bin string, args ...string) Check {
	path, err := exec.LookPath(bin)
	if err != nil {
		return Check{Name: label, Status: "MISSING", Detail: bin + " not found on PATH", Countable: true}
	}
	out, err := exec.Command(path, args...).Output()
	if err != nil {
		return Check{Name: label, Status: "FAIL", Detail: "found but failed to run", Countable: true}
	}
	return Check{Name: label, Status: "OK", Detail: firstLine(string(out)), Countable: true}
}

func pythonCheck() Check {
	for _, bin := range []string{"python3", "python"} {
		if _, err := exec.LookPath(bin); err == nil {
			return versionCheck("Python", bin, "--version")
		}
	}
	return Check{Name: "Python", Status: "MISSING", Detail: "python3/python not found on PATH", Countable: true}
}

func dockerDaemonCheck() Check {
	if _, err := exec.LookPath("docker"); err != nil {
		return Check{Name: "Docker daemon", Status: "MISSING", Detail: "docker CLI not found", Countable: true}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := exec.CommandContext(ctx, "docker", "info").Run(); err != nil {
		return Check{Name: "Docker daemon", Status: "FAIL", Detail: "not reachable — is Docker running?", Countable: true}
	}
	return Check{Name: "Docker daemon", Status: "OK", Detail: "reachable", Countable: true}
}

// CheckInfra dials each enabled dependency's conventional port and
// reports whether it's reachable. Exported so other commands (`forge up`)
// can reuse the same reachability check doctor's Infrastructure section
// runs, without duplicating the port table.
func CheckInfra(deps map[string]bool) []Check {
	return infraChecks(deps)
}

func infraChecks(deps map[string]bool) []Check {
	var names []string
	for name, enabled := range deps {
		if enabled {
			names = append(names, name)
		}
	}
	sort.Strings(names)

	var checks []Check
	for _, name := range names {
		port, known := infraPorts[strings.ToLower(name)]
		if !known {
			checks = append(checks, Check{Name: name, Status: "PENDING", Detail: "unknown default port"})
			continue
		}
		addr := "127.0.0.1:" + strconv.Itoa(port)
		if dialOK(addr, 800*time.Millisecond) {
			checks = append(checks, Check{Name: name, Status: "OK", Detail: ":" + strconv.Itoa(port), Countable: true})
		} else {
			checks = append(checks, Check{Name: name, Status: "UNAVAILABLE", Detail: ":" + strconv.Itoa(port) + " not responding", Countable: true})
		}
	}
	return checks
}

func portChecks(services map[string]config.Service) []Check {
	var names []string
	for name, svc := range services {
		if svc.Port > 0 {
			names = append(names, name)
		}
	}
	sort.Strings(names)

	var checks []Check
	for _, name := range names {
		port := services[name].Port
		addr := "127.0.0.1:" + strconv.Itoa(port)
		if dialOK(addr, 300*time.Millisecond) {
			checks = append(checks, Check{Name: name, Status: "CONFLICT", Detail: ":" + strconv.Itoa(port) + " already in use", Countable: true})
		} else {
			checks = append(checks, Check{Name: name, Status: "AVAILABLE", Detail: ":" + strconv.Itoa(port), Countable: true})
		}
	}
	return checks
}

// CheckEnv reports, for each key found in .env.example (or .env.sample),
// whether it's present in .env or the process environment. Exported so
// `forge env` can reuse the same check doctor's Environment section runs.
func CheckEnv(root string) []Check {
	return envChecks(root)
}

func envChecks(root string) []Check {
	examplePath := ""
	for _, name := range []string{".env.example", ".env.sample"} {
		if _, err := os.Stat(filepath.Join(root, name)); err == nil {
			examplePath = filepath.Join(root, name)
			break
		}
	}
	if examplePath == "" {
		return nil
	}
	required := parseEnvKeys(examplePath)
	if len(required) == 0 {
		return nil
	}

	present := map[string]bool{}
	if data := parseEnvKeys(filepath.Join(root, ".env")); data != nil {
		for _, k := range data {
			present[k] = true
		}
	}
	for _, kv := range os.Environ() {
		if idx := strings.IndexByte(kv, '='); idx > 0 {
			present[kv[:idx]] = true
		}
	}

	var checks []Check
	for _, key := range required {
		if present[key] {
			checks = append(checks, Check{Name: key, Status: "OK", Countable: true})
		} else {
			checks = append(checks, Check{Name: key, Status: "MISSING", Countable: true})
		}
	}
	return checks
}

func parseEnvKeys(path string) []string {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()

	var keys []string
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		idx := strings.IndexByte(line, '=')
		if idx <= 0 {
			continue
		}
		keys = append(keys, strings.TrimSpace(line[:idx]))
	}
	return keys
}

func projectChecks(root string) []Check {
	var checks []Check

	if has(root, "go.mod") {
		if has(root, "go.sum") {
			checks = append(checks, Check{Name: "Go dependencies", Status: "OK", Countable: true})
		} else {
			checks = append(checks, Check{Name: "Go dependencies", Status: "MISSING", Detail: "run `go mod tidy`", Countable: true})
		}
	}
	if has(root, "package.json") {
		if dirExists(filepath.Join(root, "node_modules")) {
			checks = append(checks, Check{Name: "Node dependencies", Status: "OK", Countable: true})
		} else {
			checks = append(checks, Check{Name: "Node dependencies", Status: "MISSING", Detail: "run `npm install`", Countable: true})
		}
	}

	for _, dir := range []string{"migrations", "migration", filepath.Join("db", "migrate"), filepath.Join("db", "migrations")} {
		entries, err := os.ReadDir(filepath.Join(root, dir))
		if err != nil {
			continue
		}
		checks = append(checks, Check{
			Name:   "Migrations",
			Status: "PENDING",
			Detail: strconv.Itoa(len(entries)) + " files found in " + dir + " — connect a database to verify applied state",
		})
		break
	}

	return checks
}

func has(root, name string) bool {
	_, err := os.Stat(filepath.Join(root, name))
	return err == nil
}

func dirExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func dialOK(addr string, timeout time.Duration) bool {
	conn, err := net.DialTimeout("tcp", addr, timeout)
	if err != nil {
		return false
	}
	conn.Close()
	return true
}

func firstLine(s string) string {
	if idx := strings.IndexByte(s, '\n'); idx >= 0 {
		s = s[:idx]
	}
	return strings.TrimSpace(s)
}
