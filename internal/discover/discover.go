// Package discover scans an existing project directory and builds an
// internal representation of the languages, package managers, services,
// infrastructure, environment files, and migration system it finds —
// the data behind `forge init`.
package discover

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

var skipDirs = map[string]bool{
	".git": true, "node_modules": true, "vendor": true, ".venv": true,
	"venv": true, "__pycache__": true, "dist": true, "build": true,
	"target": true, ".next": true, "bin": true, "obj": true,
	".idea": true, ".vscode": true, ".cache": true, "coverage": true,
	".terraform": true,
}

var extLang = map[string]string{
	".go": "Go", ".py": "Python", ".ts": "TypeScript", ".tsx": "TypeScript",
	".js": "JavaScript", ".jsx": "JavaScript", ".mjs": "JavaScript", ".cjs": "JavaScript",
	".rs": "Rust", ".java": "Java", ".rb": "Ruby", ".php": "PHP",
	".cs": "C#", ".cpp": "C++", ".cc": "C++", ".cxx": "C++", ".c": "C",
}

var infraImages = []struct {
	match []string
	name  string
}{
	{[]string{"postgres", "postgis", "timescale"}, "PostgreSQL"},
	{[]string{"redis"}, "Redis"},
	{[]string{"mysql", "mariadb"}, "MySQL"},
	{[]string{"mongo"}, "MongoDB"},
	{[]string{"rabbitmq"}, "RabbitMQ"},
	{[]string{"minio"}, "MinIO"},
	{[]string{"elasticsearch", "opensearch"}, "Elasticsearch"},
	{[]string{"kafka"}, "Kafka"},
	{[]string{"memcached"}, "Memcached"},
}

const maxScanFiles = 30000

type LangCount struct {
	Name  string
	Count int
}

type Service struct {
	Name    string
	Command string
	Port    int
	Lang    string
	Source  string // "compose", "cmd", ...
}

type Result struct {
	Root          string
	ProjectName   string
	FileCount     int
	Languages     []LangCount
	PkgManagers   []string
	Docker        bool
	DockerFile    bool
	ComposeFile   string
	InfraServices []string
	AppServices   []Service
	EnvFiles      []string
	MigrationDir  string
	MigrationCnt  int
}

// Scan walks root and builds a Result describing the project found there.
func Scan(root string) (*Result, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}

	res := &Result{Root: root, ProjectName: filepath.Base(root)}
	langCounts := map[string]int{}

	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil // best-effort scan; skip unreadable entries
		}
		if d.IsDir() {
			if path != root && skipDirs[d.Name()] {
				return filepath.SkipDir
			}
			return nil
		}
		if res.FileCount >= maxScanFiles {
			return filepath.SkipAll
		}
		res.FileCount++
		if lang, ok := extLang[strings.ToLower(filepath.Ext(path))]; ok {
			langCounts[lang]++
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	for name, count := range langCounts {
		res.Languages = append(res.Languages, LangCount{Name: name, Count: count})
	}
	sort.Slice(res.Languages, func(i, j int) bool {
		return res.Languages[i].Count > res.Languages[j].Count
	})

	res.PkgManagers = detectPackageManagers(root)
	detectProjectName(root, res)
	detectDocker(root, res)
	res.EnvFiles = detectEnvFiles(root)
	res.MigrationDir, res.MigrationCnt = detectMigrations(root)
	res.AppServices = append(res.AppServices, detectCmdServices(root)...)

	return res, nil
}

func has(root string, name string) bool {
	_, err := os.Stat(filepath.Join(root, name))
	return err == nil
}

func detectPackageManagers(root string) []string {
	var out []string
	checks := []struct {
		file string
		name string
	}{
		{"go.mod", "go modules"},
		{"package-lock.json", "npm"},
		{"yarn.lock", "yarn"},
		{"pnpm-lock.yaml", "pnpm"},
		{"requirements.txt", "pip"},
		{"Pipfile", "pipenv"},
		{"poetry.lock", "poetry"},
		{"Cargo.toml", "cargo"},
		{"pom.xml", "maven"},
		{"build.gradle", "gradle"},
		{"build.gradle.kts", "gradle"},
		{"Gemfile", "bundler"},
		{"composer.json", "composer"},
	}
	for _, c := range checks {
		if has(root, c.file) {
			out = append(out, c.name)
		}
	}
	return out
}

func detectProjectName(root string, res *Result) {
	if data, err := os.ReadFile(filepath.Join(root, "go.mod")); err == nil {
		lines := strings.Split(string(data), "\n")
		if len(lines) > 0 && strings.HasPrefix(lines[0], "module ") {
			mod := strings.TrimSpace(strings.TrimPrefix(lines[0], "module "))
			parts := strings.Split(mod, "/")
			res.ProjectName = parts[len(parts)-1]
			return
		}
	}
	if data, err := os.ReadFile(filepath.Join(root, "package.json")); err == nil {
		var pkg struct {
			Name string `json:"name"`
		}
		if json.Unmarshal(data, &pkg) == nil && pkg.Name != "" {
			res.ProjectName = pkg.Name
		}
	}
}

func detectDocker(root string, res *Result) {
	res.DockerFile = has(root, "Dockerfile")
	for _, name := range []string{"docker-compose.yml", "docker-compose.yaml", "compose.yml", "compose.yaml"} {
		if has(root, name) {
			res.ComposeFile = name
			break
		}
	}
	res.Docker = res.DockerFile || res.ComposeFile != ""
	if res.ComposeFile == "" {
		return
	}

	data, err := os.ReadFile(filepath.Join(root, res.ComposeFile))
	if err != nil {
		return
	}
	var doc map[string]interface{}
	if yaml.Unmarshal(data, &doc) != nil {
		return
	}
	services, _ := doc["services"].(map[string]interface{})
	infraSeen := map[string]bool{}

	for svcName, raw := range services {
		svc, _ := raw.(map[string]interface{})
		if svc == nil {
			continue
		}
		image, _ := svc["image"].(string)
		if infraName := matchInfraImage(image); infraName != "" {
			if !infraSeen[infraName] {
				infraSeen[infraName] = true
				res.InfraServices = append(res.InfraServices, infraName)
			}
			continue
		}
		port := firstComposePort(svc["ports"])
		res.AppServices = append(res.AppServices, Service{
			Name:    svcName,
			Command: "docker compose up " + svcName,
			Port:    port,
			Lang:    "Docker",
			Source:  "compose",
		})
	}
	sort.Strings(res.InfraServices)
}

func matchInfraImage(image string) string {
	if image == "" {
		return ""
	}
	lower := strings.ToLower(image)
	for _, entry := range infraImages {
		for _, m := range entry.match {
			if strings.Contains(lower, m) {
				return entry.name
			}
		}
	}
	return ""
}

func firstComposePort(raw interface{}) int {
	list, ok := raw.([]interface{})
	if !ok || len(list) == 0 {
		return 0
	}
	first, ok := list[0].(string)
	if !ok {
		if n, ok := list[0].(int); ok {
			return n
		}
		return 0
	}
	first = strings.Split(first, "/")[0]
	parts := strings.Split(first, ":")
	hostPort := parts[0]
	if len(parts) > 1 {
		hostPort = parts[0]
	}
	n, err := strconv.Atoi(hostPort)
	if err != nil {
		return 0
	}
	return n
}

func detectEnvFiles(root string) []string {
	var out []string
	for _, name := range []string{".env", ".env.example", ".env.local", ".env.development", ".env.production", ".env.test"} {
		if has(root, name) {
			out = append(out, name)
		}
	}
	return out
}

func detectMigrations(root string) (string, int) {
	candidates := []string{"migrations", "migration", filepath.Join("db", "migrate"), filepath.Join("db", "migrations")}
	for _, c := range candidates {
		full := filepath.Join(root, c)
		entries, err := os.ReadDir(full)
		if err != nil {
			continue
		}
		count := 0
		for _, e := range entries {
			if !e.IsDir() {
				count++
			}
		}
		return c, count
	}
	if has(root, filepath.Join("prisma", "schema.prisma")) {
		return "prisma/schema.prisma", 1
	}
	if has(root, "alembic.ini") {
		return "alembic", 1
	}
	return "", 0
}

// detectCmdServices looks for the Go convention of one main package per
// subdirectory of cmd/, e.g. cmd/api/main.go, cmd/worker/main.go.
func detectCmdServices(root string) []Service {
	cmdDir := filepath.Join(root, "cmd")
	entries, err := os.ReadDir(cmdDir)
	if err != nil {
		return nil
	}
	var out []Service
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		if !has(filepath.Join(cmdDir, e.Name()), "main.go") {
			continue
		}
		out = append(out, Service{
			Name:    e.Name(),
			Command: "go run ./cmd/" + e.Name(),
			Lang:    "Go",
			Source:  "cmd",
		})
	}
	return out
}
