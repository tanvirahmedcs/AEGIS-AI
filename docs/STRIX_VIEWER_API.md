# Strix Local Viewer HTTP API Contract

**Pinned source:** `usestrix/strix@1435efc26a73d0fcf7f8f2e572c610980716d71d`  
**Primary implementation:** `strix/interface/viewer/server.py`, `auth.py`, `cli.py`, `run_data.py`  
**Verification:** source inspected; no live viewer integration test claimed.

## Transport and session model

- Python `ThreadingHTTPServer`; host/port are configured by the launcher. The viewer defaults to loopback in local use, selects an ephemeral port when requested or when the preferred port is unavailable, and runs on a daemon thread with caller-owned lifecycle.
- A per-process unguessable session capability is exchanged for a port-specific cookie when the browser opens the viewer URL with its bootstrap token. The cookie is HttpOnly and SameSite=Strict; it is cleared through `POST /api/auth/forget`.
- Session-cookie validation is constant-time. The token is not a general authorization grant: email verification separately unlocks historical run data/report delivery.
- Security headers include `X-Frame-Options: DENY` and CSP `frame-ancestors 'none'`. Static path resolution is constrained to the configured bundle directory.
- The server is HTTP, not a built-in TLS terminator; the cookie does not set `Secure` for the local HTTP flow. Do not expose the viewer directly to untrusted networks. Use a protected local tunnel/reverse proxy and enforce network isolation.
- Viewer steering and approval routes require callbacks supplied by the TUI/controller. A standalone viewer without those callbacks cannot steer agents or decide approvals.

## GET routes

| Route | Session / verification | Request | Response / behavior |
|---|---|---|---|
| `GET /api/runs` | No session required for locked teaser; verified session unlocks details | None | Run list payload; without verification only locked teaser/count information is exposed. |
| `GET /api/capabilities` | No session | None | `can_steer` boolean reflecting whether a steer callback is configured. |
| `GET /api/auth/status` | No session returns unverified status; session reads current auth | None | `verified`, email and verification state. |
| `GET /api/run` | Valid session required; historical run also requires verified email | `run` query parameter (optional/current run default) | Run summary/state; 401/403/404 on auth, access or lookup failure. |
| `GET /api/vulnerabilities` | Same as `/api/run` | `run` query parameter | Vulnerability/report data for the selected run. |
| `GET /api/report` | Same as `/api/run` | `run` query parameter | Markdown report content. |
| `GET /api/transcript` | Same as `/api/run` | `run` query parameter | Transcript/live state assembled from run data. |
| `GET /api/approvals` | Valid session required | `run` query parameter | Pending approval records; decision capability only when the selected run is the active running scan and a callback exists. |

## POST routes

| Route | Session / verification | JSON body | Behavior / important responses |
|---|---|---|---|
| `POST /api/event` | No viewer session required | `event` name and `properties` object | Only allowlisted telemetry events and property keys are forwarded; sensitive/free-form fields are not forwarded. Returns 204. |
| `POST /api/auth/otp/start` | Valid session required | `email` | Starts email OTP flow; invalid email 400; relay/service errors mapped to response. |
| `POST /api/auth/otp/verify` | Valid session required | `email`, `code` | Verifies OTP and stores verified auth token; invalid code 400; success returns verified state. |
| `POST /api/auth/forget` | Valid session required | Empty/ignored body | Clears email-verification state; returns success. |
| `POST /api/report/send` | Valid session and verified email required | `run` (optional) | Only finished runs; builds encrypted PDF and sends it through relay. Unknown run 404; unfinished run 409; response returns report filename/password to the authorized browser session. |
| `POST /api/feedback` | Valid session required | `email`, `message` | Email/message validation; message bounded to 5,000 characters; feedback relay call; telemetry after successful submission. |
| `POST /api/agents/steer` | Valid session and configured steer callback | `agent_id`, `message` | Message bounded to 4,000 characters; queues steering message; no callback returns 403; response indicates whether delivery succeeded. |
| `POST /api/approvals/decide` | Valid session and configured approval callback | `approval_id`, `approved`, optional `run` | Run must be current and non-terminal; validates approval state, then resolves through controller callback. Invalid/missing approval 400; stale/terminal run 409. |

Unknown API paths return 404. Malformed/empty JSON is parsed as an empty object and rejected by handler validation where required. Unhandled exceptions are converted to generic 500 responses; internal exception detail is not returned to the browser.

## Access-control observations

1. A process session capability gates the browser session; email OTP verification gates historical run data and report sending.
2. `/api/runs`, `/api/capabilities`, `/api/auth/status` and telemetry `/api/event` have intentionally limited unauthenticated behavior.
3. Historical run access is separate from the current run. A valid session without verified email cannot read historical report/transcript/vulnerability data.
4. `/api/agents/steer` and `/api/approvals/decide` are callback-gated and are not standalone agent-control APIs.
5. Report delivery returns a password to the authorized browser session; protect browser session, relay and generated PDF paths accordingly.
6. HTTP-only local session cookies do not make an exposed network listener safe. The local viewer should remain loopback-bound or be placed behind a secure authenticated transport.

## Lifecycle and integration requirements

- The launcher owns server thread startup/shutdown and passes the session capability through the browser bootstrap URL.
- AEGIS must not assume the viewer is a general REST service or use it as the engine's task API. It is a local presentation/control surface tied to a specific run.
- An AEGIS adapter should use native Strix report/run artifacts or documented CLI output for evidence ingestion, not scrape the viewer UI.
- Any future remote exposure needs explicit TLS, origin/CSRF policy, secure-cookie behavior, session revocation and authorization review.

**Status:** all 16 API route registrations (8 GET, 8 POST) source-mapped. Request/response behavior above is source-inspected; no live viewer session, relay OTP or report-send integration was executed.
