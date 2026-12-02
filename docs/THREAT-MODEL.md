# 🔒 Threat Model

This document walks SCIMage's trust boundaries, the assets on each side, the
threats that cross them, and the mitigations already in the code. It also states
the assumptions the design makes about its deployment and the risks it
deliberately leaves to the operator.

It is a working threat model for a self-hosted server and carries no formal
certification. The mechanisms named here are implemented and covered by tests;
[ARCHITECTURE.md](ARCHITECTURE.md) has the detail, and [SECURITY.md](../SECURITY.md)
has the reporting process.

<!-- toc -->
## 📑 Contents

- [Scope](#-scope)
- [Assets](#-assets)
- [Trust boundaries](#-trust-boundaries)
- [Threats and mitigations](#-threats-and-mitigations)
  - [B1: Identity provider to server](#-b1-identity-provider-to-server)
  - [B2: Server to Postgres](#-b2-server-to-postgres)
  - [B3: Server to webhook receiver](#-b3-server-to-webhook-receiver)
  - [B4: Operator to admin CLI](#-b4-operator-to-admin-cli)
  - [B5: ARIA](#-b5-aria)
  - [B6: Operator to admin console](#-b6-operator-to-admin-console)
- [Assumptions and residual risks](#-assumptions-and-residual-risks)

<!-- /toc -->

## 🎯 Scope

In scope: the SCIM HTTP server (`cmd/server`), the admin CLI
(`cmd/scimage-admin`), the webhook dispatcher, ARIA (`cmd/aria`), and the opt-in
admin console (`internal/console`), plus the Postgres schema they share.

Out of scope: the security of the identity provider itself, the TLS-terminating
proxy, the host OS, the Postgres deployment's own hardening, and the webhook
receiver. Each is an assumption listed at the end.

## 💎 Assets

| Asset | Why it matters |
| --- | --- |
| User and group PII | Names, `userName`, emails, and any registered extended attributes. The data the server exists to move. |
| Bearer tokens | The credential for the whole SCIM surface. Stored only as `sha256(secret)`. |
| Webhook signing secret | Lets a receiver trust a delivery. A leak allows forged change events. |
| Database credentials | Full access to every tenant's data. |
| Audit trail | `audit_log` and `admin_audit_log` are the record of who changed what. Their integrity is the point. |
| ARIA's LLM API key | A credential for an external service, and the channel audit-derived text travels over. |

## 🚧 Trust boundaries

```text
                        ┌──────────────── trusted (private) ────────────────┐
   Identity provider    │                                                    │
   (Okta / Entra) ──B1──▶  SCIM server ──B2──▶ Postgres ◀──B4── admin CLI    │
                        │       │                  ▲                          │
                        │       └──B3──▶ receiver  └──B5── ARIA ──B5'──▶ LLM  │
                        └────────────────────────────────────────────────────┘
   B1 crosses the public network. B3 and B5' leave the trusted zone outbound.
```

- **B1: IdP → server.** Public, authenticated. The primary attack surface.
- **B2: server → Postgres.** Private. Assumed not exposed to the network.
- **B3: server → webhook receiver.** Outbound, signed, to one configured host.
- **B4: operator → admin CLI → Postgres.** Off-network, direct to the database.
- **B5: ARIA → audit log** (read) and **B5': ARIA → LLM** (outbound).
- **B6: operator → admin console → Postgres.** A second authenticated listener,
  opt-in and bound to loopback by default, reaching the same admin surface as B4
  over HTTP instead of the CLI.

## 🔒 Threats and mitigations

### 🌐 B1: Identity provider to server

- **Spoofing a caller / stolen or forged token.** Tokens are
  `scimage_<keyID>_<secret>`; only `sha256(secret)` is stored. Verification looks
  up the row by key id and compares with `crypto/subtle.ConstantTimeCompare`
  against the stored hash, which is constant-time in both content and length,
  since the compare is over fixed-width digests. A malformed token (wrong prefix,
  empty key id or secret) is rejected before any lookup; an unknown key id, a
  revoked or expired token, a wrong secret, or a tenant that doesn't match the URL
  each fail in turn, so anything that isn't a live, correct token for this tenant
  fails closed.
- **Reaching another tenant's data (elevation / information disclosure).** The
  token must name the tenant in the URL, and *every* store query is scoped by
  `tenant_id`, including lookups by id. A valid token for one tenant naming
  another tenant's real resource id gets the same `404` as a made-up id, so the
  isolation is structural. Covered by cross-tenant tests.
- **Reaching an unauthenticated path.** `Routes()` wraps the whole SCIM surface
  in the token check, and unknown paths are rejected uniformly, so the SCIM
  handler has no before-auth path to probe and its responses don't distinguish
  real resources from invented ones to an unauthenticated caller. Three paths
  are mounted outside it on purpose: `/healthz`, `/readyz` and `/docs`. None
  carries tenant data.
- **Tampering via malformed payloads.** Every payload is validated against the
  expected schema before it touches the database. A body `id` that contradicts the
  path (which the spec makes read-only) is refused. Request bodies are capped
  (`1 MiB`) and individual attributes are length-bounded, so an oversized field
  can't become a `500` against an indexed column.
- **Repudiation.** Every create/replace/deactivate/delete on Users and Groups
  writes an `audit_log` row (actor, action, resource type, target id, timestamp,
  before/after) **inside the transaction that makes the change**, so the record
  and the change commit together or not at all. Refused mutations are recorded
  too, as `denied` rows written separately after any open transaction rolls
  back, so a burst of denials is visible. That write is best-effort: it ignores
  client disconnects, times out after 5 seconds, and logs a failure. A failed
  authentication (`401`) or a rate-limited request (`429`) writes no audit row
  and logs one warning with the key id, so those are visible
  in the logs. The audit actor's IP comes from the
  connection and ignores any caller-supplied `X-Forwarded-For`, which would
  otherwise let a caller forge the recorded origin.
- **Denial of service (authenticated).** Rate limiting is per authenticated
  caller (token-bucket), so one tenant's flood spends only its own budget. See the
  residual-risk note on pre-authentication volume.

### 💾 B2: Server to Postgres

- **Injection.** Queries are parameterized throughout `internal/store`; no SQL is
  built by string concatenation from request data.
- **Credential exposure.** The DSN comes from the environment, and the password is
  percent-encoded when assembled from parts so reserved characters can't corrupt
  the connection string. Credentials are never logged.

### 🔔 B3: Server to webhook receiver

- **Forged events at the receiver.** Deliveries are signed with HMAC-SHA256 over
  the timestamp, delivery id, event type and body. Signing the timestamp lets a
  receiver enforce freshness; signing the id and type keeps its dedup key and
  routing authentic. A configured endpoint requires a secret at startup, so
  nothing goes out unsigned.
- **Exfiltration via redirect (information disclosure).** The payload carries user
  attributes and is signed for the configured host only. Redirects are never
  followed: a `3xx` is reported for the operator and never chased to another host.
  Plaintext `http` is refused unless explicitly opted in for a local receiver.
- **A hostile receiver response.** The error body stored in `last_error` is read
  bounded, truncated in runes, and stripped of NUL and invalid UTF-8, so a
  malformed or oversized response can't stream unbounded data into a column or
  wedge a delivery.

### 🧰 B4: Operator to admin CLI

- **Repudiation of privileged actions.** Creating a tenant, issuing a token and
  revoking one each write an `admin_audit_log` entry in the same transaction as
  the action, naming a real operator by default (`$USER`, overridable).
- **Keeping the privileged surface off the SCIM listener.** Tenant and token
  administration is a CLI against the database, and the SCIM listener has no
  endpoint for it. The opt-in console exposes the same actions on a separate
  listener, covered in B6.

### 🤖 B5: ARIA

- **The advisory-only guarantee (tampering with decisions).** ARIA computes its
  signals in deterministic Go and calls an LLM only to narrate already-computed
  facts. The model has no path into the auth middleware or any mutating code, and
  cannot make or influence an authorization or provisioning decision. This is the
  central design property; wiring model output into a decision would break it.
- **Data leaving the boundary (B5', information disclosure).** ARIA sends
  audit-derived text (counts, timestamps, actor key ids) to the configured LLM
  endpoint. The endpoint is operator-chosen and can be a local model, so the
  operator decides whether any data leaves their environment at all. The API key
  comes from the environment like every other secret.

### 🛂 B6: Operator to admin console

- **Exposing a full-mutation admin surface over HTTP.** The console can view and
  mutate tenants, tokens and attributes, so it's a bigger surface than the SCIM
  listener. It's opt-in: it starts only when `CONSOLE_ADDR` is set, and the
  recommended value binds loopback so it isn't reachable off-host without a
  deliberate tunnel.
- **Spoofing an operator / stolen credential.** The console has its own
  system-wide credential in `console_tokens`, separate from any tenant's SCIM
  token and stored only as `sha256(secret)`. It's compared with
  `crypto/subtle.ConstantTimeCompare` and accepted as an HTTP Basic password or a
  Bearer header. Issue, list and revoke it with `scimage-admin console-token`.
- **Cross-site request forgery.** Browsers re-send Basic credentials on any
  request to the console, so a browser POST must come from a console page
  (checked with `Sec-Fetch-Site`, or `Origin` against the request's host), and
  clients that send neither header are checked by the token alone. Every POST
  must carry a stateless signed form token tied to the signed-in console key. A
  request the operator didn't initiate can't drive a change through their
  session. A reverse proxy in front of the console must forward the original
  `Host` header.
- **DNS rebinding.** A hostile page can re-point its own domain at the loopback
  console, and the browser then treats the console as same-origin. The page
  still sends its own domain as `Host`, so the console refuses any `Host` outside
  its allowlist with `421`, before auth. The allowlist is loopback names, the
  host of `CONSOLE_ADDR` and `CONSOLE_ALLOWED_HOSTS`
  ([Configuration](CONFIGURATION.md#-allowed-hosts-and-request-limits)).
- **Clickjacking, caching and content sniffing.** Every console response,
  including `401`s and error pages, carries `X-Frame-Options: DENY` and a
  `Content-Security-Policy` with `frame-ancestors 'none'`, so another site can't
  frame a console page and steer an operator's clicks. `Cache-Control: no-store`
  keeps tenant data and one-time token secrets out of browser and proxy caches
  (static assets set their own). `X-Content-Type-Options: nosniff` and
  `Referrer-Policy: same-origin` complete the set.
- **Oversized requests.** Console form posts are capped at 64 KiB, and both
  listeners cap request headers at 64 KiB, so a single connection can't hold
  1 MiB of header memory.
- **Repudiation of console actions.** Console mutations reuse the exact audited
  `store.*` functions the CLI calls, so each one writes its `admin_audit_log`
  entry in the same transaction as the change, no different from a CLI action.
  System-scope actions audit with no tenant, which is why migration 000012 made
  `admin_audit_log.tenant_id` nullable.
- **The `/docs` endpoint is unauthenticated by design.** It serves only the
  OpenAPI spec and Swagger UI for the public SCIM protocol and carries no tenant
  data, so it's not a data-exposure boundary. It sits on the SCIM listener, not
  the console.

## 🚨 Assumptions and residual risks

These are the edges the design leaves to the deployment. Each is a deliberate
boundary, noted here so an operator can close it.

- **TLS terminates upstream.** The server speaks HTTP and assumes a
  TLS-terminating proxy or load balancer in front. Set `SCIM_BASE_URL` so
  generated links stay `https` even though `r.TLS` is nil behind the proxy.
- **Postgres and the admin host are private.** B2 and B4 assume the database and
  the machine running `scimage-admin` are not exposed. Encryption at rest and
  Postgres hardening are the operator's responsibility.
- **Pre-authentication request volume.** Token verification does a database lookup
  *before* the per-caller rate limiter applies, so a flood of unauthenticated
  requests still costs a lookup each. A pre-auth limiter was considered and
  deferred; front the service with one at the proxy if this matters.
  `SCIM_REQUEST_TIMEOUT` (default 10s) and `DATABASE_MAX_CONNS` bound how long
  each of those lookups can hold a connection and how many can run at once, so
  a flood degrades into queued, timed-out requests rather than an unbounded
  pool. That narrows the blast radius; it doesn't throttle the flood itself.
  `/readyz` is likewise unauthenticated and touches the pool on each hit. That
  is standard for a readiness probe, but a load source to be aware of.
- **No optimistic concurrency.** `ETag` and `If-Match` are unsupported, so a
  client that reads a resource and later sends a `PUT` can overwrite changes made
  in between. Concurrent `PATCH` requests to one user or group run one after the
  other, because the store locks the row and applies the operations in its own
  transaction.
- **Token and secret custody.** A token is shown once and never recoverable; its
  security after issuance is the holder's. Rotation with overlap exists so a
  suspected-leaked token can be revoked without downtime.
- **The webhook receiver.** Once a signed event is delivered, what the receiver
  does with it, including whether it verifies the signature (`webhook.Verify` is
  provided), is outside this boundary.
