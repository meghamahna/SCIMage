---
id: doc-contributing
kind: doc
title: CONTRIBUTING.md
summary: Contributor guide sections: setup commands, house conventions, non-negotiable security principles, how to submit a change and the release process (releases are tags on main)
tags: [docs, contributing, contributor guide, setup, onboarding, PR, pull request, conventions, submitting a change, security principles, releases, release process, tags, semver, changelog, release branch]
links: [related:architecture-overview, related:workflow-precommit-hook, related:command-dev-commands, related:api-env-vars]
sources: [CONTRIBUTING.md:1-105]
updated: 2026-12-01
verified_commit: 0c9dfc9
---
## Facts
- Contributor guide intro: correctness, tests and security properties over feature breadth → CONTRIBUTING.md:3-6
- Getting set up: Go and Docker, then copy .env.example, make hooks-install, make up, make test → CONTRIBUTING.md:19-31
- make hooks-install is per clone and runs secret scan, gofmt, go vet and go test on commit → CONTRIBUTING.md:33-35
- Target list is in docs/LOCAL-DEVELOPMENT.md; env vars are in docs/CONFIGURATION.md → CONTRIBUTING.md:37-39
- Conventions: standard library first, pgx raw SQL in internal/store, golang-migrate pairs in migrations/ → CONTRIBUTING.md:41-54
- Formatting is gofmt and goimports via make fmt → CONTRIBUTING.md:56-57
- Non-negotiable security principles (constant-time token compare, audit_log in the change's transaction, payload validation, env-only secrets, ARIA advisory only) → CONTRIBUTING.md:62-77
- Hooks are fixed in .claude/hooks/ rather than worked around → CONTRIBUTING.md:79-81
- Submitting a change: branch off main, small commits, make test green, tests with the change → CONTRIBUTING.md:83-92
- Security-sensitive reports follow SECURITY.md, not a public PR or issue → CONTRIBUTING.md:94-95
- Releases are tags on main (vX.Y.Z), semantic versioning → CONTRIBUTING.md:99
- Release steps: rename [Unreleased] changelog section to version and date, add a new empty [Unreleased], update compare links and the docs naming the version → CONTRIBUTING.md:100-102
- GitHub release is published from the tag, with the changelog section as its notes → CONTRIBUTING.md:103
- A release-X.Y branch is created only to fix an older line that main has moved past; the fix lands on main first and is cherry-picked → CONTRIBUTING.md:104-105
