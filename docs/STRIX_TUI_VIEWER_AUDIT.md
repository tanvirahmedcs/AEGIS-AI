# Strix TUI IPC and Local Viewer Contract Audit

**Source pin:** usestrix/strix@1435efc26a73d0fcf7f8f2e572c610980716d71d  
**TUI protocol:** protocol version 3  
**Primary source:** strix/interface/tui/internal/protocol/protocol.go, strix/interface/tui/backend/{server,controller,protocol,projection}.py, strix/interface/tui/internal/app/*.go, strix/interface/tui/{runtime,sidecar}.py  
**Viewer source:** strix/interface/viewer/{server,auth,cli,transcript}.py and frontend/src/data/serverSource.ts

## TUI IPC protocol

### Envelope and negotiated capabilities

The Go and Python sides negotiate protocol version **3** before state or command traffic. The hello message must match the exact capability list:

- state-revisions
- collection-deltas
- structured-command-errors
- agents-collection
- action-approvals

The envelope fields are version, type, request_id and payload. A version or capability mismatch is rejected; there is no silent downgrade.

### Message and state types

The protocol defines:

- Envelope, Message, Agent, Connection, Event, Hello, Approval
- Snapshot and StateUpdate
- CollectionBootstrap, CollectionOperation and CollectionDelta
- CommandError and CommandResult

The snapshot carries setup/scan state, targets, working directory, pending mount, instruction, scan mode, budget, max turns, scope mode, diff base, model, Caido URL, messages, usage, subscription state, MCP connection status, viewer status/URL, error and projection-truncated flag. Agents, events and vulnerabilities are sent as separate collections rather than duplicated in the snapshot. Connection objects expose only name, tool count and dead/reconnect-failed state, not MCP connection secrets or configuration.

### State revision and collection protocol

- State updates carry a monotonically increasing revision.
- Large collections use cursor-based bootstrap frames with revision, cursor, next_cursor and done.
- Collection deltas carry collection, base_revision, revision, cursor, next_cursor, done and operations.
- Supported collection names in the Go client are agents, events and vulnerabilities.
- The client rejects stale/mismatched revisions, duplicate event IDs, invalid item IDs and non-increasing event versions; it requests collection.resync when a bootstrap/delta cannot be safely applied.
- Structured command errors carry code, message and retryable; command results correlate by request_id and include ok, command, result and error.

### IPC transport and bounds

- POSIX uses an inherited file descriptor; it does not create a listener, network address or authentication secret.
- Windows uses a loopback connection and a per-process STRIX_TUI_TOKEN; the supplied token is compared using constant-time HMAC comparison.
- The frame is length-prefixed. The Go client enforces a 64 KiB command-message cap and a 4 MiB collection/state cap.
- The hello handshake verifies protocol version and exact capabilities. Unknown/oversized/malformed messages are rejected.
- The Python backend sanitizes projected terminal text and bounds state/collection projections.

### Command surface

The TUI client/backend command vocabulary includes:

- setup.add_target
- setup.set_instruction
- setup.start
- setup.confirm_mount
- agent.send_message
- agent.stop
- approval.decide
- viewer.open
- app.quit
- collection.resync

The backend controller validates required strings and setup mutability, routes unknown commands to structured errors, and resolves approvals through the coordinator's action-approval guard. The TUI presents approval summary/category/risk/expiry and records terminal decisions. The snapshot includes the configured approval-on-timeout policy.

### Interaction model

Documented primary bindings include F1 help; Ctrl+C/Ctrl+Q quit; Ctrl+O open/attach viewer; Tab/Shift+Tab focus; Esc back/cancel; Up/Down selection/history; Enter/Space activate; PgUp/PgDn and Home/End navigation; mouse wheel/click. Contextual overlays and panels add additional bindings.

## Local viewer HTTP contract

The viewer uses Python's standard-library ThreadingHTTPServer. It serves the SPA and reads run data from disk on each request. The frontend uses same-origin relative fetches and polls JSON endpoints approximately once per second; it does not use SSE. Polling stops when the run is finished.

### GET routes

| Route | Behavior and access |
|---|---|
| /api/runs | Returns locked/count only until the process session is held and email verification is valid; then returns run history. |
| /api/capabilities | Returns whether live steering is available. It exposes only a boolean capability. |
| /api/auth/status | Without session returns verified=false/email=null; with session returns local verification status/email. |
| /api/run | Current or selected run summary; requires session. Historical runs also require email verification. |
| /api/vulnerabilities | Vulnerability records; same session/history gates. |
| /api/report | Markdown report; same session/history gates. |
| /api/transcript | Transcript agents/events/approval history; same session/history gates. |
| /api/approvals | Live pending approval state only when the viewer is attached to an active run and approval callbacks exist; otherwise non-decision state. |

### POST routes

| Route | Behavior and controls |
|---|---|
| /api/event | Anonymous telemetry allowlist only: CTA/email lifecycle/agent-steered event names and known props. Email, OTP code and report body are not forwarded. No session check. |
| /api/auth/otp/start | Session required; validates non-empty email; relays OTP request. |
| /api/auth/otp/verify | Session required; validates email/code; stores returned token and expiry. |
| /api/auth/forget | Session required; clears local verification record. |
| /api/report/send | Session and verified auth required; completed runs only; sends encrypted PDF bytes to relay and returns PDF password only to the authorized browser. |
| /api/feedback | Session required; non-empty email/message; message truncated to 5,000 characters; relays feedback. |
| /api/agents/steer | Session required; validates agent ID and message up to 4,000 characters; unavailable outside a live TUI-launched scan. |
| /api/approvals/decide | Session required; validates approval ID and boolean decision; only active run; rejects unknown/already-settled decisions. |

Unknown POST routes return 404. Handler exceptions return generic 500 responses. Relay error codes map to 400/401/403/413/429/502 responses. Static paths are resolved under the bundle root; traversal outside the static root is rejected. Unknown non-asset routes fall back to index.html for SPA deep links.

## Security controls observed

- Per-process 32-byte random bootstrap capability; the initial authorized URL exchanges it for a port-specific HttpOnly, SameSite=Strict session cookie.
- The API does not trust port reachability alone. Run data, steering, report send and approval decisions require the session cookie.
- Historical run names/details require a second email-verification gate. Auth token is stored at ~/.strix/viewer-auth.json with mode 0600; expired/malformed records fail closed.
- Path traversal is blocked for both run selection (only direct child run directories with a record) and static asset resolution.
- X-Frame-Options DENY and CSP frame-ancestors 'none' are set.
- Steering and feedback message lengths are capped; report send rejects unfinished runs.
- The event endpoint forwards only whitelisted event names/known properties and does not forward email, code or report body.
- Approval decisions are restricted to the current active run and are delegated to the action-approval guard.

## Findings and residual risks

1. **Bootstrap token in URL query:** authorized_url places the per-process capability in the query string. Sharing the URL grants the recipient the viewer's session authority, including live steering/approval controls when available. Browser history, copied URLs and request-path logging are potential exposure channels. Treat the link as a bearer secret.
2. **Cookie lacks Secure attribute:** Set-Cookie is HttpOnly and SameSite=Strict but does not set Secure. The built-in server is plain HTTP. Keep it loopback-only by default; remote exposure must use a properly configured TLS reverse proxy and a protected link.
3. **No explicit POST body-size limit:** _read_body trusts Content-Length and reads the declared body before route-specific message truncation. Feedback/steer character caps do not protect the initial JSON body read. Add a strict request-body cap and reject invalid/oversized Content-Length before reading.
4. **Unauthenticated telemetry endpoint:** /api/event does not require the session cookie. Its allowlist and PII filtering are good controls, but request-size and rate limits should still be added to prevent resource abuse.
5. **Sensitive report password response:** report/send returns the encrypted PDF password to the browser session. Do not log response bodies, capture them in traces, or copy them into model context.
6. **Frontend partial-load suppression:** fetchAll catches failures from vulnerability/report/transcript endpoints and substitutes empty/null values. This avoids a total UI crash but can make endpoint failures look like empty data; expose explicit partial-load/error states.
7. **Remote viewer exposure:** the viewer has no built-in TLS or account system. Its token URL is an operator capability, not a multi-user authentication platform. AEGIS must not expose it directly to untrusted networks.

## AEGIS preservation requirements

- Keep the native TUI sidecar as a separate process/runtime; do not reimplement it as a simplified AEGIS terminal panel.
- Preserve protocol v3 handshake, exact capabilities, state revisions, collection chunk/delta/resync semantics, structured errors, command IDs, message limits, approval prompts and native keybindings.
- Keep POSIX inherited-FD and Windows authenticated-loopback transports; never expose the TUI control channel as an unauthenticated TCP service.
- Keep viewer run/history/auth/approval/report semantics. Add request-body/rate limits and secure remote transport before any production exposure.
- Keep local viewer auth and Strix Cloud auth separate. Viewer verification is not AEGIS tenant authentication.
- Preserve all native frontend components and same-origin API semantics; surface partial-load failures rather than silently presenting empty findings/transcripts.

## Verification status

The exact-pin Strix CI reproduction passed TUI gofmt/vet/build/race tests and viewer frontend build. This verifies the upstream test/build surfaces. It does not constitute a live network exposure test, browser security test, request-size DoS test, cross-run authorization test, or AEGIS adapter integration test.
