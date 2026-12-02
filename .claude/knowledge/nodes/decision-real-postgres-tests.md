---
id: decision-real-postgres-tests
kind: decision
title: Tests run against real Postgres, never a mock
summary: Store and handler integration tests hit the compose or CI Postgres; isolation comes from per-test tenants, not from mocks; make test runs packages concurrently, CI and pre-commit run them serially
tags: [decision, testing, real database, no mocks, postgres, tenant isolation, integration test, ci, make test, -p 1, concurrent packages, pre-commit]
links: [related:workflow-ci, related:command-dev-commands, related:gotcha-bare-go-test-skips-postgres, related:data-model-tenants-tokens, related:workflow-precommit-hook]
sources: [Makefile:86-96, .github/workflows/ci.yml:65-67, .githooks/pre-commit:40-42]
updated: 2026-12-01
verified_commit: 721745d
---
## Facts
- Decision: the database is never mocked; tests need the compose or CI Postgres → Makefile:86-87, .github/workflows/ci.yml:65-67
- Why: row-count assertions must hit real constraints and queries, not a fake → Makefile:86-87
- Each store test gets its own tenant, and scim shares one tenant per file, so both packages can run against one Postgres → Makefile:89-93
- `make test` runs `go test ./...` through with-env.sh with no -p flag, so the two packages run concurrently → Makefile:94-96
- CI and the pre-commit hook run `go test -p 1 ./...`, one package at a time, because both packages write the users table → .github/workflows/ci.yml:65-67, .githooks/pre-commit:40-42
