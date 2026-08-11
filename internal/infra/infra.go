// Package infra manages local infrastructure containers (Postgres,
// Redis, ...) via the docker CLI. It keeps a small catalog of sane
// defaults per dependency so `forge infra start postgres` works without
// requiring a docker-compose.yml.
package infra

import (
	"fmt"
	"os/exec"
	"sort"
	"strconv"
	"strings"
)

type Spec struct {
	Image string
	Port  int
	Env   map[string]string
	Cmd   []string
}

var catalog = map[string]Spec{
	"postgresql":    {Image: "postgres:16", Port: 5432, Env: map[string]string{"POSTGRES_PASSWORD": "postgres"}},
	"redis":         {Image: "redis:7", Port: 6379},
	"mysql":         {Image: "mysql:8", Port: 3306, Env: map[string]string{"MYSQL_ROOT_PASSWORD": "root"}},
	"mongodb":       {Image: "mongo:7", Port: 27017},
	"rabbitmq":      {Image: "rabbitmq:3-management", Port: 5672},
	"minio":         {Image: "minio/minio", Port: 9000, Cmd: []string{"server", "/data"}},
	"elasticsearch": {Image: "elasticsearch:8.11.0", Port: 9200, Env: map[string]string{"discovery.type": "single-node"}},
	"memcached":     {Image: "memcached:1.6", Port: 11211},
}

var aliases = map[string]string{
	"postgres": "postgresql", "pg": "postgresql",
	"mongo": "mongodb",
	"es":    "elasticsearch",
}

// Canonical resolves a user- or config-supplied name (any case, with a
// few common aliases) to its catalog key.
func Canonical(name string) (string, bool) {
	key := strings.ToLower(name)
	if _, ok := catalog[key]; ok {
		return key, true
	}
	if canon, ok := aliases[key]; ok {
		return canon, true
	}
	return "", false
}

func Get(name string) (Spec, bool) {
	key, ok := Canonical(name)
	if !ok {
		return Spec{}, false
	}
	return catalog[key], true
}

// Names lists every catalog entry, sorted.
func Names() []string {
	names := make([]string, 0, len(catalog))
	for k := range catalog {
		names = append(names, k)
	}
	sort.Strings(names)
	return names
}

// ContainerName is the deterministic docker container name Forge uses
// for a project's instance of an infra dependency.
func ContainerName(project, canonicalName string) string {
	return "forge-" + sanitize(project) + "-" + canonicalName
}

func sanitize(s string) string {
	s = strings.ToLower(s)
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '-':
			b.WriteRune(r)
		default:
			b.WriteRune('-')
		}
	}
	if b.Len() == 0 {
		return "project"
	}
	return b.String()
}

type State struct {
	Exists  bool
	Running bool
}

// Inspect reports a container's existence/running state via `docker
// inspect`. A non-existent container is reported as State{} (no error) —
// callers treat "doesn't exist" as ordinary, not exceptional.
func Inspect(container string) State {
	out, err := exec.Command("docker", "inspect", "-f", "{{.State.Running}}", container).Output()
	if err != nil {
		return State{}
	}
	return State{Exists: true, Running: strings.TrimSpace(string(out)) == "true"}
}

// Start ensures a container is running for name, creating it from the
// catalog spec if it doesn't exist yet, or starting it if it's stopped.
// It's a no-op if the container is already running.
func Start(project, name string) (container string, err error) {
	canon, ok := Canonical(name)
	if !ok {
		return "", fmt.Errorf("no catalog entry for %q (known: %s)", name, strings.Join(Names(), ", "))
	}
	spec := catalog[canon]
	container = ContainerName(project, canon)

	state := Inspect(container)
	if state.Running {
		return container, nil
	}
	if state.Exists {
		if out, err := exec.Command("docker", "start", container).CombinedOutput(); err != nil {
			return container, fmt.Errorf("%s", strings.TrimSpace(string(out)))
		}
		return container, nil
	}

	args := []string{"run", "-d", "--name", container, "-p", strconv.Itoa(spec.Port) + ":" + strconv.Itoa(spec.Port)}
	for k, v := range spec.Env {
		args = append(args, "-e", k+"="+v)
	}
	args = append(args, spec.Image)
	args = append(args, spec.Cmd...)

	out, err := exec.Command("docker", args...).CombinedOutput()
	if err != nil {
		return container, fmt.Errorf("%s", strings.TrimSpace(string(out)))
	}
	return container, nil
}

// Stop stops a running container without removing it.
func Stop(project, name string) (container string, err error) {
	canon, ok := Canonical(name)
	if !ok {
		return "", fmt.Errorf("no catalog entry for %q", name)
	}
	container = ContainerName(project, canon)
	state := Inspect(container)
	if !state.Exists {
		return container, fmt.Errorf("%s does not exist — start it first with `forge infra start %s`", container, name)
	}
	if !state.Running {
		return container, nil
	}
	if out, err := exec.Command("docker", "stop", container).CombinedOutput(); err != nil {
		return container, fmt.Errorf("%s", strings.TrimSpace(string(out)))
	}
	return container, nil
}
