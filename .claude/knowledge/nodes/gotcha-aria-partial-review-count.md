---
id: gotcha-aria-partial-review-count
kind: gotcha
title: ARIA partial-review flag depends on a second, uncapped count
summary: A full 200-row read does not prove the window is complete, so ARIA counts the same window uncapped; a failed count still flags the review as partial
tags: [gotcha, aria, partial review, truncated, MaxPageSize, cap, count, audit window, newest N of M, race, delta badges]
links: [related:module-aria, related:entrypoint-cmd-aria-main, related:module-console, related:module-store, related:data-model-audit-log]
sources: [internal/aria/aria.go:101-119, internal/store/audit.go:198-248, internal/store/user.go:99, internal/console/handlers.go:666-677]
updated: 2026-11-28
verified_commit: 8d6850c
---
## Facts
- The list is capped at MaxPageSize (200) newest first, so a full batch may be the whole window or only its newest slice → internal/store/user.go:99, internal/aria/aria.go:108-111
- The count has the same predicate as the list but no LIMIT, so the two agree on what is in the window → internal/store/audit.go:228-248
- Count after read: a row inserted between the two only raises the count, so the flag can be a false positive, never a miss → internal/aria/aria.go:104-105, internal/aria/aria.go:117
- A failed count sets Truncated anyway, because hiding a bound is worse than overstating it → internal/aria/aria.go:112-115
- Console delta badges are skipped on a truncated window, since the shown count is capped → internal/console/handlers.go:675-677
