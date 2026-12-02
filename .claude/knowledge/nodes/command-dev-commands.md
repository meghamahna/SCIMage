---
id: command-dev-commands
kind: command
title: Dev commands
summary: Make targets for Postgres, migrations, tests, format, admin CLI wrappers and ARIA; build, vet and go test run directly with go
tags: [make, makefile, commands, build, test, lint, vet, format, gofmt, run, migrate, dev, console-token, tenant, token, hooks, aria, timezone]
links: [related:architecture-overview, related:workflow-docker, related:workflow-migrations, related:workflow-ci, related:workflow-precommit-hook, related:gotcha-bare-go-test-skips-postgres, related:api-env-vars, related:entrypoint-cmd-aria-main]
sources: [Makefile:12-17, Makefile:19-24, Makefile:94-96, Makefile:98-105, Makefile:30-82, Makefile:110-154, Makefile:158-170, scripts/with-env.sh:1-21, scripts/migrate.sh:2, CLAUDE.md:34-42, .github/workflows/ci.yml:46-54]
updated: 2026-11-28
verified_commit: 8d6850c
---
## Facts
- Bare `make` prints the target list; `help` is the default goal → Makefile:19-24
- Build: `go build ./...` (no make target) → CLAUDE.md:35
- Test: `make test` runs `go test ./...` through with-env.sh so .env is loaded and tests reach compose Postgres → Makefile:94-96
- Lint: `go vet ./...` (no make target; pre-commit and CI run it) → .github/workflows/ci.yml:53-54
- Format: `make fmt` runs `gofmt -w .` then `goimports -w .`; CI checks `gofmt -l .` → Makefile:102-105, .github/workflows/ci.yml:46-51
- Run the server on the host: `make run` → `go run ./cmd/server` via with-env.sh → Makefile:98-100
- Start Postgres: `make up` (optional SERVICE=) starts compose services and then runs migrations → Makefile:30-34
- Stop: `make stop` and `make restart` keep data; `make down` removes containers and network → Makefile:38-51
- `make reset` runs `docker compose down -v`, wiping the data volume, then re-inits → Makefile:54-59
- `make ps` and `make logs` wrap docker compose ps and logs -f → Makefile:61-66
- Migrations: `make migrate`, `make migrate-down` (one step), `make migrate-version` → Makefile:73-82
- `make migrate` reaches only the compose Postgres through scripts/migrate.sh; it never reads DATABASE_URL → scripts/migrate.sh:2, Makefile:73-75
- Tenants and tokens: `make tenant NAME=`, `tenant-list`, `token TENANT= LABEL= [EXPIRES=]`, `token-list`, `token-revoke KEY=` → Makefile:110-126
- Admin console credentials: `make console-token`, `console-token-list`, `console-token-revoke KEY=` → Makefile:129-137
- Extra attributes and audit: `make attr-register/attr-list/attr-unregister` and `make audit-list [TENANT=]` → Makefile:140-154
- ARIA advisory review: `make aria [TENANT=] [SINCE=] [TZ=]`; needs ARIA_LLM_* only when there is something to summarise → Makefile:158-165, cmd/aria/main.go:90-101
- make aria passes -timezone only when TZ is given on the make command line, so ARIA_TIMEZONE wins over a shell-exported TZ → Makefile:161-165
- Helper targets call `scripts/with-env.sh`, which sources .env and keeps exported shell vars over .env values → scripts/with-env.sh:6,12-19
- One-time per clone: `make hooks-install` sets `core.hooksPath` to .githooks → Makefile:166-170
- Gotcha: bare `go test` without DB env skips the Postgres tests → CLAUDE.md:36
