---
id: decision-aria-advisory-only
kind: decision
title: ARIA is advisory only; the LLM never decides or touches auth
summary: The LLM narrates precomputed audit signals and never detects, decides, writes or enters the auth or provisioning path; a project rule the AI must not break
tags: [aria, advisory, read-only, llm, authorization, provisioning, auth path, security design, guardrail, console, narrative, partial review]
links: [decided_by:module-aria, related:module-aria, related:module-scim, related:decision-audit-in-transaction, related:gotcha-aria-partial-review-count]
sources: [internal/aria/aria.go:1-9, internal/aria/client.go:100-103, internal/aria/prompt.go:9-13, internal/aria/prompt.go:25-27, cmd/aria/main.go:1-7, cmd/aria/main.go:90-109, internal/console/handlers.go:721-787, internal/console/handlers.go:793-811, .claude/CLAUDE.md:92-96]
updated: 2026-12-01
verified_commit: 721745d
---
## Facts
- Design rule: the model never detects, decides or touches the store or auth path → internal/aria/aria.go:6-9
- Summarize has no audit side effects; its string is only printed → internal/aria/client.go:100-103
- The system prompt forbids recommending create, change, deactivate or delete → internal/aria/prompt.go:25-27
- cmd/aria reads the store but never writes; its output goes to stdout → cmd/aria/main.go:1-7, cmd/aria/main.go:90-109
- The partial-review mark is a read-side count that only changes display and the prompt header → internal/aria/aria.go:101-119, internal/aria/prompt.go:63-68
- Console path: handleARIANarrate shows the LLM text to the operator and caches it in memory per tenant and window; the text is still advisory and never re-enters the store or auth path → internal/console/handlers.go:721-770, internal/console/handlers.go:793-811
- Console prompt carries only the deterministic findings; the model adds phrasing, not signals → internal/aria/prompt.go:9-13, internal/console/handlers.go:772-787
- Project guide: AI must never influence authorization or provisioning; stop and flag such a task → .claude/CLAUDE.md:92-96
- Config is read from the environment only; the key is never a flag or logged → internal/aria/client.go:32-34
