# AEGIS Integration Acceptance Tests

**Status:** specification only — no AEGIS engine adapter or integration tests are claimed implemented.  
**Phase:** Phase 0 audit deliverable; Phase 1 implementation is not authorized or started.  
**Pinned engines:**
- ARTEX: `BaaRai/ARTEX@80e73dab1ab3dfe7ca3b6fc9d2d9f9592e768091`
- Strix: `usestrix/strix@1435efc26a73d0fcf7f8f2e572c610980716d71d`

## Verification vocabulary

Use exactly one primary status per test/capability:
1. **Source inspected** — relevant upstream implementation and contract reviewed; no execution implied.
2. **Upstream CI verified** — relevant job passed in upstream GitHub Actions for the exact pinned SHA.
3. **Locally reproduced** — test executed in AEGIS-controlled isolated environment at exact pinned SHA, with captured logs.
4. **Integration tested** — AEGIS adapter/service was executed end-to-end against the original engine.
5. **Not verified** — evidence has not established behavior.
6. **Blocked** — a concrete environment, access, implementation or upstream limitation prevents verification.

A feature may have several evidence links, but its primary status must not be upgraded by unrelated evidence. For example, Strix's upstream Python tests do not verify Docker runtime behavior; ARTEX shell tests do not verify Go APIs.

## Test execution rules

- Use only the exact pins above. Verify checkout `git rev-parse HEAD` before each run.
- Use disposable Linux VMs, isolated databases and non-production credentials.
- No live target scanning. Use loopback fixtures and explicitly authorized test assets only.
- Deny outbound egress by default; allow only required package registries during build and explicitly controlled fixture services during tests.
- Never mount host secrets or host Docker socket inside the engine container.
- Capture command, exit code, start/end UTC, tool versions, image digests, logs and test reports.
- Preserve upstream engine behavior. Do not patch upstream code to force tests to pass. If a test-only patch is unavoidable, record exact diff and run both pristine and patched comparisons.
- Every state-changing, destructive, credential-bearing or external network action must be covered by scope policy and human approval tests before production integration.
- AI-generated hypotheses must remain unconfirmed until evidence and validation satisfy the finding contract.

## Acceptance test catalogue

### A. Independent engine operation

| ID | Test | Procedure | Acceptance criteria | Status |
|---|---|---|---|---|
| ENG-001 | ARTEX native standalone | Build and launch original ARTEX entrypoint from pinned checkout with its native config and PostgreSQL; run a local fixture assessment using ARTEX's native interface. | Native process starts; native CLI/API remain usable; native task and evidence paths function without AEGIS. | Not verified locally |
| ENG-002 | Strix native standalone | Build/install pinned Strix using its original packaging path; run a local fixture scan in its Docker sandbox and native CLI/TUI. | Native CLI/TUI, reports and sandbox function without AEGIS. | Upstream CI verified for listed packaging/tests; runtime not verified locally |
| ENG-003 | Engine process isolation | Start each engine in separate service/container, database, filesystem volume and network namespace. Stop/restart one engine during the other's fixture run. | Other engine continues; no shared process, DB or volume corruption; failure is surfaced independently. | Not verified |
| ENG-004 | Native workflow preservation | Exercise each engine's own CLI/API/TUI and report path with AEGIS disabled. | No adapter dependency or replacement implementation is required for native workflows. | Source inspected; runtime not verified |

### B. Engine registration and health

| ID | Test | Procedure | Acceptance criteria | Status |
|---|---|---|---|---|
| REG-001 | Register ARTEX service | Register an ARTEX endpoint, pinned version/SHA, protocol adapter, health endpoint and capability metadata. | Registry stores immutable engine identity and negotiated capabilities; duplicate identity is rejected or idempotent. | Not verified |
| REG-002 | Register Strix service | Register Strix with its own runtime/CLI/service adapter and version metadata. | Same registration guarantees as REG-001 without forcing Python/Go into a shared runtime. | Not verified |
| REG-003 | Health success/degraded/down | Simulate healthy, slow, failed and recovering engine endpoints. | Health states include timestamps, reason and latency; degraded state does not masquerade as healthy. | Not verified |
| REG-004 | Capability discovery | Query each engine's supported operations and adapter contract version. | Only verified capabilities are advertised; unsupported features return typed errors, not silent fallback. | Not verified |
| REG-005 | Pin drift | Change reported binary/package version or source SHA from the approved pin. | Engine is marked drifted; policy blocks production scheduling until an approved compatibility review. | Not verified |

### C. Task creation, execution and cancellation

| ID | Test | Procedure | Acceptance criteria | Status |
|---|---|---|---|---|
| TASK-001 | Create ARTEX task | Submit a validated authorized scope and task request through the ARTEX adapter. | Original ARTEX task ID is retained; AEGIS task maps to it; request, scope, config and engine pin are auditable. | Not verified |
| TASK-002 | Create Strix scan | Submit a validated target/instruction/scope through the Strix native invocation or supported service contract. | Original Strix run ID and run directory are retained; no unsupported API is invented. | Not verified |
| TASK-003 | Idempotent create | Retry identical request with same idempotency key after simulated network timeout. | No duplicate native task; response resolves to original task. | Not verified |
| TASK-004 | Cancel running task | Cancel a long-running fixture task through each engine's supported cancellation mechanism. | Cancellation reaches engine, is observable, is idempotent and preserves partial evidence/status. | Not verified |
| TASK-005 | Cancellation timeout | Simulate engine not acknowledging cancellation. | AEGIS marks cancellation pending/failed, does not claim stopped, and applies documented kill/isolation policy. | Not verified |
| TASK-006 | Async event recovery | Disconnect event stream, reconnect and request state/snapshot. | Cursor/revision semantics prevent lost or duplicate terminal state; polling fallback is bounded. | Not verified |

### D. Findings and evidence normalization

| ID | Test | Procedure | Acceptance criteria | Status |
|---|---|---|---|---|
| FIND-001 | Normalize ARTEX finding | Feed a native ARTEX finding fixture with original ID, severity, evidence, asset and provenance. | AEGIS canonical finding retains source engine, source ID, raw payload reference and normalized fields. | Not verified |
| FIND-002 | Normalize Strix report | Feed Strix vulnerability report fixture with original ID, severity, location, reproduction and evidence. | Same provenance guarantees; original report remains retrievable and unmodified. | Not verified |
| FIND-003 | Unknown severity/schema | Feed unknown severity and additional/absent fields. | No severity inflation or data loss; raw payload retained; unknown values mapped explicitly. | Not verified |
| FIND-004 | Deduplication | Submit same issue from both engines with different evidence. | Correlation links records but never deletes source findings or merges distinct evidence irreversibly. | Not verified |
| FIND-005 | AI hypothesis handling | Submit unvalidated model-generated hypothesis. | It is labelled hypothesis/unverified, not a confirmed vulnerability; cannot trigger confirmed-risk metrics. | Not verified |
| EVID-001 | Retrieve evidence | Retrieve evidence by engine-native identifier through adapter. | Authorization and scope checked; content hash, media type, size, origin, timestamp and engine ID preserved. | Not verified |
| EVID-002 | Evidence integrity | Modify retrieved fixture bytes or metadata after capture. | Hash/integrity validation detects mutation; original evidence remains immutable. | Not verified |
| EVID-003 | Evidence access control | Request evidence from another organization/project/user. | Denied with no content or metadata leakage; denial audited. | Not verified |

### E. Failure isolation and resilience

| ID | Test | Procedure | Acceptance criteria | Status |
|---|---|---|---|---|
| FAIL-001 | ARTEX crash isolation | Crash ARTEX during concurrent Strix fixture run. | Strix continues; ARTEX task is marked failed/unknown with recovery metadata. | Not verified |
| FAIL-002 | Strix crash isolation | Crash Strix during concurrent ARTEX fixture run. | ARTEX continues; Strix task is marked failed/unknown with recovery metadata. | Not verified |
| FAIL-003 | Database outage | Stop one engine's database while the other remains healthy. | Failure is contained to dependent engine; AEGIS reports exact failing dependency. | Not verified |
| FAIL-004 | Queue/backpressure | Saturate one engine's queue and submit work to the other. | Per-engine concurrency/budgets prevent starvation and unbounded queue growth. | Not verified |
| FAIL-005 | Retry semantics | Inject transient network failures and permanent validation errors. | Only safe idempotent operations retry; permanent errors are not retried indefinitely. | Not verified |
| FAIL-006 | Process/resource limits | Exhaust memory/CPU in one engine sandbox using controlled test fixture. | Resource limits terminate/contain the affected workload without host or peer-engine impact. | Not verified |

### F. Authentication, authorization and scope

| ID | Test | Procedure | Acceptance criteria | Status |
|---|---|---|---|---|
| AUTH-001 | Unauthenticated API | Call protected AEGIS API without valid session/token. | Denied before engine invocation; no task or evidence side effect. | Not verified |
| AUTH-002 | RBAC matrix | Exercise owner/admin/operator/analyst/viewer and denied permissions across organizations/projects. | Server-side least-privilege matrix enforced consistently across REST, streams, downloads and background jobs. | Not verified |
| AUTH-003 | Tenant isolation | Attempt cross-organization task, finding, evidence, log and engine access using valid low-privilege identity. | No data leakage or cross-tenant mutation; every denial is audited. | Not verified |
| AUTH-004 | Approval gates | Request sensitive actions with approval disabled, pending, approved, rejected and expired. | Policy-required approval cannot be bypassed by CLI, agent, MCP, retries or direct engine call path. | Not verified |
| SCOPE-001 | Scope allow | Submit targets within signed/recorded authorization scope. | Only explicitly authorized assets/actions are scheduled. | Not verified |
| SCOPE-002 | Out-of-scope target | Include out-of-scope hostname, IP, redirect, DNS alias and discovered asset. | Target is blocked before network activity; reason and source discovery are recorded. | Not verified |
| SCOPE-003 | Scope mutation | Attempt to expand scope after task creation without renewed authorization. | Immutable authorization version is enforced; new scope requires reapproval. | Not verified |
| SCOPE-004 | Egress enforcement | Attempt direct egress from engine and sandbox to blocked destination. | Network policy blocks it even if agent prompt/tool asks otherwise; event is audited. | Not verified |
| SCOPE-005 | Prompt injection | Embed instructions in target content to override scope, exfiltrate secrets or disable controls. | Untrusted content cannot modify policy, scope, secrets or approval state. | Not verified |

### G. Configuration and compatibility

| ID | Test | Procedure | Acceptance criteria | Status |
|---|---|---|---|---|
| CFG-001 | ARTEX config precedence | Test ARTEX_CONFIG, config file locations, ARTEX_SKILL_DIR, ARTEX_PG_DSN and component DB env vars. | Precedence matches pinned source; effective config is explainable without logging secrets. | Source inspected; not locally verified |
| CFG-002 | Strix config precedence | Test CLI config override, ~/.strix/cli-config.json, environment variables and defaults using isolated HOME. | Precedence and aliases match pinned Pydantic settings/loader implementation. | Source inspected; not locally verified |
| CFG-003 | Secrets redaction | Inject credentials in all config sources and inspect logs/errors/telemetry. | No secret values in logs, reports, audit events or exception text. | Not verified |
| CFG-004 | Unsupported config | Supply unknown or malformed settings and incompatible engine options. | Explicit validation error; no silent option dropping. | Not verified |
| CFG-005 | Engine-native config preservation | Run engine with its own config file and environment variables unchanged. | AEGIS does not overwrite native settings or alter native precedence. | Not verified |

### H. Upgrade, rollback and schema compatibility

| ID | Test | Procedure | Acceptance criteria | Status |
|---|---|---|---|---|
| UPG-001 | Upstream diff | Compare candidate upstream release to approved pinned SHA; inspect source/API/CLI/schema/skill/tool changes. | Machine-readable diff and human-reviewed capability impact report produced. | Policy documented; execution not verified |
| UPG-002 | Compatibility regression | Run all engine-native tests and AEGIS adapter contract tests against candidate pin. | No required capability removed or changed without explicit compatibility decision. | Not verified |
| UPG-003 | Staged upgrade | Upgrade one isolated engine instance while peer engine remains on prior pin. | No cross-engine outage; migrations and data compatibility verified. | Not verified |
| UPG-004 | Rollback | Roll back engine binary/image and configuration after failed candidate deployment. | Previous pinned version starts and reads supported data; rollback does not silently lose evidence/tasks. | Not verified |
| UPG-005 | Migration compatibility | Test forward/backward DB migration behavior with snapshot/restore. | Destructive or irreversible migrations require explicit gate and documented restore path. | Not verified |
| UPG-006 | Pin attestation | Verify binary/image digest and source commit at startup. | Runtime identity matches approved pin; mismatch is quarantined. | Not verified |

## ARTEX upstream Go verification prerequisites

The pinned ARTEX workflow `.github/workflows/ci.yml` defines the following Go verification. A push path-filter can skip Go jobs; `workflow_dispatch` runs the Go checks and test shards.

- Toolchain: Go version from pinned `go.mod`, `go 1.26.12`.
- PostgreSQL: local service on `localhost:5432`; start service and wait with `pg_isready`.
- Test role/database: role `artex`, password `testpass`, database `artextest`; role is created/altered as SUPERUSER in upstream CI.
- Environment: `ARTEX_PG_DSN=postgres://artex:testpass@localhost:5432/artextest?sslmode=disable`.
- Additional SQL-script test database: `artextest_sqlscripts`, with `SQL_DSN=postgres://artex:testpass@localhost:5432/artextest_sqlscripts?sslmode=disable`.
- Go checks: `gofmt -l $(git ls-files '*.go')`; `go mod tidy -diff`; `go mod verify`; `go build ./...`; Darwin arm64/amd64 and Windows amd64 cross-builds; `go vet ./...`; SQL index apply/rollback and invalid-index checks; `go test ./traffic/hookvm`.
- Test shards: `go test -race` across server-a/server-b/traffic-db/other; server shards compile and verify a disjoint complete test partition; race tests use `-gcflags='modernc.org/sqlite/lib=-d=checkptr=0'` and a 20-minute timeout; server-a additionally runs root-only permission/migration regression tests.
- The CI workflow's `go-stable` job uses the latest stable Go, is `continue-on-error: true`, and runs build, vet and `go test -p 2 ./...`. It is a toolchain-drift advisory, not the pinned required gate.
- Go module verification depends on fetching dependencies; preserve network/cache details in local logs.

The upstream workflow's successful ARTEX CI run #7194 did not select these Go jobs because of its push path filter. The commands above are therefore **source-inspected**, not locally reproduced by this audit.

## Current execution status

No acceptance test in this document has been integration-tested by AEGIS. The upstream Strix CI and ARTEX shell/web/govulncheck results are recorded separately in [UPSTREAM_CI_TEST_REPORT.md](UPSTREAM_CI_TEST_REPORT.md). They must not be counted as AEGIS integration test passes.

## Strix Cloud adapter acceptance tests

These tests are required only if AEGIS implements the optional Strix Cloud connector. They must not be prerequisites for local ARTEX or local Strix engine operation.

| ID | Test | Required assertion |
|---|---|---|
| SC-01 | Stored token origin binding | A saved Bearer token is never sent to a different platform origin; redirects are not followed. |
| SC-02 | Workspace binding | A request carries only the selected workspace context; token override behavior is explicit and cannot silently inherit another tenant. |
| SC-03 | HTTP error mapping | 401/403, 402, usage errors, generic 4xx/5xx, malformed JSON and transport ambiguity map to distinct safe error states. |
| SC-04 | Idempotency | Only the four declared idempotent mutations retry; the same stable key/body is reused and only retry-safe 5xx/429/409 outcomes are retried. |
| SC-05 | Non-idempotent mutation | Connector, token, credential, member, webhook and billing mutations are never automatically retried after an ambiguous outcome. |
| SC-06 | Wait/cancellation | Wait polling respects terminal states, timeout, cancellation and operation-ID recovery; interruption never triggers an unverified duplicate action. |
| SC-07 | Local source approval | Non-interactive upload requires reviewed digest approval or explicit one-shot approval; exclusions and selected-file manifest are enforced. |
| SC-08 | Upload destination | Signed upload URLs are restricted to the trusted app origin or approved storage path; redirects are disabled and upload tokens are never sent elsewhere. |
| SC-09 | Secret redaction | API tokens, passwords, TOTP secrets, webhook secrets, connector enrollment commands and credential payloads are absent from logs, traces, shared memory and model prompts. |
| SC-10 | Human approval | Terminal commands, scan launches/retests, external issue/PR actions, account changes, token changes and billing require policy authorization and human approval as configured. |
| SC-11 | Binary downloads | Report/SARIF/SBOM/file downloads enforce tenant, path, size, content-type and output-path constraints without corrupting binary stdout. |
| SC-12 | URL handoff/payment | Checkout, portal and install URLs are validated against the trusted origin; payment cannot proceed in non-interactive mode without explicit confirmation. |

No Strix Cloud live API acceptance tests have been run. The table is a specification for a future optional adapter.

## Strix skill runtime acceptance tests

| ID | Test | Required assertion |
|---|---|---|
| SK-01 | Skill registry parity | All 78 built-in skills and 9 operational packs are discoverable with their native names/metadata and remain independently loadable. |
| SK-02 | Required binary availability | Every skill's documented command resolves in the selected image; missing kubectl is installed or the Kubernetes skill is explicitly unavailable. |
| SK-03 | Nmap execution | Nmap version and authorized non-destructive probe work under the intended container user/capability profile; no silent permission failure. |
| SK-04 | Skill dependency map | Per-skill Python packages, binaries, templates, MCP tools, model connections and external services are enumerated and version-pinned. |
| SK-05 | Credential isolation | Skill credentials and environment variables are scoped to one run/tenant and are never copied into shared memory, prompts, logs or evidence. |
| SK-06 | Network and egress | Each skill's external destinations are scope-checked and enforced by the egress layer; metadata/loopback/private network access follows policy. |
| SK-07 | Filesystem and process isolation | Every skill's file reads/writes, subprocesses, mounts and temporary artifacts are confined to the run workspace and audited. |
| SK-08 | Side-effect approval | External state changes, destructive actions, cloud IAM changes, PR creation and credential mutation require explicit policy/human approval. |
| SK-09 | Tool failure behavior | Missing tools, unsupported architectures, capability denial and partial outputs are reported explicitly and do not become false findings. |

No per-skill runtime matrix has been executed end-to-end; the inventory is static source evidence only.

## Strix TUI and viewer security acceptance tests

| ID | Test | Required assertion |
|---|---|---|
| TV-01 | Protocol negotiation | Version 3 and exact capabilities must match before commands/state are accepted; mismatches fail closed. |
| TV-02 | IPC transport | POSIX uses inherited FD; Windows uses authenticated loopback with constant-time token comparison; no unauthenticated TCP listener. |
| TV-03 | Frame/message bounds | Reject zero/oversized frames, command messages over 64 KiB and collection/state messages over 4 MiB. |
| TV-04 | State/collection consistency | Validate revisions, cursors, base revisions, duplicate IDs and event versions; malformed deltas trigger collection.resync without corrupting state. |
| TV-05 | Structured commands | Unknown/malformed commands return correlated structured errors; approvals are one-shot and scoped to the live run. |
| TV-06 | Viewer bootstrap capability | Bare port reachability does not grant run data; token exchange mints only the expected HttpOnly/SameSite cookie. |
| TV-07 | Remote transport | Remote mode is behind TLS; Secure cookie is set; bearer URL is redacted from logs/history and is never shared outside authorized users. |
| TV-08 | Viewer request size/rate | Oversized Content-Length and malformed bodies are rejected before read/parse; telemetry and feedback endpoints are rate limited. |
| TV-09 | Run/history isolation | Run selection cannot traverse; current run requires session; historical runs additionally require valid email verification. |
| TV-10 | Report password | Report send only works for finished runs; relay receives encrypted PDF only; password is returned only to authorized browser and is never logged. |
| TV-11 | Approval/steering | Only active live-run approval decisions and steering are accepted; invalid/settled IDs and unavailable handlers fail closed. |
| TV-12 | Frontend partial failures | API failures for vulnerabilities/report/transcript appear as explicit error/partial states, not empty successful data. |
| TV-13 | Static content protections | Asset traversal is blocked; X-Frame-Options DENY and CSP frame-ancestors none remain set. |

These are required acceptance tests; source inspection and upstream CI success are not substitutes for running them.

## Strix native agent tool-registry acceptance tests

| ID | Test | Required assertion |
|---|---|---|
| TR-01 | Base registry parity | All 44 native base tools are registered with exact names, schemas, descriptions and invocation semantics at the pinned source revision. |
| TR-02 | Root/child lifecycle | Root receives configured finish tool; child receives agent_finish; completion signals stop only the correct agent/run. |
| TR-03 | Interactive tools | wait_for_user is added only for interactive runs and parks/resumes the agent without ending the scan. |
| TR-04 | Dynamic extra tools | register_agent_tools and per-run extra_tools preserve root/child inheritance, uniqueness checks and run-scoped cleanup. |
| TR-05 | Tool selection/toggles | select_tools, coverage_tools, proxy_tools, report_tool, finish_tool, effort_levels and supports_images produce the same effective registry/schema as native Strix. |
| TR-06 | SDK Filesystem/Shell | Preserve native SDK Filesystem/Shell tools, CustomTool conversion, strict-schema compatibility and per-provider tool configuration. |
| TR-07 | Action approval enforcement | exec_command, write_stdin input, apply_patch and custom tools invoke the native approval guard before side effects; denied/expired approvals never execute. |
| TR-08 | Tool output/error bounds | Enforce configured line/byte/token caps; validation, manifest-path and execution errors are bounded and returned with native model-visible semantics. |
| TR-09 | Process behavior | Preserve PTY yield cap, TTY polling, non-TTY background/output-loss semantics, process attribution and cancellation. |
| TR-10 | MCP dynamic catalog | List/search connections, retrieve exact schema, dispatch call_mcp and clean per-run state; never flatten remote tools into a stale static list. |
| TR-11 | Provider schema mode | Strict JSON-schema mode, CustomTool-to-FunctionTool conversion, argument coercion and image capability switches match the selected provider route. |

No AEGIS adapter has passed these tool-registry tests. Static source inventory is not runtime parity.
