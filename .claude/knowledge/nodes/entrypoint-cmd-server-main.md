---
id: entrypoint-cmd-server-main
kind: entrypoint
title: Entry: cmd/server/main.go (SCIM server process)
summary: Long-running server: wires logging, store, webhook dispatcher, SCIM and docs on SCIM_ADDR, and the optional console on CONSOLE_ADDR; signal-driven graceful shutdown
tags: [entrypoint, main, server, startup, wiring, listeners, SCIM_ADDR, CONSOLE_ADDR, healthz, readyz, shutdown, env, SIGTERM, header limit, timeouts]
links: [calls:module-scim, calls:module-console, calls:module-webhook, depends_on:module-store, depends_on:module-logging, depends_on:module-apidocs, decided_by:decision-console-separate-listener, related:gotcha-console-docker-bind-address, related:architecture-overview]
sources: [cmd/server/main.go:23-23, cmd/server/main.go:26-40, cmd/server/main.go:41-52, cmd/server/main.go:54-76, cmd/server/main.go:77-89, cmd/server/main.go:91-117, cmd/server/main.go:119-137, cmd/server/main.go:139-165, cmd/server/main.go:167-209]
updated: 2026-11-28
verified_commit: 8d6850c
---
## Facts
- main calls run and exits 1 on error, logging "server stopped" → cmd/server/main.go:77-82
- Startup order: logging.Setup → store.DSNFromEnv → webhook.ConfigFromEnv → store.New → dispatcher goroutine → listeners → wait → shutdown → stop dispatcher → cmd/server/main.go:85-208
- Logging is set up first and closed on return → cmd/server/main.go:85-89
- DB DSN from DATABASE_URL or POSTGRES_* (read in store) → cmd/server/main.go:91-95
- Webhook config read before the pool opens, so a bad setting fails at boot → cmd/server/main.go:98-104
- WithChangeEvents is passed only when webhooks are enabled (SCIM_WEBHOOK_URL set) → cmd/server/main.go:105-109
- Dispatcher runs on its own context, cancelled only after listeners drain → cmd/server/main.go:119-132, cmd/server/main.go:208
- Main SCIM listener: SCIM_ADDR, default :8080 → cmd/server/main.go:134-137, cmd/server/main.go:155
- Root mux: GET /healthz (liveness), GET /readyz (DB reachability), /docs/ apidocs, and / for SCIM routes; health and docs sit outside SCIM auth → cmd/server/main.go:139-153
- Console listener is built only when CONSOLE_ADDR is set (consoleServer returns nil otherwise); it has no WriteTimeout and takes SCIMAGE_ENV as its env label → cmd/server/main.go:54-76, cmd/server/main.go:162-165
- Both listeners cap request headers at 64 KiB (maxHeaderBytes, below net/http's 1 MiB default) → cmd/server/main.go:36-40, cmd/server/main.go:50, cmd/server/main.go:73
- scimServer builds the SCIM http.Server; cmd/server/main_test.go checks MaxHeaderBytes on both listeners → cmd/server/main.go:41-52, cmd/server/main_test.go:14
- Each listener runs ListenAndServe in its own goroutine; one error channel covers both → cmd/server/main.go:167-177
- SIGINT or SIGTERM starts shutdown with a 15s grace per server; a second signal kills the process → cmd/server/main.go:23, cmd/server/main.go:188-199
- Timeouts: read-header 10s, read 10s, write 30s on SCIM only, idle 120s → cmd/server/main.go:30-34, cmd/server/main.go:43-48
- Env names read here: CONSOLE_ADDR, SCIMAGE_ENV, SCIM_ADDR (SCIM_WEBHOOK_* are read by the webhook package) → cmd/server/main.go:59, cmd/server/main.go:63, cmd/server/main.go:134
