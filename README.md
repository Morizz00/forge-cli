# Forge

Forge is the local development control plane I built because I was tired of
juggling Docker commands, port killers, migration tools, and half a dozen
scripts just to get a project running. I use it on all of my major projects
now. Clone something, run `forge init` then `forge up`, and it figures out
what the project needs and starts it.

It is one Go binary that replaces the fragmented pile of tools you normally
reach for during local dev: Docker Compose, a port killer script, a
migration runner, an env checker, a process manager, and a dashboard.

## Install

```bash
git clone https://github.com/Morizz00/forge-cli
cd forge-cli
go build -o forge .
```

Put the resulting binary somewhere on your PATH.

## Quickstart

```bash
cd your-project
forge init      # scans the project, writes forge.toml
forge doctor    # checks runtimes, ports, env vars, infra
forge up        # starts everything forge.toml describes
```

`forge init` looks at what is actually in the project (go.mod, package.json,
Dockerfile, docker-compose.yml, cmd/ directories, .env files, migrations)
and writes a `forge.toml` describing what it found. It does not require the
project to be set up any special way first.

```toml
[project]
name = "platform"

[services.api]
command = "go run ./cmd/api"
port = 8080
depends_on = ["postgres"]

[dependencies]
postgres = true
redis = true
```

That file is the only thing Forge reads to know how your project runs.

## Commands

### Discovery and health

```
forge init              scan the project, write forge.toml
forge doctor             check runtimes, ports, env vars, infra, health score
forge doctor --fix       fill in missing .env keys from .env.example
```

### Running services

```
forge up                        start every service in forge.toml
forge down                      stop everything
forge start <service>           start one service
forge stop <service>            stop one service
forge restart <service>
forge status                    live health, pid, port, uptime per service
forge run <service>              run one service in the foreground
forge exec <service> -- <cmd>    run a command with that service's env injected
```

Services started with `up` or `start` run detached, under a small
supervisor that timestamps and labels every line of output. Killing a
service kills its whole process tree, not just the top process, so a
`go run` service actually dies instead of leaving an orphaned binary
behind.

### Logs

```
forge logs                 every service, unified
forge logs <service>
forge logs <service> -f            follow
forge logs <service> --since 10m
```

### Ports and processes

```
forge ports                        every listening port and what owns it
forge ports inspect <port>
forge ports free <port>            kill whatever is bound to a port
forge process inspect <pid>
```

### Dependency graph

```
forge graph     shows depends_on edges and the startup order forge up uses
```

### Infrastructure

```
forge infra list
forge infra add <name>       postgres, redis, mysql, mongodb, rabbitmq, minio, elasticsearch, memcached
forge infra start <name>     starts a container, no compose file required
forge infra stop <name>
forge infra status
```

### Database

Postgres only for now.

```
forge db status
forge db inspect       tables, row counts, indexes, extensions
forge db migrate        applies migrations/NNNN_name.up.sql in order
forge db rollback
forge db seed            runs migrations/seed.sql or seed.sql
forge db reset           drops and recreates the public schema, then re-migrates
```

### Env and secrets

```
forge env                which required vars are present or missing
forge env diff            .env vs .env.example
forge env example         backfill .env.example from .env

forge secret set <key>     prompts for a value, hidden input, never touches shell history
forge secret list
forge secret remove <key>
```

Anything set with `forge secret set`, plus everything in `.env`, gets
injected into the environment of every service Forge runs, whether that is
`up`, `start`, `run`, or `exec`.

### Build and deploy

```
forge build      compiles every "go run <package>" service into .forge/bin/
forge deploy       build, then start infra, then migrate, then up, in order
```

### Dashboard

```
forge dashboard
```

A live terminal view of every service: status, pid, port, uptime, a tail
of recent logs. Arrow keys to navigate, `r` to restart the selected
service, `q` to quit.

### Scaffolding

```
forge new api <name>
forge new service <name>
forge new monorepo <name>
```

Generates an actual runnable Go HTTP service: health endpoint, a passing
test, a Dockerfile, an example migration, and a `forge.toml` already wired
to run it. Not a pile of TODOs, something that compiles and runs the
moment it is generated.

## How it is built

Go, Cobra for the CLI tree, Lip Gloss for terminal styling, Bubble Tea for
the dashboard, pgx for Postgres. Everything else (port scanning, process
management, docker orchestration) shells out to the standard tools already
on your machine instead of pulling in a heavy client library for each one.

Forge is deliberately not smart in the AI sense. If a port is taken, it
checks the port. If a dependency is missing, it reads your config. No
guessing, nothing asked of a model. That was a decision from day one and
it has not changed.

## Status

Every command here is implemented and working, not aspirational. What is
still missing: no automated tests for Forge itself yet, no crash recovery
if a service dies while `up`, and `forge new` only has a Go template right
now. Those are the honest gaps.
