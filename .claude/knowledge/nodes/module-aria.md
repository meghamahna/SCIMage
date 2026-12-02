---
id: module-aria
kind: module
title: ARIA audit reviewer
summary: Audit Risk Intelligence Advisor: deterministic Go flags on audit_log activity, a partial-window marker from an uncapped count, then an optional OpenAI-compatible LLM narrates them; advisory only
tags: [aria, audit, audit review, audit risk, bulk deactivation, denial burst, off-hours, high volume, partial review, truncated, newest N of M, llm, narrate, briefing, MaxWindow, ARIA_LLM_BASE_URL, ARIA_LLM_API_KEY, ARIA_LLM_MODEL, ARIA_TIMEZONE]
links: [implements:decision-aria-advisory-only, depends_on:data-model-audit-log, depends_on:module-store, related:api-console-routes, related:entrypoint-cmd-aria-main, related:module-console, related:gotcha-aria-partial-review-count]
sources: [internal/aria/aria.go:1-9, internal/aria/aria.go:21-41, internal/aria/aria.go:43-51, internal/aria/aria.go:84-119, internal/aria/aria.go:129-134, internal/aria/aria.go:182-216, internal/aria/aria.go:224-241, internal/aria/aria.go:275-300, internal/aria/client.go:17-19, internal/aria/client.go:35-64, internal/aria/client.go:73-76, internal/aria/client.go:116-129, internal/aria/prompt.go:14-32, internal/aria/prompt.go:45-74, cmd/aria/main.go:90-109, internal/console/templates/aria.html:31, internal/console/server.go:146, internal/console/handlers.go:725-746]
updated: 2026-12-01
verified_commit: 721745d
---
## Facts
- Split: Go computes every figure (Detect), the LLM only writes prose about the Report → internal/aria/aria.go:1-9
- Four flags, most severe first: bulk_deactivation, denial_burst, off_hours, high_volume → internal/aria/aria.go:43-51
- Bulk deactivation: 5 deactivate or delete by one caller in a 10-minute sliding window → internal/aria/aria.go:25-26, internal/aria/aria.go:182-190
- Denial burst: 5 denied results per caller in the window → internal/aria/aria.go:28, internal/aria/aria.go:194-201
- Off-hours: a mutation before 07:00, at or after 19:00, or on a weekend in the report timezone → internal/aria/aria.go:32-33, internal/aria/aria.go:224-231
- High volume: 50 total entries per caller in the window → internal/aria/aria.go:27, internal/aria/aria.go:211-216
- Thresholds are constants, not config; the comment favours a low bar that over-flags → internal/aria/aria.go:21-23
- MaxWindow (30 days) is the widest review; the console and the CLI -since both use it → internal/aria/aria.go:38-41
- Detect accepts entries in any order; maxCluster copies and sorts the times → internal/aria/aria.go:130-131, internal/aria/aria.go:236-241
- Event keeps actor token, action, result and target id only; before and after images are dropped → internal/aria/aria.go:290-300
- Examples are capped at 5 rows per flag → internal/aria/aria.go:35, internal/aria/aria.go:275-280
- Report.Truncated means older in-window entries may be missing; Report.InWindow is the uncapped window size when counted → internal/aria/aria.go:87-88
- MarkPartial: no-op below store.MaxPageSize, else counts the window with the same predicate → internal/aria/aria.go:108-119
- Partial notice text: console "Partial review" card → internal/console/templates/aria.html:31; CLI and prompt header "newest N of M" → internal/aria/prompt.go:63-68
- LLM config is read from ARIA_LLM_BASE_URL, ARIA_LLM_API_KEY, ARIA_LLM_MODEL; all three are required → internal/aria/client.go:35-56
- Enabled() reports presence only, never values; the console uses it to show the feature → internal/aria/client.go:59-64
- Client posts to {BASE_URL}/chat/completions with a Bearer key, 60s timeout, 1 MiB response cap → internal/aria/client.go:17-19, internal/aria/client.go:73-76, internal/aria/client.go:116-129
- Any OpenAI-compatible chat-completions endpoint works; the provider is not hard-coded → internal/aria/client.go:22-25
- System prompt bans advice, intent guessing and em-dashes; it narrates only the given facts → internal/aria/prompt.go:14-32
- Header (tenant, window, totals, partial note) is printed deterministically above the model text → internal/aria/prompt.go:45-74
- Quiet windows print Render output and make no LLM call → cmd/aria/main.go:90-93
- Console narration is POST /console/aria/narrate, which recomputes the report → internal/console/server.go:146, internal/console/handlers.go:725-746
