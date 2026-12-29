# ARTEX source-level inventory

**Pinned upstream snapshot:** `BaaRai/ARTEX` `main` at `80e73dab1ab3dfe7ca3b6fc9d2d9f9592e768091`  
**Inventory basis:** recursive Git tree (2,888 tracked files; not truncated), source registration extraction, and targeted source reads.  
**Important:** this is a source map and initial static audit. It is not a claim that every implementation path, dependency edge, or runtime behavior has been tested.

## Repository composition

| Area | Tracked files / evidence | Main implementation locations |
|---|---:|---|
| Agent | 433 files in tree, including tests; 152 non-test Go source files | `agent/` |
| HTTP API/server | 585 files in tree, including tests; large server implementation | `server/`, `server/perm/` |
| Database | 364 files in tree, including tests | `db/`, `db/schema.sql`, `db/migrations/` |
| Web UI | 444 files | `web/` |
| Traffic | 206 files | `traffic/` |
| Interception/policy | 108 files | `intercept/` |
| Sandbox | 119 files | `sandbox/`, `landlock/`, `egress/`, `egress-guard/` |
| Skills | 23 `SKILL.md` documents | `skills/` |
| Commands | 13 executable `cmd/*/main.go` entrypoints | `cmd/` |
| Deploy | 23 Helm chart/test files, plus root Compose and Dockerfiles | `deploy/`, `Dockerfile*`, `docker-compose*.yml` |
| CI | 4 workflows | `.github/workflows/` |

## HTTP API

See [ARTEX_API_ENDPOINTS.md](ARTEX_API_ENDPOINTS.md). Static extraction found **343 route registration entries**: 328 direct registrations in `server/server.go` and 15 in helper route files. The helper set includes shared-browser routes, finding-to-traffic routes, and dynamically expanded side-question routes.

- Registration block: `server/server.go:1249-1618`.
- Permission enforcement: `server/routes.go` (`Server.handle`, `requirePerm`).
- Authentication/session behavior: `server/auth.go`, `server/principal.go`, `server/login_guard.go`, `server/login_limit.go`.
- Dynamic side-question route generation: `server/side_questions.go:277-286`.
- Finding/traffic bindings: `server/finding_traffic.go:180-186`.
- Shared browser API: `server/sharedbrowser_api.go:26-30`.

**Required next pass:** inspect each handler's DTO, validation, status/error behavior, permission principal, streaming format, database side effects, and native frontend call sites. Route registration extraction is not an endpoint contract.

## CLI and executable entrypoints

ARTEX uses Go's standard `flag` package, not Cobra. The primary server is `cmd/artex/main.go`; its current flag inventory includes:
- `-addr`, `-data`, `-proxy`
- `-exec-uid`, `-exec-gid`
- `-shared-browser`, `-shared-browser-headed`, `-shared-browser-lock-timeout`
- development-only `-dev-no-isolation` (legacy alias for `ARTEX_ALLOW_UNISOLATED=1`)
- `-rotate-secrets`, `-rotate-old-secret-file`, `-rotate-new-secret-file`
- `-export-egress-guard-scope`, `-export-egress-guard-tasks`
- `-vedas-catalog-root`, `-vedas-revision`, `-vedas-query`, `-vedas-offset`, `-vedas-limit`

There are 13 executable entrypoints:
1. `artex` — main server/API and embedded web UI.
2. `artex-adb` — Android Debug Bridge client/operations.
3. `artex-adb-broker` — broker for isolated ADB access.
4. `artex-adb-relay` — ADB relay.
5. `artex-android-surface` — Android surface analysis helper.
6. `artex-archive-check` — task archive verification/check.
7. `artex-egress-proxy` — egress proxy service.
8. `artex-evidence-verify` — evidence verification utility.
9. `artex-exec-wrap` — execution wrapper / OS isolation helper.
10. `artex-mcp-bridge` — MCP bridge.
11. `artex-mcp-server` — MCP server.
12. `artex-nmap` — Nmap integration helper.
13. `artex-runner` — isolated task runner.

**Integration rule:** preserve these executable workflows and flags. An AEGIS adapter must not silently replace a native binary with a reduced wrapper.

## Agent, planner, worker and execution lifecycle

Primary implementation:
- `agent/assembly.go`: tool augmentation hook (`ToolAugmentFunc`), deferred tool metadata, panic guarding around tool calls.
- `agent/planner.go`: `Planner`, planner round execution, trigger rendering, goal/constraint context, graph overview, reassessment, intent scheduling.
- `agent/worker.go`: `Worker`, `Execute` / `ExecuteWithMessage`, task/intent workspace, run limits, proxy wiring, scope-aware asset context and execution lifecycle.
- `agent/tools.go`: `ToolSet`, exploration read/write tools, graph/finding/fact/node access, goal/constraint/hint operations and related task context.
- `agent/mainagent.go`, `agent/session.go`, `agent/chat.go`: interactive/chat and session workflows.
- `agent/reassessment.go`, `agent/compaction.go`, `agent/retester.go`, `agent/wrapup.go`: reassessment, transcript compaction, retest and terminal/wrap-up behavior.
- `server/engine.go`, `server/orchestration.go`, `server/scheduler.go`, `server/manager.go`: server-side task engine, orchestration, scheduling and resource lifecycle.

ARTEX's principal execution model is planner + worker over an event-driven exploration graph, not a generic named-agent marketplace. The server also has chat/main-agent, background Dreamer/JEPA and auxiliary agent services. The exact runtime role inventory must be completed from constructors and registration paths; do not invent agent names from UI labels.

**Integration strategy:** keep planner/worker internals native. AEGIS submits a native task/assessment through a narrow adapter and consumes lifecycle events and source-native graph/finding/evidence records. Do not rebuild planner semantics in the AEGIS orchestrator.

## Asset and exploration graph

- Asset domain/store: `db/assets.go`, `db/asset_*.go`, `db/companies.go`, `db/company_scope.go`.
- Exploration domain/store: `db/explorations.go` and related graph/node/edge/fact/intent/finding modules in `db/`.
- Agent graph operations and projection: `agent/tools.go`, `agent/planner.go`, `agent/worker_projection.go`.
- API views: `server/assets.go`, `server/task_assets.go`, `server/coverage_frontier.go`, route families under `/api/assets`, `/api/exploration`, `/api/tasks/{id}/coverage*`.

The asset graph and exploration graph are distinct, linked through asset anchors/relationships. Preserve native node/edge kinds, source IDs, task/company attribution and provenance. AEGIS should maintain a federated projection, not flatten both graphs into one lossy schema.

## Proxy, traffic and browser

- Recording/proxy core: `traffic/` (206 tracked files); capture, exchange storage, HTTP/SOCKS5, raw TCP/UDP, transparent modes, CA, HAR, replay, stream/blob, traffic evidence, rewrite and hooks.
- Interception and command/target policy: `intercept/` (108 files), `server/intercept.go`, `server/traffic_*.go`, `server/proxy_pool.go`.
- Browser proxy and operator browser: `traffic/browser_proxy.go`, `server/sharedbrowser*.go`, `extension/`.
- API families: `/api/traffic`, `/api/intercept`, `/api/proxy-pool`, `/api/browser`, `/api/traffic/rewrite-rules`, `/api/traffic/hooks`.

Dependencies include Go networking/TLS, local certificate material, storage/indexing, browser/Chromium and optional upstream proxy tooling. Preserve original proxy CA, trust, recording, replay, request mutation, hook, session and approval semantics. AEGIS should reference native exchange IDs and evidence rather than operate a competing proxy.

## Evidence, findings and reporting

- Evidence: `evidence/`, `traffic/evidence.go`, `traffic/stream_evidence.go`, `server/stream_evidence.go`, `cmd/artex-evidence-verify/`.
- Finding lifecycle: `agent/finding_*.go`, `server/finding_*.go`, `db/findings.go`, `db/finding_*.go`.
- CVSS: `cvss/`.
- Reports: `report/`, `server/report*.go`.
- Archives: `archivestore/`, `server/task_archive*.go`, `cmd/artex-archive-check/`.

Preserve evidence hashes/IDs, task and asset lineage, verification/triage state, traffic bindings, report status and archive semantics. AEGIS may normalize metadata, but must retain native evidence and complete original payloads.

## Database and migrations

- Primary schema: `db/schema.sql`.
- Migration runner: `db/migrate.go` (embedded SQL migrations, checksums, ordering/dependency handling).
- Migration directory: 52 SQL files in this snapshot (49 numbered 0001–0049, two competing 0050 names, plus `worker_memory_profile.sql`). The 0050 duplicate-version condition is handled by the migration loader's filename identity rules and must be respected; do not re-number upstream migrations in AEGIS.
- PostgreSQL is core persistence; traffic exchange indexing/storage has its own implementation and may use SQLite/FTS-backed indexes in traffic package paths.
- `db/` contains stores for assets, explorations, tasks, users/sessions, companies/scope, tools, MCP, LLM profiles/records/usage, notifications, chat bridges, approvals, evidence and task archives.

AEGIS should initially keep ARTEX's database and migration lifecycle fully owned by ARTEX. Never run AEGIS migrations against ARTEX tables or directly write into its database.

## LLM providers and configuration

- Provider abstraction and model construction: `agent/provider.go`, `agent/bedrock_gateway.go`, `llmpool/`, `llmpolicy/`, `llmrec/`.
- Global/task/profile wiring and health/failover: `server/llm_*.go`, `server/task_llm.go`, `server/server.go`.
- Persistent configuration and usage: `db/config.go`, `db/llm_*.go`, migrations `0001`, `0002`, `0009`, `0014`, `0036`, `0043`.
- Environment and JSON configuration: `config/config.go`, `config.example.json`, `.env.example`.

The code has provider abstraction, configurable profiles, task-specific selection, retry/failover pool, model health/circuit-breaker behavior, request recording and usage accounting. Exact provider names and per-provider capability differences still need a source-derived table from `agent/provider.go` and provider-specific files. Do not infer provider support from a README list.

## Sandbox, isolation, egress and approvals

- Runtime: `sandbox/`, `landlock/`, `egress/`, `egress-guard/`, `guard/`, `hardening/`, `server/isolation*.go`, `server/execpriv*.go`, `server/killswitch*.go`.
- Tool/target gates: `intercept/`, `agent/goal_gate.go`, `agent/untrusted_boundary.go`, `server/target_gate*.go`, `server/task_scope*.go`.
- Approval queues and records: `server/intercept.go`, `server/principal.go`, `db/chat_bridge_approvals.go`, `db/company_scope.go`, migration 0023–0025 and related intercept migrations.
- Execution services: runner, worker, egress proxy and optional MCP/ADB/Ghidra containers.

Do not weaken OS sandbox, UID/GID drop, path confinement, target authorization, default-deny egress, command interception, human approval or kill-switch behavior. AEGIS needs independent authorization checks before dispatch and must preserve ARTEX's own checks inside the engine.

## Deployment, monitoring and integrations

- Compose profiles: root `docker-compose*.yml` (base, desktop, sandbox, egress, GHCR, SELinux, OrbStack, Ghidra, JEPA, benchmark variants).
- Images: root `Dockerfile*`, worker/runner/egress/MCP-related Dockerfiles.
- Helm: `deploy/helm/artex/` chart, values/schema, NetworkPolicy, panel/Postgres/runner/JEPA templates and k3d test scripts.
- CI: `.github/workflows/ci.yml`, `release.yml`, `bot.yml`, `stale.yml`.
- Monitoring/telemetry: `telemetry/`, `server/logsink.go`, `server/ready.go`, `server/tool_usage_otel.go`, plus health/readiness/log/usage APIs.
- Integrations: `mcphttp/`, `cmd/artex-mcp-*`, `chatbridge/`, `notify/`, `archivestore/`, `android/`, `ghidra/`, ScopeSentry sync routes.

## Dependency and independent-operation assessment

| Subsystem | Major dependency boundary | AEGIS strategy | Can remain independent? | Required verification / blocker |
|---|---|---|---|---|
| Server/API/UI | Go module, PostgreSQL, embedded Next.js build | Authenticated versioned HTTP adapter; keep native UI | Yes | Endpoint contracts, streaming, auth and pagination tests |
| Planner/worker | Norma agent/tool/transcript libraries, PostgreSQL graph, provider clients | Native task dispatch; consume native task/events | Yes | Run lifecycle, retry, cancellation, restart and task replay tests |
| Asset/exploration graph | ARTEX DB stores and native graph semantics | Read-only normalized projection with source IDs | Yes | Graph fixture round-trip and edge/anchor parity |
| Proxy/traffic | TLS CA, traffic store/index, proxy and browser runtime | Preserve proxy; ingest references/exports | Yes | Request capture/replay/HAR/body/stream fidelity tests |
| Findings/evidence | ARTEX finding and evidence stores, report/CVSS packages | Map metadata and preserve raw evidence references | Yes | Evidence provenance, retest, report export contract tests |
| LLM | Provider adapters, profile store, pool/policy/recorder | Configure native engine profiles; AEGIS model gateway only for AEGIS agents | Yes | Provider matrix, failover, timeout, usage and secret-redaction tests |
| Sandbox/policy | Docker/OS isolation, Landlock, egress, interception | Independent isolated service and per-engagement policy envelope | Yes | Isolation, egress, approval, UID/GID and kill-switch tests |
| CLI/aux binaries | Go toolchain and external binaries (ADB, Nmap, Ghidra/MCP as configured) | Preserve executable entrypoints and pass through supported options | Yes | Install/CLI compatibility and each optional dependency profile |
| Deployment | Docker Compose, Helm, PostgreSQL, optional services | Deploy as isolated engine stack | Yes | Compose/Helm install, backup/restore, health and upgrade tests |

## Remaining source audit tasks

- Generate handler-level API contract inventory for all 343 route entries, including dynamic route expansion.
- Enumerate all 13 command flags/subcommands, not only the primary server flags.
- Derive the complete agent/service constructor graph, including chat, Dreamer, JEPA, and background services.
- Enumerate all ARTEX built-in tool names/schemas and extension/skill/MCP entrypoints.
- Trace all graph CRUD operations and DB node/edge constraints.
- Enumerate provider IDs, environment variables, supported request modes, and capability differences.
- Inspect all 52 migrations for schema ownership and upgrade compatibility.
- Run upstream Go test suite and Compose/Helm integration tests in isolated CI; no runtime tests were run during this static pass.


## Exact ARTEX skill and command inventory (tree-derived)

### Skill documents (23)

`ad-network-audit`, `ai-app-security`, `android-device`, `android-surface`, `api-recon`, `api-security`, `bbot-recon`, `binary-security-review`, `cloud-k8s-audit`, `codeaudit`, `edr-bypass-re`, `electron-fuses`, `finding-evidence`, `ghidra`, `greybox-source`, `gsc-sast`, `homoglyph`, `nuclei-scan`, `patch-diff`, `playwright-cli`, `rea`, `scopesentry`, `third-party-code-review`.

Each directory is `skills/<name>/SKILL.md`. The tree confirms files exist; individual runtime loading, external executable dependencies, environment variables, authorization side effects and tool invocation paths still need per-skill review.

### Executable command inventory (13)

- `cmd/artex/main.go`
- `cmd/artex-adb/main.go`
- `cmd/artex-adb-broker/main.go`
- `cmd/artex-adb-relay/main.go`
- `cmd/artex-android-surface/main.go`
- `cmd/artex-archive-check/main.go`
- `cmd/artex-egress-proxy/main.go`
- `cmd/artex-evidence-verify/main.go`
- `cmd/artex-exec-wrap/main.go`
- `cmd/artex-mcp-bridge/main.go`
- `cmd/artex-mcp-server/main.go`
- `cmd/artex-nmap/main.go`
- `cmd/artex-runner/main.go`

Only the primary `artex` server flags have been transcribed in this pass. Each auxiliary binary still needs its own flags, environment, stdin/stdout protocol, exit codes, required capabilities and optional dependencies recorded.


## Auxiliary ARTEX executable argument protocols (source inspection)

| Executable | Source | Observed interface | Remaining work |
|---|---|---|---|
| `artex-adb` | `cmd/artex-adb/main.go` | Positional arguments from `os.Args[1:]`; Unix/non-Unix detach helpers | Enumerate positional grammar, broker/relay behavior, exit codes |
| `artex-adb-broker` | `cmd/artex-adb-broker/main.go` | `-listen`, `-endpoint`, `-proxy`, `-serial` | Validate env defaults, authentication and socket access |
| `artex-adb-relay` | `cmd/artex-adb-relay/main.go` | `-listen`, `-endpoint`, `-proxy` | Validate tunnel framing, timeout and shutdown |
| `artex-android-surface` | `cmd/artex-android-surface/main.go` | `-o`, `-pretty`, APK positional argument | Record schema/version and malformed APK behavior |
| `artex-archive-check` | `cmd/artex-archive-check/main.go` | No standard flag declarations found in inspected entrypoint | Inspect positional args, archive format, exit codes |
| `artex-egress-proxy` | `cmd/artex-egress-proxy/main.go` | No standard flag declarations found in inspected entrypoint | Inspect env/config and proxy lifecycle |
| `artex-evidence-verify` | `cmd/artex-evidence-verify/main.go` | Dedicated `flag.FlagSet` parsed by `run(os.Args[1:])` | Transcribe every flag and verification exit code |
| `artex-exec-wrap` | `cmd/artex-exec-wrap/main.go` | Positional protocol: `--init`, `--kill-uid`, `--lockdown=...`, exec args | Record full parser grammar and platform-specific behavior |
| `artex-mcp-bridge` | `cmd/artex-mcp-bridge/main.go` | Positional `os.Args[1:]` protocol | Record transport and command grammar |
| `artex-mcp-server` | `cmd/artex-mcp-server/main.go` | No standard flag declarations found in inspected entrypoint | Inspect stdio/HTTP mode and MCP protocol behavior |
| `artex-nmap` | `cmd/artex-nmap/main.go` | Arguments passed to `run(ctx, os.Args[1:], ...)` | Transcribe accepted options, Nmap binary requirements and scope guards |
| `artex-runner` | `cmd/artex-runner/main.go` | No standard flag declarations found in inspected entrypoint | Inspect env contract, worker protocol, shutdown and exit codes |

"No standard flag declarations" is not proof that an executable has no options: several use positional arguments, environment variables, dedicated parsers or protocol input. Their complete contracts remain an open Phase 0 item.
