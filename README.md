# Forge

## Overview

Forge is a unified local development and infrastructure control platform built entirely around the terminal.

Its purpose is to remove the fragmented collection of commands, scripts, configuration files, Docker commands, process managers, database tools, environment checks, and deployment scripts that developers normally use to get a project running.

Instead of separately managing Docker, ports, processes, databases, Redis, environment variables, secrets, migrations, services, and local deployment, Forge gives the entire development environment a single model and a single interface.

The fundamental idea is:

> Forge understands how your project is supposed to run, what it depends on, how its components communicate, and what state the environment is currently in.

A developer should be able to clone a repository, run:

```bash
forge init
forge up
```

and have Forge discover, configure, start, monitor, and connect the required development environment.

Forge is not simply a Docker wrapper or a project scaffolding tool. It is the control plane sitting above the entire local development environment.

---

# Core Philosophy

Modern projects are rarely a single executable.

A typical project might contain:

```text
Frontend
     |
API Gateway
     |
Backend
 ┌───┴────┐
Database Redis
     |
Background Workers
     |
AI Services
```

Running that project can require:

```text
Docker
Docker Compose
Go
Node
Python
PostgreSQL
Redis
environment variables
secrets
migration scripts
shell scripts
ports
process management
service health checks
logs
```

Forge combines these pieces into one project-aware environment.

The developer should think in terms of:

```bash
forge up
forge status
forge logs api
forge restart worker
forge doctor
forge db migrate
forge deploy
```

rather than thinking about which underlying tool needs to be invoked.

---

# 1. Project Scaffolding

Forge can create new development environments from predefined project templates.

```bash
forge new api payments
forge new service worker
forge new monorepo platform
```

Templates can describe:

```text
language
framework
directory structure
services
databases
dependencies
environment variables
Docker configuration
migration system
development commands
```

A generated project could look like:

```text
payments/
├── cmd/
├── internal/
├── migrations/
├── tests/
├── Dockerfile
├── forge.toml
├── compose.yaml
├── .env.example
└── README.md
```

The important part is that Forge does not simply generate files.

It generates a project that Forge itself understands.

---

# 2. Project Discovery

Forge should also work with existing repositories.

```bash
forge init
```

scans the project and builds an internal representation.

It detects:

```text
Languages
Frameworks
Package managers
Docker configuration
Databases
Caches
Services
Ports
Environment variables
Migration systems
Build commands
Development commands
Dependencies
```

For example:

```text
Project detected: prephelp

Languages
  Go
  Python
  TypeScript

Services
  api       :8080
  ai        :8000
  worker    :9000

Infrastructure
  PostgreSQL
  Redis

Containerization
  Docker

Environment
  .env
  .env.example

Migration system
  detected
```

Forge should not require every repository to follow a Forge-specific structure.

It should be able to understand existing projects and gradually introduce Forge configuration where necessary.

---

# 3. Forge Configuration

Forge uses a project-level configuration file.

```toml
[project]
name = "platform"

[services.api]
command = "go run ./cmd/api"
port = 8080

[services.worker]
command = "go run ./cmd/worker"

[services.ai]
command = "python main.py"
port = 8000

[dependencies]
postgres = true
redis = true
```

This configuration becomes the declarative description of the development environment.

Forge can therefore determine:

```text
What should run
What depends on what
Which ports are required
Which environment variables are required
Which infrastructure services are needed
How services should be started
How services should be stopped
How health should be checked
```

---

# 4. Environment Diagnostics

Forge includes a comprehensive environment doctor.

```bash
forge doctor
```

It checks the entire environment instead of simply checking whether executables exist.

It can detect:

```text
Incorrect runtime versions
Missing dependencies
Missing environment variables
Invalid configuration
Port conflicts
Unavailable databases
Unavailable Redis instances
Docker problems
Broken networks
Missing migrations
Invalid credentials
Service dependency failures
```

Example:

```text
FORGE DOCTOR

Runtime
  Go              1.25       OK
  Node            24         OK
  Python          3.12       OK
  Docker          28         OK

Infrastructure
  PostgreSQL      :5432      OK
  Redis           :6379      OK

Ports
  :8080                       CONFLICT
  :8000                       AVAILABLE

Environment
  DATABASE_URL                OK
  REDIS_URL                   OK
  JWT_SECRET                  OK
  AI_API_KEY                  MISSING

Project
  Dependencies                OK
  Migrations                  PENDING

Health: 86%
```

Forge can optionally provide:

```bash
forge doctor --fix
```

for safe, deterministic fixes.

---

# 5. Service Orchestration

Forge manages the complete lifecycle of local services.

```bash
forge up
forge down
forge start api
forge stop api
forge restart api
forge status
```

Forge understands dependencies.

If the API requires PostgreSQL and Redis, Forge starts those dependencies first.

```text
PostgreSQL
     |
Redis
     |
API
     |
Worker
```

If PostgreSQL becomes unavailable, Forge knows which services depend on it.

This dependency graph becomes one of the central pieces of Forge.

---

# 6. Service Graph

Forge can visualize the environment.

```bash
forge graph
```

Example:

```text
                    Frontend
                       |
                       v
                      API
                  /         \
                 v           v
            PostgreSQL      Redis
                 |
                 v
              Worker
```

The graph is not merely visual.

Forge uses it for:

```text
Startup ordering
Shutdown ordering
Health checks
Dependency detection
Restart propagation
Network configuration
Service discovery
```

This is what separates Forge from a simple process runner.

---

# 7. Port and Process Management

Forge absorbs the functionality of the original port-management tool.

```bash
forge ports
```

shows:

```text
PORT      PROCESS       PID       SERVICE

3000      node          1832      frontend
5432      postgres      system    database
6379      redis         system    cache
8080      server        4213      unknown
```

Developers can inspect:

```bash
forge ports inspect 8080
forge process inspect 4213
```

and safely terminate processes when appropriate.

```bash
forge ports free 8080
```

Forge can also detect port conflicts before attempting to start a service.

---

# 8. Infrastructure Management

Forge manages development infrastructure such as:

```text
PostgreSQL
Redis
RabbitMQ
MinIO
local object storage
other containerized dependencies
```

Commands could include:

```bash
forge infra list
forge infra add postgres
forge infra add redis
forge infra start postgres
forge infra stop redis
forge infra status
```

Forge can use Docker underneath without exposing Docker's complexity to the developer unless they explicitly want it.

The developer interacts with the logical infrastructure rather than individual Docker commands.

---

# 9. Database Management

Database operations become another Forge subsystem.

Initially, Forge should focus strongly on PostgreSQL.

```bash
forge db status
forge db inspect
forge db migrate
forge db rollback
forge db seed
forge db reset
```

`forge db inspect` could provide:

```text
DATABASE

PostgreSQL 17
Database: platform

TABLES

users              12,421
projects            4,812
documents          48,203
chunks            381,902

INDEXES
  17

EXTENSIONS
  pgvector
```

Forge also understands the migration state.

```bash
forge db status
```

could report:

```text
Applied migrations       37
Pending migrations        2
Database state           OUT OF DATE
```

Before destructive operations, Forge should explicitly show the consequences.

---

# 10. Secrets and Environment Management

Forge manages local development configuration without forcing developers to manually manipulate `.env` files.

```bash
forge env
forge env check
forge env diff
forge env example
```

Example:

```text
REQUIRED VARIABLES

DATABASE_URL       present
REDIS_URL          present
JWT_SECRET         present
S3_BUCKET          present
AI_API_KEY         missing
```

Forge also provides local secret storage.

```bash
forge secret set AI_API_KEY
forge secret list
forge secret remove AI_API_KEY
```

Secrets can be injected into commands without exposing them directly in shell history.

```bash
forge run api
```

The goal is not to replace enterprise secret-management systems.

Forge handles the local development layer while remaining capable of integrating with external secret providers later.

---

# 11. Build and Run

Forge provides a consistent interface for running projects regardless of how the underlying application is implemented.

```bash
forge build
forge run api
forge run worker
forge exec api bash
```

Forge understands whether the underlying service is:

```text
Go
Python
Node
Docker
another supported runtime
```

The user should not have to remember the exact command used to launch every component.

---

# 12. Logs

Forge provides unified service logs.

```bash
forge logs
forge logs api
forge logs worker --follow
forge logs api --since 10m
```

Different sources are normalized into one stream:

```text
12:41:02  API       INFO   GET /users       14ms
12:41:02  DATABASE  QUERY  SELECT users      4ms
12:41:03  WORKER    INFO   job completed
12:41:04  API       ERROR  POST /payment    502
```

Forge's responsibility is to make logs accessible across the environment.

Deep performance analysis belongs to Pulse.

Code analysis belongs to Seeker.

Document analysis belongs to Index.

This separation keeps each product focused.

---

# 13. Local Deployment

Forge incorporates the original local deployment concept.

```bash
forge deploy
```

For local or development environments, Forge can:

```text
Build services
Prepare infrastructure
Apply configuration
Run migrations
Start dependencies
Start services
Run health checks
Report deployment status
```

A deployment could produce:

```text
BUILD

api             complete
worker          complete
frontend        complete

INFRASTRUCTURE

postgres        healthy
redis           healthy

MIGRATIONS

37 → 39         applied

SERVICES

api             healthy
worker          healthy
frontend        healthy

DEPLOYMENT READY
```

The first version should remain local/development-focused rather than attempting to compete with Kubernetes.

---

# 14. Workspace Dashboard

Forge should have an optional interactive terminal dashboard.

```bash
forge dashboard
```

The dashboard gives a live representation of the environment:

```text
FORGE                         WORKSPACE READY

SERVICES

● api          :8080     healthy       14ms
● ai           :8000     healthy       31ms
● worker       :9000     healthy
● postgres     :5432     healthy
● redis        :6379     healthy

SYSTEM

CPU            18%
MEMORY         2.4 GB

RECENT

12:41:03  api       GET /users          14ms
12:41:04  worker    job completed
12:41:07  api       POST /login          8ms

↑↓ Navigate    Enter Inspect    R Restart    Q Quit
```

This becomes the visual control center of the entire Forge environment.

---

# 15. Initialization Experience

The first interaction should feel like Forge is actually taking possession of the environment.

```text
$ forge init

        F O R G E

    DEVELOPMENT CONTROL PLANE

    Scanning workspace

    Files ......................... 1,284
    Services ...................... 5
    Dependencies .................. 7
    Infrastructure ................ 2

    Detecting project .............. OK
    Detecting services ............. OK
    Detecting dependencies ......... OK
    Detecting ports ................ OK
    Detecting environment .......... OK

    Building workspace graph ....... OK

    ─────────────────────────────────────────

    WORKSPACE READY

    5 services
    2 infrastructure dependencies
    7 environment requirements

    Run:

      forge doctor
      forge up
      forge dashboard
```

The visual identity should stay technical and restrained.

No excessive gradients, neon cyberpunk styling, or giant ASCII art.

Forge should feel like a serious Unix-style engineering tool.

---

# 16. Language and Technology

Forge should be written entirely in **Go**.

Go is the strongest choice because Forge interacts directly with:

```text
Operating system
Filesystem
Processes
Networking
Docker
Databases
Terminals
Configuration
Concurrency
```

Suggested stack:

```text
Go
├── Cobra
├── Bubble Tea
├── Lip Gloss
├── SQLite
├── Docker API
├── pgx
└── fsnotify
```

No Python is required.

No AI is required.

Forge should be deterministic wherever possible.

If a port is occupied, Forge should inspect the port.

It should not ask an LLM.

If a dependency is missing, Forge should identify it from configuration.

It should not ask an LLM.

AI can potentially be added much later for things like natural-language environment explanations, but that should never be fundamental to Forge.

---

# 17. The Merged Product Boundary

Forge incorporates seven of the original CLI concepts:

```text
Project Scaffolder
        +
Environment Doctor
        +
Port / Process Manager
        +
Local Deployment
        +
Database Migration
        +
Secrets Manager
        +
Microservice Network Manager
        =
              FORGE
```

That gives Forge a clear identity:

> **Forge creates, understands, configures, runs, connects, monitors, and tears down the local development environment.**

The other four tools then operate at different layers.

```text
FORGE
Environment and infrastructure

SEEKER
Code and repository intelligence

PULSE
Runtime and performance intelligence

INDEX
Document intelligence

SWARM
AI reasoning and orchestration
```

Forge is therefore the foundation of the entire five-tool ecosystem.

It is the tool that gets the system running.

The other tools help you understand what is running, why it behaves the way it does, what the code contains, what the documentation says, and what decisions you should make.
