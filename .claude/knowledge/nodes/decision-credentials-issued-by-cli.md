---
id: decision-credentials-issued-by-cli
kind: decision
title: Credentials are issued by the CLI or the opt-in console, never by the SCIM listener
summary: The SCIM listener has no credential endpoint; scimage-admin issues tenant and console tokens, the console issues tenant tokens only, and only the CLI issues console login tokens
tags: [decision, token, credential, cli, scimage-admin, console-token, console, attack-surface, admin-audit, why]
links: [related:entrypoint-cmd-scimage-admin-main, related:module-console, related:module-console-auth, related:data-model-tenants-tokens, related:decision-token-hashing, related:decision-scim-uniform-401, related:decision-console-separate-listener, documented_in:doc-architecture]
sources: [docs/ARCHITECTURE.md:144-150, docs/ARCHITECTURE.md:152-160, internal/console/server.go:8-12, internal/console/server.go:140-142, cmd/scimage-admin/main.go:81-93, cmd/scimage-admin/main.go:141-226, cmd/scimage-admin/main.go:229-302]
updated: 2026-12-01
verified_commit: 721745d
---
## Decision
- cmd/scimage-admin creates tenants and issues, lists and revokes tenant tokens by talking to Postgres directly → docs/ARCHITECTURE.md:144-146
- The SCIM listener has no endpoint that creates a credential → docs/ARCHITECTURE.md:146
- The opt-in admin console can create tenants and issue and revoke tenant tokens on its own listener → docs/ARCHITECTURE.md:146-149, internal/console/server.go:140-142
- Console login tokens are issued and revoked only through the CLI (`console-token`), never through the console → internal/console/server.go:8-12, docs/ARCHITECTURE.md:481-484
- Token issue and revoke subcommands → cmd/scimage-admin/main.go:141-226
- Each privileged action writes an admin_audit_log row in the same transaction; a no-op revoke writes nothing → docs/ARCHITECTURE.md:152-158
- The actor defaults to $USER or $USERNAME and can be overridden with -created-by → cmd/scimage-admin/main.go:81-93, docs/ARCHITECTURE.md:156-157
- Console actions are recorded with actor "console:<key_id>" → internal/console/render.go:70-76
## Why
- A credential path that is not an HTTP API on the SCIM listener keeps the tenant-facing attack surface small → docs/ARCHITECTURE.md:146
- The console cannot mint its own login credential, so a console session can't grant itself more access → internal/console/server.go:8-12, docs/ARCHITECTURE.md:148-150
- Each issued credential is attributed to the operator who ran the command or signed in to the console → docs/ARCHITECTURE.md:156-157, internal/console/render.go:70-76
