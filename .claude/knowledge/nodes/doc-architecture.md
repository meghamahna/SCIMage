---
id: doc-architecture
kind: doc
title: docs/ARCHITECTURE.md section map
summary: Section map of the architecture document: request path, storage, tenancy, stores, change delivery, admin console, ARIA, logging and shutdown, with the line where each starts
tags: [docs, architecture doc, ARCHITECTURE.md, sections, request path, admin console, middleware, outbox, logging, aria, design doc]
links: [related:architecture-overview, related:module-console, related:module-console-auth, related:component-scim-request-middleware, related:decision-stdlib-and-raw-sql, related:module-webhook, related:module-aria, related:decision-credentials-issued-by-cli]
sources: [docs/ARCHITECTURE.md:1-554]
updated: 2026-12-01
verified_commit: 721745d
---
## Facts
- Request path block: request logging, timeout, auth, body capture, rate limiter, router, handler, store → docs/ARCHITECTURE.md:28-52
- Storage model table lists the tables, with migration 000009 trigger note → docs/ARCHITECTURE.md:87-111
- Multi-tenancy: shared pool model, token format and generic 401, id lookups, issuing outside the SCIM listener → docs/ARCHITECTURE.md:114-150
- Store interfaces obligations (audit in transaction, non-nil result) → docs/ARCHITECTURE.md:209-221
- Extensible attributes registry (tenant_attributes, extended_attributes) → docs/ARCHITECTURE.md:231-238
- Change delivery: outbox, claiming and leases, retry and dead-letter, retention, signing, event semantics → docs/ARCHITECTURE.md:261-444
- Admin console: middleware order, routes, credential, CSRF, listener limits → docs/ARCHITECTURE.md:446-505
- Audit review (ARIA) advisory design → docs/ARCHITECTURE.md:507-529
- Logging and SCIM_LOG_REQUESTS redaction summary → docs/ARCHITECTURE.md:531-547
- Shutdown order: HTTP listener drains before the dispatcher stops → docs/ARCHITECTURE.md:549-554
- Contents list at the top links each section by anchor (emoji-prefixed, e.g. #-retry-and-dead-letter) → docs/ARCHITECTURE.md:7-25
