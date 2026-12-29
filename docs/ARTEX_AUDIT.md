# ARTEX Audit — pinned source inventory and open contracts

**Pin:** `BaaRai/ARTEX@80e73dab1ab3dfe7ca3b6fc9d2d9f9592e768091`. This is a source-level audit snapshot, not a runtime-verification report.

## Confirmed inventory

| Area | Source locations | Confirmed facts | Status |
|---|---|---|---|
| API | `server/server.go`, `server/routes.go`, helper route files | 342 permission-wrapped API route registrations: 328 in server.go, 14 in helper files (7 finding_traffic, 5 sharedbrowser_api, 2 side_questions); one SPA fallback route is outside the API. | Partial |
| Authorization | `server/routes.go` | Registration helper rejects missing permission; middleware distinguishes public/authenticated principals and denies unknown permission. | Shared mechanism inspected; per-handler mapping open |
| Agent runtime | `agent/planner.go`, `agent/worker.go`, `agent/assembly.go` | Planner/worker architecture; native tool augmentation and deferred MCP metadata. | Partial |
| Tool registry | `agent/tools.go`, `agent/toolcatalog.go`, `agent/assembly.go` | Built-ins plus skill/MCP augmentation, database overrides, filters, optional tool-RAG, unlock callbacks, cleanup and panic guard. | Partial |
| Graphs | `db/assets.go`, `db/explorations.go` | Asset and exploration graphs are separate stores. | Partial |
| Persistence | `db/migrations/`, `db/schema.sql` | 52 SQL migration files plus baseline schema. | Count verified; migration semantics open |
| Entrypoints | `cmd/*/main.go` | 13 executable entrypoints. | Names inventoried; full CLI contracts open |
| Skills | `skills/` | 23 skill documents. | Names inventoried; per-skill effects/deps open |
| Config | `config/config.go` | Config precedence and PostgreSQL/skill/JWT/proxy/frame-ancestor variables inspected. | Partial |
| Proxy/evidence/sandbox | `traffic/`, `intercept/`, `evidence/`, `sandbox/`, `landlock/`, `egress/` | Native traffic capture, evidence, OS sandbox and egress controls. | Detailed behavior map open |
| LLM | `llmpool/`, `llmpolicy/`, `llmrec/`, provider handlers | Provider profiles, policy, recording and failover-related code. | Provider matrix open |

## API contract acceptance requirements

For each concrete route (not just each registration expression), capture method/path, handler symbol, request DTO and validation, query/path/multipart fields, response DTO/status/error schema, permission and middleware, side effects, DB/file/external writes, background jobs, pagination, limits, idempotency, rate limits, streaming protocol/event schema/reconnect/cancel behavior, and native frontend consumers.

The 342 API registrations and shared permission mechanism do **not** establish that every handler has been inspected. Handler-level request/response/effect/stream mapping remains incomplete.

## Remaining agent/tool/provider/CLI inventory

- Every agent/planner/worker constructor, role, prompt, spawn/delegation path, lifecycle and cancellation behavior.
- Every tool schema, permission/scope check, side effect, timeout, output, error and cleanup path; include dynamic MCP, skill unlock, DB overrides and filters.
- Every LLM provider/model profile, env/config key, auth mode, tool/vision/stream capability, retry/failover, token/cost behavior and error mapping.
- All 13 CLI entrypoints: flags, positional grammar, env, stdin/stdout protocol, exit codes, filesystem/network effects.
- All migrations: schema changes, constraints, data transforms and rollback/compatibility implications.

Previously inspected config variables: `ARTEX_CONFIG`, `ARTEX_SKILL_DIR`, `ARTEX_PG_DSN`, `ARTEX_PG_HOST`, `ARTEX_PG_PORT`, `ARTEX_PG_USER`, `ARTEX_PG_PASSWORD`, `ARTEX_PG_DBNAME`, `ARTEX_PG_SSLMODE`, `ARTEX_JWT_KEY_DIR`, `ARTEX_TRUSTED_PROXIES`, `ARTEX_FRAME_ANCESTORS`. File precedence and skill directory precedence are documented in [deep-dive addendum](PHASE0_DEEP_DIVE_ADDENDUM.md).

## Dependency/license evidence

Pinned `go.mod` declares Go 1.26.12. Direct requirements include Norma v0.4.11 (with a replace directive), Brotli v1.3.0, AWS SDK v2 modules, JWT v5.4.0, UUID v1.6.0, pgx v5.13.0, go-mitmproxy v1.9.6, miekg/dns v1.1.74, dnsx v1.3.1, OpenTelemetry v1.48.0, x/crypto v0.62.0, x/net v0.65.0, x/text v0.45.0, protobuf v1.36.12, modernc SQLite v1.64.0 and mvdan shell v3.15.0, plus additional indirect requirements. Exact transitive graph and license inventory require parsing go.mod/go.sum with tooling at the pin.

ARTEX is AGPL-3.0 per project licensing inventory. No transitive license scan or advisory scan has been run; no SBOM is available.

## Runtime status

No build or test executed. Available Go is 1.23.2, below the pinned go.mod's 1.26.12. GitHub DNS/network is unavailable, so the exact pinned source could not be checked out locally. This is an environment block, not a pass or test failure.


## Upstream CI evidence for exact pin

GitHub Actions run #7194 for this exact commit completed successfully. Jobs/steps observed:
- `shell`: ShellCheck and listed shell test scripts passed.
- `web`: extension tests, `npm ci`, Biome, TypeScript, node test runner and static build passed.
- `govulncheck`: completed successfully.
- `go-test`, `go-stable`, `go-checks`, `go`, `helm`, `jepa`: skipped by workflow conditions.
- `changes`: completed successfully.

This is partial upstream CI evidence. The Go test/build jobs did not run in this workflow, so do not report ARTEX's Go runtime or all engine tests as passing. Link: [ARTEX run #7194](https://github.com/BaaRai/ARTEX/actions/runs/52473663424). The govulncheck job's success does not replace a full SBOM, license or image scan.


### Supply-chain and govulncheck detail

Pinned `go.mod` contains 87 requirement entries; pinned `go.sum` contains 238 checksum entries covering 117 unique module path names. Full requirement list and blob SHAs are in [DEPENDENCY_INVENTORY.md](DEPENDENCY_INVENTORY.md).

The exact-pin CI govulncheck job used Go **1.27.5** (the action inputs specify `go-version: stable` and `go-version-file: go.mod`; the log warns only `go-version` is used) and ran `govulncheck -C . -format text ./...`. Output: **“No vulnerabilities found.”** This is positive evidence for that govulncheck run at that time, not a complete CVE audit or license scan. ARTEX Go tests/build remain unverified because the corresponding CI jobs were skipped.


### ARTEX workflow detail

The CI run used Ubuntu 26.04. The govulncheck job used Go 1.27.5 (stable override) and explicitly reported “No vulnerabilities found.” The Go suite was not run in that push workflow because the path filter did not select Go-related jobs; those jobs were skipped, not passed.


## ARTEX Go CI gate — complete source-level reconstruction

**Pinned source:** `80e73dab1ab3dfe7ca3b6fc9d2d9f9592e768091`, `.github/workflows/ci.yml` (blob `4589a5d8265c204b4c41c27b3c9ab741d198ce45`).

### Why Go jobs were skipped in CI run #7194

The `changes` job uses `dorny/paths-filter`. The `go` filter excludes docs, web, extension, screenshots, benchmark/posture scripts and top-level Markdown. The Go gate runs on `workflow_dispatch`, a failed path-filter job, or a push/PR with `go != false`. The #7194 push changed docs/shell/web areas and did not select the Go gate. Thus `go-checks`, all four `go-test` shards and the required `go` gate were skipped. This was a path-filter decision, not a Go test failure.

### Pinned Go checks job

- Go toolchain: `go-version-file: go.mod`; manifest declares Go 1.26.12.
- PostgreSQL: runner-local PostgreSQL service; `systemctl start postgresql`; readiness via `pg_isready -h localhost -p 5432`.
- Role/database: `artex` role with login, SUPERUSER and password `testpass`; database `artextest`.
- Environment: `ARTEX_PG_DSN=postgres://artex:testpass@localhost:5432/artextest?sslmode=disable`.
- Commands: `gofmt -l $(git ls-files '*.go')`; `go mod tidy -diff`; `go mod verify`; `go build ./...`; cross-build Darwin arm64, Darwin amd64, Windows amd64; `go vet ./...`.
- SQL checks: create `artextest_sqlscripts`; run `.github/scripts/setup-index-db.go`; apply and roll back `scripts/sql/20261115-task-query-indexes.sql`; validate `scripts/sql/asset-ip-inet-index.sql` idempotence and reject an index with an unexpected definition.
- Additional unit: `go test ./traffic/hookvm`.

### Pinned race-test matrix

- Four shards: `server-a`, `server-b`, `traffic-db`, `other`.
- All use PostgreSQL and `ARTEX_PG_DSN` above.
- The two server shards compile `./server` with race instrumentation, verify their test-name regexes are disjoint and cover every Test/Example/Fuzz entry, then execute selected tests.
- Server shard A uses `-run '^Test[A-Na-n]'`; shard B uses `-run '^(Test($|[^A-Na-n])|Example|Fuzz)'`.
- `traffic-db` includes `traffic` and `db`; `other` covers remaining packages except `traffic/hookvm`, which is tested in go-checks.
- Race invocation includes `-race -p <1|2|4> -gcflags='modernc.org/sqlite/lib=-d=checkptr=0' -timeout 20m`.
- Server-A additionally executes root-only permission/migration regression tests with `sudo`: PermissionMigration, RunDir, ShareTask/ShareRun/ShareWith, archive/restore ownership, PrepareExecPrivilege, isolation, LockDown and OpenJepaDir tests.

### Stable-toolchain advisory

The separate `go-stable` job uses `go-version: stable`, runs build, vet and `go test -p 2 ./...`, and is `continue-on-error: true`. It is a toolchain-drift advisory, not the pinned required check. Do not confuse its result with the Go 1.26.12 gate.

### Current verification state

All commands and dependencies above are **Source inspected**. They have **not been Locally reproduced** in the AEGIS runner. Required local preconditions include Ubuntu runner with Go 1.26.12, PostgreSQL server/client and role/database setup, package/module network or populated module cache, and permissions for root-only tests. No command output or pass/fail is claimed for this local audit.


## Verification classification and remaining contract scope

- **Source inspected:** route registration/permission wrapper, configuration precedence, assembly/tool-augmentation hooks, planner/worker source areas, CI workflow and Go module metadata.
- **Upstream CI verified:** only shell, web and govulncheck jobs in exact-pin run #7194.
- **Locally reproduced:** none in this audit.
- **Integration tested:** none; AEGIS adapter not implemented.
- **Not verified:** complete handler request/response schemas, per-handler DB mutations and side effects, all streaming/cancellation paths, exhaustive agent/role constructors, complete tool schemas, provider capability/failover contract and all 13 CLI entrypoint argument contracts.
- **Blocked:** pinned Go build/test/race matrix locally, due missing Go 1.26.12, PostgreSQL service and outbound dependency access in current runner.

The detailed cross-engine integration acceptance suite is [INTEGRATION_ACCEPTANCE_TESTS.md](INTEGRATION_ACCEPTANCE_TESTS.md). ARTEX Go job commands and prerequisites are recorded above and in [UPSTREAM_CI_TEST_REPORT.md](UPSTREAM_CI_TEST_REPORT.md).


## ARTEX route-to-source mapping and handler contract status

The pinned `server/server.go` contains 328 `s.handle(mux, method+pattern, permission, handler)` registrations. The additional route-helper registrations bring the permission-wrapped API inventory to 342 (14 helper registrations). The separate root SPA fallback is not an API endpoint. The `s.handle` wrapper rejects a registration with no permission; `perm.Public` routes are public and `perm.Authenticated` routes require a resolved principal. Unknown/missing permission is denied. This is a route gate, not a substitute for handler-level object/tenant/scope checks.

Source-file mapping confirmed from pinned handler declarations includes:
- Authentication and principal: `server/auth.go`, `server/principal.go`.
- Task lifecycle, task status, chat, reports, stats and core streaming: `server/server.go`, `server/task_list.go`, `server/task_control.go`, `server/task_metadata.go`, `server/task_outcome.go`, `server/task_resolution.go`.
- Task archive/restore, categories, templates, credentials, asset links and egress: `server/task_archives.go`, `server/task_categories.go`, `server/task_templates.go`, `server/task_credentials.go`, `server/task_assets.go`, `server/task_egress.go`.
- Scope, goals, constraints, coverage and target posture: `server/constraints_api.go`, `server/goals_api.go`, `server/coverage_frontier.go`, `server/target_gate_posture.go`, `server/server.go`.
- Findings, finding groups, retests, traffic lineage and verification: `server/findings_groups.go`, `server/finding_retests.go`, `server/finding_workflow.go`, `server/server.go`.
- Traffic, HTTP sessions, HAR, rewrite, hooks and interception: `server/traffic_ingest.go`, `server/traffic_sessions.go`, `server/traffic_har.go`, `server/traffic_rewrite.go`, `server/traffic_hooks.go`, `server/intercept.go`, `server/task_intercept.go`, `server/asset_intercept.go`.
- LLM profile/policy/context, usage and command logs: `server/llmpool.go`, `server/llm_policy_preview.go`, `server/llm_context.go`, `server/commands.go`, `server/server_mgmt.go`.
- Tool/MCP/skill and profile management: `server/server_mgmt.go`, `server/customtool.go`, `server/mcp_lazy.go`, `server/mcpdiscover.go`, `server/skill_gaps.go`, `server/skill_usage.go`.
- Notifications, bridge and integrations: `server/notify_api.go`, `server/chatbridge_api.go`, `server/sync_scopesentry.go`.
- DNS/SSRF, proxy, readiness and worker memory: `server/dnslog.go`, `server/ssrf_verification.go`, `server/proxy_pool.go`, `server/proxy_check.go`, `server/ready.go`, `server/sandbox.go`.

This is a **handler-to-file map**. It does not yet document every handler's JSON DTO, validation, status/error contract, database transaction/side effects, stream framing, async queue behavior or cancellation semantics. Those remain **Not verified** at handler granularity; do not mark all 342 API routes fully audited.

## ARTEX LLM provider interface

Pinned `agent/provider.go` defines an ARTEX-owned `agent.Config` adapter over Norma's `llm.Provider` interface. Environment formats are:
- `anthropic` (inferred from `ANTHROPIC_API_KEY` if provider unset);
- `openai` (inferred from `OPENAI_API_KEY` if provider unset);
- `openai-responses`;
- `ollama` (local, keyless; defaults to `http://127.0.0.1:11434/v1`);
- `bedrock-gateway` (requires explicit base URL and ARTEX LLM API key; optional custom headers).

Environment fields include `ARTEX_LLM_PROVIDER`, `ARTEX_LLM_MODEL`, `ARTEX_LLM_BASE_URL`, `ARTEX_LLM_PROXY`, `ARTEX_LLM_STREAM`, `ARTEX_LLM_API_KEY`, `ARTEX_LLM_CUSTOM_HEADERS`, `ANTHROPIC_API_KEY`, and `OPENAI_API_KEY`. Config also carries context-window, thinking type, reasoning effort, output token field, extra request body, session affinity header, user agent, request timeout, transport/redirect guard and per-layer retry controls. Server-managed LLM profiles, health registry and ordered `llmpool.Pool` failover wrap providers; this is broader than one environment-selected provider.

Provider integration strategy: preserve the native provider abstraction and profile/failover behavior behind an AEGIS adapter. Do not flatten it to a single model URL or assume all formats share identical request, streaming, retry or credential semantics.

## ARTEX executable/CLI contracts (pinned `cmd/*`)

| Executable | Invocation/configuration contract observed |
|---|---|
| `artex` | Standard flags include `-addr`, `-data`, `-proxy`, `-exec-uid`, `-exec-gid`, shared-browser/headed/lock-timeout options, development no-isolation flag, secret rotation flags, egress-scope export flags and VEDAS catalog inspection/paging flags. Also reads `ARTEX_TRUSTED_PROXIES`, `ARTEX_FRAME_ANCESTORS`, `EGRESS_MODE`, config/database/skill/key-dir variables. |
| `artex-adb` | Pass-through adb shim; no own flag parser. Reads `ARTEX_ADB_ENDPOINT`, `ARTEX_ADB_SERIAL`, `ARTEX_ADB_PROXY` then `ALL_PROXY`/lowercase alias. Starts task-scoped broker and uses pinned real adb binary. |
| `artex-adb-broker` | Flags `-listen` (loopback default 127.0.0.1:5037), `-endpoint`, `-proxy`, `-serial`; endpoint/serial default from sandbox env. |
| `artex-adb-relay` | Flags `-listen`, `-endpoint`, `-proxy`; endpoint from `ARTEX_ADB_ENDPOINT`; proxy may use `ALL_PROXY`. |
| `artex-android-surface` | Flags `-o`, `-pretty`; exactly one APK positional argument; emits parsed Android surface JSON. |
| `artex-archive-check` | No CLI flags; uses archive-store environment configuration to create temporary object, upload, download with full SHA-256 verification, then delete. |
| `artex-egress-proxy` | No conventional flags; configured by task/scope/proxy/capture env including task ID, scope domains/CIDRs, never-CIDRs, deny rules, upstream proxy, capture upstream/token and ADB allow-list variables. |
| `artex-evidence-verify` | Custom FlagSet: `-sha256`, `-json`, `-require-bindings`, `-max-archive-bytes`, `-max-entries`, `-max-manifest-bytes`, `-max-expanded-bytes`; one ZIP positional input; exit codes 0/1/2/3 have distinct semantics. |
| `artex-exec-wrap` | Protocol/positional parser, not ordinary flag package: `--init`, `--kill-uid UID`, kill-exec flag, `--lockdown=...`, then wrapped command arguments parsed by dedicated parser. |
| `artex-mcp-bridge` | Protocol invocation `--serve NAME BASE64URL_PROFILE` or `--call BASE64URL_REQUEST`; task-private Unix socket `/tmp/artex-mcp.sock`, no TCP listener or Docker access. |
| `artex-mcp-server` | HTTP-to-MCP bridge configured by `ARTEX_URL` and `ARTEX_TOKEN`; exposes native API operations as MCP tools (health, companies, tasks, findings, coverage/frontier/egress/report, finding retests/status). |
| `artex-nmap` | Wrapper forwards argv to its own constrained Nmap runner; no standard Go flag parser. |
| `artex-runner` | Long-running task runner configured via environment: runner token, egress mode/upstream proxy, Landlock, worker memory profiles, task DNS/extra hosts, ADB endpoint/serial/allowlist, capture proxy, MCP profile file, Docker host and task identity. |

These contracts establish the executable surfaces but do not replace testing each invocation, OS capability and environment interaction in the final runtime matrix.


## ARTEX agent constructors and domain-tool assembly

Pinned source review confirms distinct agent construction paths rather than one generic agent:
- `agent.NewPlanner` / `Planner` in `agent/planner.go`.
- `agent.NewWorker` / `Worker` in `agent/worker.go`.
- `agent.NewMainAgent` / `MainAgent` in `agent/mainagent.go`.
- Tool catalog roles in `agent/toolcatalog.go`: `mainagent`, `planner`, `worker`, `goals`, `auto`, `pentest`. These catalog roles define default bindings and are not necessarily identical to constructor types.
- Per-run PostgreSQL dual-graph `ToolSet` in `agent/tools.go`; constructor `NewToolSet(store, worker)` captures the store/agent identity. Tools are closures over that run-scoped context.

### Confirmed domain tool families

The following names are extracted from constructors and tool registration paths; this is a source-derived inventory of the mapped files, not a claim that every host, SDK, skill or MCP tool is listed here.

- Graph/planning: `graph_overview`, `list_findings`, `list_facts`, `node_detail`, `add_intent`, `list_goals`, `prove_goal`, `goal_met`, `report_finding`, `record_fact`, `set_goals`, `set_constraints`, `add_hint`, `kill_work`, `steer_work`, `get_worker_output`, `get_worker_trace`, `search_all_worker_traces`, `list_worker_traces`, `lease_status`, `wait_for_lease`.
- Assets and scopes: `insert_assets`, `add_company_scope`, `add_task_scope`, `list_untested_assets`, `list_assets`, `list_companies`.
- Credential/knowledge/digest: `save_task_credential`, `list_task_credentials`, `knowledge_lookup`, `expand_digest`.
- Ingest: `ingest_bbot`, `ingest_scan_output`, `ingest_android_surface`, `ingest_source_surface`.
- Active verification: `verify_sqli`, `verify_timing`, `batch_probe`.
- Wire-level: `RawHTTP`, `RaceHTTP`.
- Ghidra: `ghidra_status`, `ghidra_job`, `ghidra_functions`, `ghidra_decompile`, `ghidra_strings`, `ghidra_attack_surface`, `ghidra_summary`, `ghidra_imports`, `ghidra_xrefs`, `ghidra_jobs`, `ghidra_cancel`.

The PlannerTools/WorkerTools/MainAgentTools methods in `agent/tools.go` and `agent/tools_insert.go` select different subsets. Planner gets planning/graph/lease/finding/asset tools; worker gets evidence/ingest/probe/credentials/Ghidra/sandbox execution tools; mainagent gets orchestration, goals, scopes, assets and findings. Some built-ins (for example `goal_met`) are seeded with no default agent binding. The DB can filter a tool by agent and override its description/schema/default values, but handler implementation remains code-owned.

### Dynamic tool augmentation and resolution

- `agent/assembly.go` defines `ToolAugmentFunc(ctx, agentKey)` returning extra CoreTools, deferred-tool metadata and a cleanup function.
- `agent/toolcatalog.go` defines `ToolResolveFunc(ctx, agentKey, tools)`; it filters disabled/unbound tools and wraps retained tools with DB-managed description/schema/default inputs. Tools without a DB catalog row (including dynamic MCP/skill/host tools) pass through.
- `agent/worker.go` and `agent/planner.go` combine role defaults with file/shell SDK tools and role-specific policy.
- `agent/filetools.go` confines filesystem tools to a run work base and wraps shell/file execution; `agent/wiretools.go` adds recorded raw HTTP tools.
- Tool constructors include panic guards, raw-input capability, context and cleanup semantics. AEGIS must preserve dynamic augmentation, deferred unlocks, per-agent bindings and native tool context rather than snapshotting a static name list.

### Remaining agent/tool gaps

The source families and principal role assembly are mapped. Full machine-readable JSON Schema and argument-validation inventory for every tool, exact tool availability gates, every Ghidra/probe configuration dependency, and every MCP/skill deferred-tool lifecycle are still not fully captured. These remain **Source inspected in part / Not verified** at individual-tool contract level.


## Representative handler contracts inspected (not exhaustive)

These examples demonstrate why a route table alone is not a complete API contract.

| Route / handler | Request/response contract observed | Side effects, async and errors |
|---|---|---|
| `POST /api/tasks` and `POST /api/tasks-heavy` → `createTask` | `createTaskReq`: name/category, description/goal, single or ordered LLM profile IDs, source task IDs, company IDs, timeout, rotate/heartbeat/quiet, target gate/turbo, seed-first-intent, coverage/task mode/memory profile, skip-goal-decomposition, escalation profile, hypothesis branches, bootstrap grace, coverage profile/risk classes, intercept rules and test credentials. | Validates profile availability, source IDs, companies, goal gate, memory profile, mode, intercept rules, credentials and numeric limits; promotes staged uploads before publication; calls `createTaskWithContext`; seeds operator scope; starts async `launchTask`; returns 201 task DTO. Errors include 400 invalid inputs, 503 sandbox memory preflight, 500 storage/internal failures. |
| `POST /api/tasks/{id}/control` → `control` | JSON `{"action":"pause|resume|resume_planning"}`. | Resolves task, delegates to task control state machine; 404 unknown task, 400 malformed/unsupported action, 409 control conflict. |
| `POST /api/tasks/{id}/intents/{iid}/control` → `controlIntent` | JSON action pause/resume/cancel, optional reason and cancel mode soft/hard. | Acquires in-flight task-operation lease before mutation; validates intent ID; applies control; 404/400/409 errors. Worker is stopped before cleanup/state mutation to avoid late tool writes recreating deleted graph records. |
| `POST /api/tasks/{id}/intents/{iid}/rerun` → `rerunIntent` | Path task/intent IDs; no body shown in handler. | Acquires task operation lease, checks sandbox cleanup, reads and reopens only rerunnable states, admits resume; restores prior intent on admission failure; queues task revival. |
| `POST /api/tasks/{id}/scope` → `taskScopeAdd` | JSON `kind`, `value`, `reason`. | Writes operator scope to asset store; refreshes task company view best-effort; resets frontier gate and notifies scope approval; 404/503/400/200. |
| `DELETE /api/tasks/{id}/scope/{sid}` → `taskScopeDelete` | Path task/scope IDs. | Deletes task scope row, resets frontier gate, refreshes companies best-effort; 404/500/200. |
| `GET /api/findings/{id}` → `getFinding` | Path finding ID; optional `context_task` query for provenance view. | Reads PostgreSQL finding, resolves asset IDs and checks finding provenance in requested task; uses 404 for unavailable context/finding. |
| `PATCH /api/findings/{id}` → `patchFinding` | Partial status/report_state/severity/name/vulnclass/cvss_vector. CVSS score/rating are rejected as computed fields. | Validates enum values, canonicalizes CVSS vector, rejects NUL text, calls `db.PatchFinding`; finding, graph-node mirror and status-change event registration occur in one DB transaction, notification registration failure is logged; returns updated finding DTO. |
| `POST /api/chat` → `chat` | JSON message, optional attachments and segment. | Main-agent conversation can continue while planner/worker task is paused; LLM mode returns 202 accepted, rule fallback returns 200; task deleting/conflicting state returns 409. |
| `GET /api/activity/stream` → `streamActivity` | Query task/intent/since; SSE reconnect uses `Last-Event-ID` precedence over query cursor. | Authenticated principal and session token rechecked during stream; subscribes before replay, replays PostgreSQL activity in batches of 500, deduplicates live events by ID, sends 20-second keepalive, ends on client/server shutdown or auth loss. DB is source of truth because broadcaster is lossy. |
| `GET /api/report` → `getReport` | Task query; returns generated report from findings/assets/coverage data. | Reads task exploration findings, PostgreSQL counts, coverage ledger/residual; fails with 500 on unavailable source data rather than rendering misleading zero values. |

The complete API handler matrix still needs all remaining routes' request DTOs, query parameters, success/error schemas, DB transactions, file operations, queue/workers, streaming and auth/object-level checks. The table above is a verified sample only; it must not be generalized to all 342 API route registrations.


## ARTEX startup, background worker and lifecycle dependencies

Pinned `server.New` (`server/server.go`) creates `Engine`, per-task chat/cancel/turn maps, trigger queues, task agent bundles, archive wake channel, login/password rate limiters and LLM health registry. It wires DB hooks, sandbox executor, kill switch, task agent resolver, prompt/wrap-up overrides, browser, dynamic agent augmentation, DB-backed tool resolver and prompt/tool seeds.

When PostgreSQL is enabled, startup launches independent background loops:
- evidence object-store garbage collection;
- traffic retention;
- trigger scheduler;
- vulnerability notification delivery engine (kept independent from scheduler so push latency/failure does not block trigger scheduling);
- inbound chat bridge runner and optional interceptor approval push;
- async MCP discovery for empty enabled MCP catalogues;
- log persistence;
- task archive worker;
- Dreamer;
- DNSLog watcher;
- target decision and intercept-reviewer wiring.

It also seeds Python interpreter/tool metadata, DNSLog/OOB probe, orchestration tools and finding retester; initializes archive storage; optionally scrubs secret environment variables only after startup readers have consumed DB/LLM/archive credentials and before child processes are spawned; restores task runtimes; reaps stale sandboxes; reconciles concurrency; and replays activity outbox with bounded retry attempts/delays/timeouts. The DB-stored LLM configuration has precedence over environment provider configuration at startup.

**Integration implications:** AEGIS cannot treat ARTEX as a stateless HTTP endpoint. It needs engine health that includes PostgreSQL, archive/object storage, sandbox runner, task restoration, async workers, LLM profile health and proxy/egress dependencies. Engine shutdown/cancellation must propagate through the original context and wait for owned background goroutines; task state recovery must be tested after process restart. Full per-worker shutdown ordering and every worker's exact dependency contract remain to be mapped.


## ARTEX runtime tool availability, skill/MCP gating and Tool RAG

Additional pinned source review:
- `agent/tool_availability.go` probes the actual task sandbox for a code-owned list of recognized external security tools. Probe timeout is 5,000 ms plus 1,000 ms grace; successful per-task results are cached with a 128-task bounded cache. The rendered system-prompt block explicitly says the result is runtime availability, not a target fact. Missing tools may list known substitutes; this is advisory, not a guarantee that a substitute has equivalent behavior.
- `agent/toolrag.go` is disabled by default. `ARTEX_TOOL_RAG` enables it; `ARTEX_TOOL_RAG_TOPK` sets the retained count (default 12). It runs after role binding/enabled filtering, and can only remove already-permitted tools. It always keeps core tools, SDK file/shell tools, deferred tools and operator custom tools; it passes the full set when the query is empty, the catalogue is below 20 tools or scoring fails. Default scoring is BM25. AEGIS must not confuse a tool omitted by relevance projection with a tool that is disabled or unbound.
- `server/assembly.go` wires visible filesystem skills into one `Skill` meta-tool and visible MCP servers into `mcp__server__tool` names. Skills can gate MCP servers via their `mcps:` metadata; those tools are deferred/locked until the skill loads. Auto is a pure orchestration agent and does not receive the Skill meta-tool or MCP execution tools.
- MCP tools receive a persistent untrusted-output instruction; target-controlled content is data, not instructions. Server-specific client sessions are cleaned up with the augmentation lifecycle. MCP health and tool-cache metadata are persisted.
- Tool assembly order is: native role base → dynamic skill/MCP/host augmentation → DB tool binding/schema/default resolution → run filters → deferred built-in handling → optional Tool RAG → finding workflow guidance → panic guard. Tool RAG and deferred-tool unlocking must remain ordered as implemented.

This fills important dynamic assembly and tool-availability behavior, but it does not constitute a complete parameter schema inventory for every CoreTool.


## Local Go verification result

The pinned ARTEX Go verification is now **Locally reproduced — passed** in [AEGIS Actions run #1](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52500825945), job ID `162422010311`. Actual environment: Ubuntu 24.04, Go 1.26.12 linux/amd64, PostgreSQL 16.16. Formatting, module tidy/verify, native build, Darwin arm64/amd64 and Windows amd64 cross-builds, vet, SQL index apply/rollback/invalid-definition integration checks, direct `traffic/hookvm` tests and full `go test -race -p 2 ... ./...` all passed. The full race suite returned 52 successful package lines (51 unique; hookvm appears twice) and four no-test-file packages. No Go test failure or race detector finding was present. Root-only permission/migration tests are still pending in the parallel four-shard matrix.


## ARTEX authentication and authorization contract

Pinned `server/auth.go`, `server/principal.go` and `server/routes.go` show a single authenticated-user principal model, not organization/project RBAC.

- JWT: HS256 only, issuer `artex`, audience `artex-api`, 7-day TTL, required expiration, subject/user and session `jti`; signing key is 32 bytes in `ARTEX_JWT_KEY_DIR/jwt.key` (0600), with legacy key migration from data/base directories.
- Session validity is not signature-only: token password-version must match, `jti` must map to an active user-session row, and session store failures fail closed (503 on auth store outage). Legacy no-session-row tokens are accepted only under bounded migration policy and never newly issued.
- Session cache rechecks active session rows at 2-second intervals, touches `last_seen_at` at 1-minute intervals and is bounded at 4,096 entries. SSE streams revalidate session state on each event/keepalive.
- Principal fields include user ID, username, auth method, token issue and expiry times. Session ID and raw token are not returned by `GET /api/me`.
- Auth routes are explicitly public to the route-permission wrapper but are handled by the auth middleware: `GET /api/auth/status`, `POST /api/auth/init`, `POST /api/auth/login`, `POST /api/auth/change-password`, `POST /api/auth/logout`. `GET /api/me` and all other non-public API routes require a principal.
- Login attempts are rate-limited per client IP; password changes are rate-limited by IP plus session token. First-time initialization uses a one-time setup token. Password changes increment a password-version counter, invalidating sessions.
- `requirePerm` has only `perm.Public` and `perm.Authenticated` levels. It does not implement role/permission/organization/project membership policy. Object-level task checks are in handlers and are not a global tenant isolation mechanism.

**AEGIS requirement:** AEGIS must enforce its own organization/project RBAC and object ownership before any engine call, and bind the authenticated AEGIS principal to an explicit engine task/session context. ARTEX native auth remains enabled for its own native API. Do not expose ARTEX directly as the multi-tenant authorization authority. Validate both layers and prevent bypass through direct engine endpoints, MCP, CLI, file downloads and SSE.


## ARTEX deployment image supply-chain architecture

The pinned ARTEX repository has distinct images for the main service, runner, worker, egress proxy, MCP/REA and JEPA, plus an egress-guard image. The main Dockerfile is multi-stage: static web build, Go 1.26.12 build, pinned Debian tools stage, Python 3.12 runtime, security tools and browser/Playwright components. Compose includes a digest-pinned PostgreSQL 16 Alpine service and separately built runner/worker/egress-proxy services.

Base image digests and many external security tool versions/checksums are pinned (Nuclei 3.11.1, httpx 1.12.0, Subfinder 2.17.0, Katana 1.8.0, ffuf 2.3.0, Dalfox 3.2.4, sqlmap 1.9.9 at a specific commit, Nuclei templates v10.5.1 at a specific commit, Node 22.23.4, BBOT 3.1.0, Playwright MCP/CLI/Playwright versions, Android platform tools 37.0.3 and Frida versions). See [DEPENDENCY_INVENTORY.md](DEPENDENCY_INVENTORY.md) for the image-by-image version and digest table.

Residual floating dependencies: apt/apk packages resolved at build time, and a small number of versioned external downloads without a checked-in checksum. Do not infer final installed versions or image digest from Dockerfile declarations. Image builds, package inventories, SBOMs and Trivy/Grype scans remain pending; the current CI workflow generates source SBOMs and Trivy source scan but does not yet build all ARTEX service images.


## ARTEX four-shard and privileged regression verification

The exact upstream-equivalent race matrix passed all four shards in [AEGIS parallel run #2](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52504086132): `server-a`, `server-b`, `traffic-db`, `other`. The server test partition script verified both disjointness and complete coverage. The root-only regression suite also passed, including run-directory permissions, archive/restore ownership, key-directory lockdown, symlink/hardlink race handling, isolation self-test and JEPA directory ownership. This closes the ARTEX Go verification gate for the pinned source revision in the isolated runner.


## ARTEX source SBOM and Trivy source scan

[Parallel run #6](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52505058892) generated ARTEX source SBOMs at the exact pin. Artifact: [artex-source-sboms](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52505058892/artifacts/18139000205), SHA-256 `5555f112a21eec53bfc04c228f7a7c511f748b1253f0d80184827fb5939899d7`.

- Syft 1.20.0 CycloneDX: 796 components, 786 package PURLs (593 npm, 170 Go, 23 GitHub); 589 package components have license metadata, 197 do not.
- Trivy 0.76.1 source scan: zero dependency vulnerability findings in this source scan; 10 Dockerfile misconfiguration findings (3 High, 7 Low).
- High misconfiguration: `DS-0002 Image user should not be root` in main `Dockerfile`, `Dockerfile.runner` and `egress-guard/Dockerfile`.
- Low misconfiguration: missing HEALTHCHECK in main, runner, worker, egress-proxy, JEPA, MCP/REA and egress-guard Dockerfiles.

This is source-level scanning only. It is not a complete image SBOM, license clearance or proof of no vulnerabilities. The separate ARTEX govulncheck exact-pin upstream CI also reported no vulnerabilities. ARTEX service image builds/scans are still running in the same parallel workflow; their results will be recorded separately.


## AST-derived route/handler inventory

The pinned AST extractor completed successfully: [run #52507677828](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52507677828), [contract JSON artifact](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52507677828/artifacts/18139007347).

It found 342 permission-wrapped API registrations, 337 unique `Server` handler methods and 100% handler-symbol resolution (no missing handler declarations). There are 335 literal patterns and 7 dynamic route expressions; 335 authenticated and 7 public. It captured query/path parameter reads for 146 routes, request type expressions for 56 routes, response/status expressions for 332/333, direct DB-like calls in 193 and file-I/O-like calls in 29. The first broad-substring pass flagged 26 stream candidates; after narrowing the detector to explicit event-stream markers, the latest extractor reports 3 streaming candidates and 2 direct Go-statement handlers. These candidates still require manual confirmation.

The earlier 343 count included the root SPA fallback `/`; the 342 API count comprises 328 `server/server.go` registrations and 14 helper registrations. The outer `/api/` mux mount is infrastructure, not an API endpoint.

This is a useful machine-generated source map, not a completed semantic contract audit. The extractor does not prove transitive DB effects, all DTO fields, all response/status branches, object-level authorization, async worker semantics or cancellation. Handler-by-handler review remains a material Phase 0 gap.

## Exact-pin verification and route-contract extraction — 2026-12-29

This section supersedes earlier statements in this document that ARTEX Go verification and source SBOM generation had not yet run.

### Native Go verification

At the exact pin `80e73dab1ab3dfe7ca3b6fc9d2d9f9592e768091`, the isolated AEGIS GitHub-hosted Ubuntu 24.04 runner reproduced the pinned Go 1.26.12 checks with PostgreSQL 16.16: formatting, module tidy/verify, native build, Darwin arm64/amd64 and Windows amd64 cross-builds, vet, SQL index setup/apply/rollback/idempotence/invalid-definition checks, hookvm tests and the full all-package race suite. The four-shard race matrix also passed (server-a, server-b, traffic-db, other), including server test partition coverage/disjointness and root-only permission/migration regressions. Evidence: [Go verification](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52500825945) and [four-shard run](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52504058892).

### AST-derived API inventory

The corrected static extractor completed at the pinned ARTEX source. Latest successful run: [contract extraction #5](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52507971322); [artifact](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52507971322/artifacts/18139940006).

| Metric | Result |
|---|---:|
| Parsed route registrations | 342 |
| Static pattern expressions | 335 |
| Dynamic pattern expressions | 7 |
| Unique handler names | 337 |
| Unique handlers resolved to source | 337 |
| Missing handler symbols among parsed registrations | 0 |
| Routes with request-type hints | 56 |
| Routes with explicit request-field extraction | 8 |
| Request fields extracted | 81 |
| Routes with query/path parameter reads | 146 |
| Query/path parameter reads | 228 |
| Routes with response-expression hints | 333 |
| Response expressions | 1,332 |
| Routes with status-expression hints | 332 |
| Status expressions | 998 |
| Routes with DB-like call hints | 193 |
| DB-like call references | 385 |
| Routes with file-I/O call hints | 29 |
| File-I/O references | 83 |
| Async markers | 2 |
| Streaming markers after false-positive fix | 3 |

Parsed permissions: 335 authenticated and 7 public. Parsed methods: GET 143, POST 118, DELETE 37, PUT 24 and PATCH 13.

**Count reconciliation:** 342 permission-wrapped API registrations (328 in `server.go`, 14 in helper files) plus one SPA fallback route outside the API permission wrapper explain the older 343 total HTTP route-entry count. The AST extractor covers the 342 API registrations. The seven dynamic expressions are retained as expressions, not falsely expanded into concrete paths.

**Extractor limitations:** these are syntax-derived hints, not complete API contracts. Request-type hints do not prove all validation branches; response/status expressions are heuristic call-site captures, not normalized response schemas. DB-like/file-I/O references do not prove transaction boundaries, indirect side effects or external writes. The three streaming markers are candidates for manual confirmation, not proof of SSE framing/reconnect/cancellation semantics. Object ownership, tenant boundaries, scope enforcement and rate limits still require handler-by-handler review.

### ARTEX source SBOM and source scan

The exact-pin source SBOM was generated with Syft 1.20.0 and scanned with Trivy 0.76.1 in [parallel run #6](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52505058892). It contains 796 CycloneDX components, 786 package PURLs (593 npm, 170 Go, 23 GitHub); 589 components have license metadata and 197 do not. Trivy reported zero dependency vulnerability findings in this source-tree scan and 10 Dockerfile misconfigurations (3 High root-user findings and 7 Low missing-HEALTHCHECK findings). This is not an image scan or proof of zero vulnerabilities.

ARTEX main/runner/worker/egress-proxy image builds and image-level SBOM/scans are separate and remain pending in [parallel audit run #7](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52505716864).

### Remaining ARTEX source-contract work

Open items: complete handler DTO/validation/response/auth/object-ownership/DB/file/external-side-effect/SSE/cancellation mapping; exhaustively map tool schemas and role visibility, provider retry/failover fixtures, all CLI flags/env/stdin/stdout/exit codes, and migration compatibility. The extractor is a syntax index, not a full semantic contract.


## ARTEX image builds and scan results

The exact pinned main, runner, worker and egress-proxy Dockerfiles all built successfully in [run #6](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52505058892). Syft image SBOMs and Trivy 0.76.1 reports were generated for all four. See [ARTEX_IMAGE_SCAN_REPORT.md](ARTEX_IMAGE_SCAN_REPORT.md) and [artifact ZIP](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52505058892/artifacts/18137044774).

Across the four images Trivy reported 7,890 findings: **64 Critical, 1,521 High, 3,362 Medium, 2,442 Low and 501 Unknown**, with 2,875 unique vulnerability IDs across the reports. Main image alone has 55 Critical and 1,230 High findings. Main and runner images run as root (empty Docker `Config.User`); worker and egress-proxy use UID/GID 10001. Package license metadata is incomplete across all images (1,478/3,090 package entries identified).

These are point-in-time scanner findings and require Debian advisory/backport and package reachability triage; they are not proof every finding is exploitable. They are material deployment blockers until reviewed. The text dpkg package inventory had a formatting defect; use Syft SBOM package versions as authoritative for this run. Corrected inventory/probes are pending.

## ARTEX service image build and scan — latest exact-pin run

All four pinned ARTEX service images (main, runner, worker, egress proxy) built successfully in [parallel run #7](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52505716864). Syft CycloneDX image SBOMs and Trivy 0.76.1 image scans were generated. Full evidence: [ARTEX image report](ARTEX_IMAGE_SCAN_REPORT.md), [artifact ZIP](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52505716864/artifacts/18139321524).

The scan reports 55 Critical findings in main, 7 in worker, and 1 each in runner and egress proxy; main also has 1,230 High findings. Image package PURLs/license metadata: main 2,636/1,088; runner 112/106; worker 234/193; egress proxy 97/91. Main image has 34 unique Critical CVE IDs, including findings in old bundled Go standard libraries, pgx, gRPC, cross-spawn, tar and Debian packages. Many Debian findings lack a Trivy `FixedVersion` field and require backport/reachability review.

**Production disposition:** none of the four images is cleared. The package-level scan is an actionable triage backlog; do not infer exploitability for every finding, but do not dismiss the Critical/High counts. The direct `dpkg-query` text inventory was corrected and passed in [run #11](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52509000703); 537/106/178/91 package rows were captured for main/runner/worker/egress proxy. SBOMs and direct Debian package inventories are now both available.
