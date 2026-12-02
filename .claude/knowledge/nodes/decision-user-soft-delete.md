---
id: decision-user-soft-delete
kind: decision
title: Users are soft-deleted (deactivated); groups are hard-deleted
summary: DELETE on a user only sets active to false so history keeps the subject, while group DELETE is a real removal because the Group schema has no active attribute
tags: [decision, soft delete, deactivate, deactivation, delete, users, groups, history, audit, why, active]
links: [related:data-model-core-users-groups, related:module-store, related:decision-audit-in-transaction, documented_in:doc-architecture]
sources: [docs/ARCHITECTURE.md:96-97, internal/store/user.go:386-403, internal/store/group.go:457, internal/scim/handler.go:328-329, internal/scim/handler.go:468-470]
updated: 2026-12-01
verified_commit: 721745d
---
## Decision
- Users: DELETE is a soft delete that sets active to false → docs/ARCHITECTURE.md:96, internal/store/user.go:389-403
- Groups: DELETE is a real deletion, since the Group schema has no active attribute to soft-delete into → docs/ARCHITECTURE.md:97, internal/store/group.go:457
## Why
- Keeping the user row lets audit_log entries and history still point at a real subject → docs/ARCHITECTURE.md:96
- Deactivation is idempotent, so a retried delete succeeds → internal/store/user.go:386-388
