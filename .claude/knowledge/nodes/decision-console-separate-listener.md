---
id: decision-console-separate-listener
kind: decision
title: Console runs on its own opt-in listener
summary: Admin console is a second http.Server, started only when CONSOLE_ADDR is set, so it never shares a socket with tenant SCIM traffic
tags: [decision, console, listener, CONSOLE_ADDR, loopback, separate port, admin surface, why, tenant tokens]
links: [decided_by:module-console, related:module-console, related:module-scim, related:entrypoint-cmd-server-main, related:decision-credentials-issued-by-cli]
sources: [cmd/server/main.go:54-61, cmd/server/main.go:157-165, internal/console/server.go:1-16, internal/console/server.go:140-142]
updated: 2026-12-01
verified_commit: 721745d
---
## Facts
- Console is off unless CONSOLE_ADDR is set; consoleServer returns nil otherwise → cmd/server/main.go:59-61
- Why: the privileged admin surface must not share a socket with internet-facing tenant traffic → cmd/server/main.go:157-160
- Recommended bind is 127.0.0.1:8090, so it is not reachable off-host without a tunnel → cmd/server/main.go:54-57
- Why opt-in: a surface that can create tenants and issue or revoke tenant tokens stays off unless an operator turns it on → cmd/server/main.go:54-57, internal/console/server.go:140-142
- The SCIM listener has no route that creates or revokes a credential; the console's token routes are on its own listener only → internal/console/server.go:140-142
- Console mutations reuse store.* calls, so audit guarantees carry over; the console does not add its own write path → internal/console/server.go:14-16
