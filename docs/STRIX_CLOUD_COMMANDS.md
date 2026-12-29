# Strix Cloud CLI Contract Audit

**Source pin:** `usestrix/strix@1435efc26a73d0fcf7f8f2e572c610980716d71d`  
**Source contract:** `strix/interface/cloud/spec.py`  
**Runtime:** `strix/interface/cloud/runner.py`, `http.py`, `arguments.py`, `render.py`, `source_scan.py`, `source_upload.py`, `billing.py`, `payment_proxy.py`, `platform_cli.py`  
**Extraction workflow:** [AEGIS cloud-contract run #2](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52508396530)  
**Machine-readable artifact:** [strix-cloud-contracts](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52508396530/artifacts/18138203233)

## Inventory totals

The declarative `SPEC` table contains **139 commands across 23 top-level groups**. The extractor loads the pinned `spec.py` module directly and serializes every command, HTTP method, path, query parameter, body parameter, binary flag, wait behavior, link handoff and idempotency flag.

| Metric | Count |
|---|---:|
| Commands | 139 |
| Top-level groups | 23 |
| GET | 65 |
| POST | 43 |
| DELETE | 15 |
| PATCH | 13 |
| PUT | 3 |
| Mutating commands (POST/PUT/PATCH/DELETE) | 74 |
| Commands with request body fields | 45 |
| Body fields | 166 |
| Required body fields | 39 |
| Commands with query fields | 26 |
| Query fields | 120 |
| Required query fields | 2 |
| Binary download commands | 5 |
| Hosted URL handoffs | 3 |
| Long-running wait/poll commands | 4 |
| Mutations marked idempotent | 4 |

### Command groups

| Group | Commands | Methods |
|---|---:|---|
| analytics | 3 | GET 3 |
| audit | 1 | GET 1 |
| billing | 6 | GET 2, POST 3, PUT 1 |
| chat | 16 | GET 8, POST 6, DELETE 1, PUT 1 |
| connectors | 5 | GET 3, POST 1, DELETE 1 |
| costs | 2 | GET 2 |
| domains | 15 | GET 5, POST 6, PATCH 2, DELETE 2 |
| integrations | 5 | GET 1, POST 3, DELETE 1 |
| knowledge | 10 | GET 4, POST 2, DELETE 2, PATCH 2 |
| license | 1 | GET 1 |
| llm-settings | 2 | GET 1, PUT 1 |
| org | 8 | GET 3, POST 1, DELETE 2, PATCH 2 |
| pr-reviews | 6 | GET 4, POST 1, PATCH 1 |
| repos | 10 | GET 5, POST 2, DELETE 1, PATCH 2 |
| scans | 16 | GET 9, POST 6, DELETE 1 |
| schedules | 7 | GET 3, POST 2, DELETE 1, PATCH 1 |
| settings | 2 | GET 1, PATCH 1 |
| supply-chain | 1 | GET 1 |
| tokens | 3 | GET 1, POST 1, DELETE 1 |
| uploads | 3 | POST 2, DELETE 1 |
| vulns | 9 | GET 3, POST 5, PATCH 1 |
| webhooks | 6 | GET 3, POST 1, DELETE 1, PATCH 1 |
| workspaces | 2 | GET 1, POST 1 |

## Request and response behavior

- API requests use `{app_url}/api/v1{path}`.
- Authentication is a Bearer token supplied by `--token`, `STRIX_API_TOKEN`, or the saved cloud login record. The saved token is bound to its issuing platform origin; the CLI refuses to send it to a different configured origin.
- The selected workspace is carried in `X-Strix-Workspace` when the CLI has an explicit/saved workspace binding.
- Default request timeout is 120 seconds; `--timeout` accepts a finite positive value.
- Requests disable redirects. Query booleans are serialized as lowercase `true`/`false`; POST/PUT/PATCH bodies are JSON.
- A successful non-binary response must have JSON content type and parse as JSON. Binary operations stream data; five commands are marked binary (chat file download/archive, scan report/SARIF, repository SBOM). Audit exports additionally support CSV, NDJSON/JSONL, Snowflake and Splunk formats.
- Error exit codes: success 0, general error 1, usage 2, authentication 4, payment 5; Ctrl+C returns 130. HTTP 401/403 map to authentication errors; HTTP 402 or the credit-limit code maps to payment-required; other non-2xx responses map to general errors.
- Error parsing accepts `detail`, `error`, nested error `message`, and `code`/`error_code`; successful JSON response schemas are not declared in the command table.
- Default wait polling interval is 15 seconds; default total wait timeout is four hours. Terminal states include completed, failed, cancelled/canceled, stopped, error, expired and succeeded. If waiting is interrupted or fails, the CLI reports the operation ID/status as unknown and instructs the caller to check status before retrying.

### Idempotency and retry behavior

Four commands are marked idempotent in the pinned spec:

- `scans start`
- `scans rerun`
- `schedules create`
- `schedules trigger`

For these commands, the CLI supplies or accepts a stable opaque idempotency key. The server contract described in the source binds that key to the authenticated actor and exact request body. The runner retries only ambiguous transport failures and retry-safe 5xx/429/409 responses, using two short delays (0.25 and 1 second) after the initial attempt. Do not add automatic retries to other mutations.

## Sensitive operations and data handling

The following are operationally sensitive and must not be treated as ordinary read-only CLI calls:

- `chat terminal`: sends a terminal command to a chat session's sandbox.
- `chat credentials set/clear`: attaches or removes saved test-user credentials. Test-user creation/update fields include password, TOTP secret and MFA email.
- `domains add/update/remove/verify` and `domains test-users ...`: change asset scope and test identities; provisioning and verification affect external services.
- `scans start/rerun/cancel/delete`, vulnerability retests and PR review start: launch, modify or terminate security work.
- `vulns fix-pr`, `vulns push/push-bulk`, and `vulns update`: create external pull requests/issues or change vulnerability status/severity.
- `connectors create/delete`, `integrations connect/disconnect/install/validate`, webhooks and repository settings: alter external integrations and network connectivity.
- `tokens create/revoke`, organization member/invitation changes, and webhook secret creation: manage access and credentials.
- Billing checkout, top-up and auto-top-up update can initiate or authorize payments.

The default credential renderer summarizes attached credentials without exposing their secrets. JSON mode intentionally emits complete credential metadata, including secrets returned by the API. Token, webhook-secret and connector enrollment-command outputs receive one-time-secret warnings, but this is not a substitute for log redaction. AEGIS must keep credentials out of shared memory, findings, evidence, prompt history, telemetry and normal application logs.

### Source upload approval

Local source uploads have a separate approval flow:

- The CLI builds a source manifest and compressed bundle, supports exclusions and opt-in inclusion of hidden, sensitive and archive files, and can show a dry-run file list.
- Interactive mode asks for explicit confirmation. Non-interactive mode requires `--approve-sha256` for the reviewed bundle digest or `--yes` for a deliberate one-shot approval of the snapshot built by that invocation.
- The upload URL is validated to the trusted app origin or managed Supabase storage path; redirects are disabled.
- If scan launch is definitively rejected, the staged upload is deleted. If the request outcome is ambiguous, the upload is retained for recovery rather than risking data loss or a duplicate scan. The temporary local bundle is removed at close.

### Hosted URL handoffs and billing

Three commands return URLs intended for a person: billing portal, checkout subscription, and integration installation. The CLI validates the URL against the trusted origin/safe-URL policy, prints it, and opens a browser only in interactive mode. Billing top-up has an explicit non-interactive `--yes` confirmation path or `--no-pay` challenge-only mode.

## AEGIS integration requirements

1. Treat Strix Cloud as an optional, separate SaaS integration; it is not the local Strix engine API and must not be required for local engine operation.
2. Store cloud tokens in a dedicated secret store with per-tenant binding; never reuse Strix SaaS credentials as ARTEX/Strix local engine credentials.
3. Require explicit human approval for terminal commands, credential attachment, external account changes, scan launches, retests, fix-PR/issue pushes, token creation/revocation and billing.
4. Preserve operation IDs and ambiguous-outcome states; do not blindly retry non-idempotent mutations.
5. Redact credentials and one-time secrets before logs, memory, traces, reports or model context. Permit reveal only through an explicitly authorized secret-view operation.
6. Keep binary downloads and source uploads streaming; enforce file size, content type, path, tenant, storage-origin and retention limits.
7. Map response payloads and error codes per operation before exposing a unified AEGIS API. The declarative command table does not define complete success/error response schemas or server-side authorization behavior.

## Completeness limits

This is a full extraction of the 139 declarative CLI command definitions at the pinned revision, not a full audit of the managed platform's server-side OpenAPI implementation. Response schemas, pagination consistency, object-level authorization, tenant isolation, rate limits, server idempotency persistence, and each endpoint's database/external side effects still require server-side contract evidence or live authorized integration tests.
