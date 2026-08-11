package scaffold

import "fmt"

// serviceTemplate generates a minimal, runnable Go HTTP service: a real
// health endpoint, a passing test, migrations, Dockerfile, and a
// forge.toml already wired to run it — `forge doctor` / `forge up` work
// immediately after `forge new` with no manual editing required.
func serviceTemplate(opts Options) map[string]string {
	name := opts.Name
	module := opts.Module

	return map[string]string{
		"go.mod": fmt.Sprintf("module %s\n\ngo 1.23\n", module),

		fmt.Sprintf("cmd/%s/main.go", name): fmt.Sprintf(`package main

import (
	"log"
	"net/http"
	"os"

	"%s/internal/handler"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/health", handler.Health)

	log.Printf("%s listening on :%%s", port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatal(err)
	}
}
`, module, name),

		"internal/handler/health.go": `package handler

import (
	"encoding/json"
	"net/http"
)

func Health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}
`,

		"internal/handler/health_test.go": `package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealth(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()

	Health(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}
}
`,

		"tests/README.md": `Integration and end-to-end tests go here. Unit tests live next to the
code they test (Go convention) — see internal/handler/health_test.go.
`,

		"migrations/0001_init.up.sql": `-- Example migration. Replace with your schema.
CREATE TABLE IF NOT EXISTS ping (
    id         serial PRIMARY KEY,
    created_at timestamptz NOT NULL DEFAULT now()
);
`,

		"migrations/0001_init.down.sql": `DROP TABLE IF EXISTS ping;
`,

		"Dockerfile": fmt.Sprintf(`FROM golang:1.23-alpine AS build
WORKDIR /src
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/%s ./cmd/%s

FROM alpine:3.20
COPY --from=build /out/%s /usr/local/bin/%s
EXPOSE 8080
ENTRYPOINT ["%s"]
`, name, name, name, name, name),

		"forge.toml": fmt.Sprintf(`[project]
name = %q

[services.%s]
command = "go run ./cmd/%s"
port = 8080
`, name, name, name),

		"compose.yaml": fmt.Sprintf(`services:
  %s:
    build: .
    ports:
      - "8080:8080"
    env_file:
      - .env
`, name),

		".env.example": "PORT=8080\n",

		".gitignore": ".forge/\nbin/\n*.exe\n.env\n",

		"README.md": fmt.Sprintf(`# %s

Scaffolded with `+"`forge new api %s`"+`.

## Run

`+"```"+`bash
forge doctor
forge up
`+"```"+`

## Endpoints

- `+"`GET /health`"+` — liveness check
`, name, name),
	}
}

// monorepoTemplate scaffolds a container for multiple services. Run
// `forge new api <name>` again from inside services/ to add each one.
func monorepoTemplate(opts Options) map[string]string {
	name := opts.Name

	return map[string]string{
		"forge.toml": fmt.Sprintf(`[project]
name = %q
`, name),

		"services/README.md": `Add services here, e.g.:

    cd services
    forge new api payments
    forge new service worker

Then re-run ` + "`forge init`" + ` from the monorepo root to pick them up in forge.toml.
`,

		".gitignore": ".forge/\nbin/\n*.exe\n.env\n",

		"README.md": fmt.Sprintf(`# %s

A Forge monorepo. See services/README.md to add services.
`, name),
	}
}
