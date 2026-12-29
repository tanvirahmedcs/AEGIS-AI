# ARTEX + Strix → AEGIS feature matrix

**Status vocabulary:** `Identified` means verified in upstream docs/source paths; `Planned` means an AEGIS design target; `Pending` means implementation and validation have not happened. No row is marked preserved or complete yet.

| Capability | ARTEX | Strix | AEGIS implementation | Test status |
|---|---|---|---|---|
| Authorization record and URL scope check | Identified: target gates, approvals, budgets, egress | Identified: scope prompts, action approvals, sandbox | Partial: local Go validator/CLI; no identity verification, persistence, DNS/IP enforcement, or dispatch | Go unit tests pass; no engine integration |
| Autonomous planning / goal decomposition | Identified: planner/intents | Identified: runner/agent workflow | Planned: central planner plus engine-native planners | Pending |
| Multi-agent execution / delegation | Identified: planner + workers | Identified: agent factory/processes | Planned: agent registry and delegation layer | Pending |
| Agent memory / session history | Identified: transcripts, graph facts, compaction | Identified: sessions, run context, notes | Planned: scoped shared memory with provenance | Pending |
| Tool registry and dynamic tools | Identified: built-ins, skills, MCP augmentation | Identified: tools, skills, MCP registry | Planned: permissioned tool catalog; engine-native registries remain authoritative | Pending |
| Scope / approvals / budgets | Identified: target gates, approvals, budgets, egress | Identified: scope prompts, action approvals, sandbox | Planned: policy envelope + engine-specific enforcement | Pending |
| Asset discovery and inventory | Identified: asset graph and ingest | Identified: reconnaissance/tool workflows | Planned: normalized asset index plus native graph references | Pending |
| Exploration / task graph | Identified: dual asset/exploration graphs | Identified: agent graph/coverage | Planned: graph federation; preserve source semantics | Pending |
| Browser automation | Identified: browser/proxy paths | Identified: browser tool and sandbox | Planned: federated capability; native runtime preserved | Pending |
| HTTP proxy / traffic capture | Identified: recording MITM proxy, traffic package | Identified: Caido/proxy tools | Planned: shared evidence references, not merged proxy implementations | Pending |
| Source-code analysis | Identified: source intelligence paths | Identified: code analysis skills/tools | Planned: source assessment capability mapping | Pending |
| API security testing | Identified: web/API tool workflows to detail | Identified: API security skills/spec support | Planned | Pending |
| Infrastructure / cloud testing | Identified: network, Android, Ghidra, scanner paths | Identified: cloud skills and recon skills | Planned; each tool remains scope-gated | Pending |
| Vulnerability validation / PoC | Identified: finding workflow, clean-room retest | Identified: proof validation workflows | Planned: normalized verification state and evidence provenance | Pending |
| Finding deduplication / correlation | Identified: finding fingerprint/dedup code | Identified: report dedupe | Planned: cross-engine correlation without destructive merging | Pending |
| Evidence collection / provenance | Identified: evidence store, traffic bindings, verification | Identified: output store, reports, run artifacts | Planned: immutable references, hashes, source-engine IDs | Pending |
| Reporting / exports | Identified: report package and finding reports | Identified: Markdown/PDF/SARIF/report viewer | Planned: unified reports plus native exports | Pending |
| Remediation / patching | Identified: retest/repair-related workflows require deeper audit | Identified: apply-patch and fix skills | Planned: approval-gated proposals and patch workflow | Pending |
| LLM provider abstraction | Identified: provider/pool/policy/rotation, local model docs | Identified: LiteLLM/OpenAI SDK and provider config | Planned: model gateway; capability-aware routing | Pending |
| CLI / TUI / operational UX | Identified: Go CLI and commands | Identified: CLI, interactive mode, Go TUI sidecar | Planned: keep native interfaces usable; AEGIS command center | Pending |
| Dashboard / viewer | Identified: embedded Next.js app | Identified: local viewer frontend and live view | Planned: AEGIS console with deep links/aggregation | Pending |
| CI/CD | Identified: GitHub workflows and optional hooks | Identified: GitHub Actions/CI docs | Planned: AEGIS pipelines and source integrations | Pending |
| Docker sandbox / isolation | Identified: worker/runner, egress, Landlock and Docker | Identified: Docker sandbox client/runtime | Planned: isolated engine services and job workspaces | Pending |
| Database / persistence | Identified: PostgreSQL and extensive domain stores | Identified: run/session/output persistence | Planned: AEGIS metadata store; native databases remain separate initially | Pending |
| Integrations / extensions | Identified: MCP, chat bridges, notifications, archive stores | Identified: MCP, skills, CI and provider integrations | Planned: plugin/engine registry | Pending |
| Configuration / secrets | Identified: JSON + env config, encrypted secrets | Identified: Pydantic settings and secret-file handling | Planned: secret manager + adapter-specific config pass-through | Pending |


## Source-linked capability matrix (expanded)

**Pinned source snapshots:** ARTEX `80e73dab1ab3dfe7ca3b6fc9d2d9f9592e768091`; Strix `1435efc26a73d0fcf7f8f2e572c610980716d71d`.  
**Status convention:** `Source-mapped` means source locations were inspected; `Partial` means only part of the implementation path is mapped; `Pending` means no AEGIS implementation or runtime verification exists. A source map is not feature parity.

| Individual capability | Original implementation locations | Key dependencies | AEGIS integration strategy | Native engine independent? | Required tests | Outstanding blockers / verification |
|---|---|---|---|---|---|---|
| ARTEX API route surface | `server/server.go:1249-1618`, `server/routes.go`, `server/sharedbrowser_api.go`, `server/finding_traffic.go`, `server/side_questions.go` | Go HTTP server, permission middleware, PostgreSQL, native UI | Versioned authenticated HTTP adapter; retain native route semantics | Yes | Per-route DTO/auth/error/stream contract tests | 342 permission-wrapped API registrations mapped; 7 dynamic route expressions; handler schemas/side effects still incomplete |
| ARTEX CLI/server flags | `cmd/artex/main.go`; other `cmd/*/main.go` entrypoints | Go toolchain, config/env, OS facilities | Preserve all executable entrypoints and arguments; adapter passes through supported flags | Yes | CLI golden tests, exit codes, install and help output | Only primary `artex` flag declarations mapped so far |
| ARTEX planner | `agent/planner.go`, `server/orchestration.go`, `server/scheduler.go` | Norma LLM/agent runtime, exploration DB, transcript store | Keep native planner; AEGIS dispatches objectives and observes state | Yes | Planner round, reassessment, trigger, timeout and recovery tests | Full trigger/goal/constraint semantics not yet enumerated |
| ARTEX worker execution | `agent/worker.go`, `agent/tools.go`, `server/engine.go` | Native toolset, sandbox, egress, DB, model provider | Keep native workers and execution workspace; no Python reimplementation | Yes | Intent claim/lease, worker stop, retry, budget and artifact tests | Full worker role and tool constructor map pending |
| ARTEX agent/tool assembly | `agent/assembly.go`, `agent/tools.go`, `agent/toolcatalog.go`, `agent/capability*.go` | Norma CoreTool API, MCP, skills, tool catalog | Discover capabilities via native metadata/bridge; preserve schemas | Yes | Tool catalog snapshot and call contract tests | Exhaustive tool names/schemas and dynamic augmentation not yet captured |
| ARTEX asset graph | `db/assets.go`, `db/companies.go`, `db/company_scope.go`, `server/assets.go` | PostgreSQL, asset store, company attribution | Read-only projection preserving IDs, types, relationships and scope provenance | Yes | CRUD, uniqueness, attribution and graph projection tests | Complete asset field/edge model and API consumers pending |
| ARTEX exploration graph | `db/explorations.go`, `db/coverage*.go`, `agent/tools.go`, `agent/planner.go` | PostgreSQL graph stores, planner/worker | Preserve native graph as a separate graph namespace; link assets via anchors | Yes | Node/edge state transitions, lineage, coverage and anchor tests | All node kinds, edge kinds and transitions not fully catalogued |
| ARTEX HTTP recording proxy | `traffic/`, `traffic/capture.go`, `traffic/traffic.go`, `server/traffic_*.go` | TLS CA, proxy runtime, traffic DB/index, storage | Keep native proxy; AEGIS stores references/metadata | Yes | Capture/replay, body/blob, HAR and stream parity | Proxy protocol and client/browser integration contract pending |
| ARTEX interception/approval | `intercept/`, `server/intercept.go`, `server/target_gate*.go` | Policy engine, DB persistence, UI approvals, sandbox | Preserve approval prompts and decisions; AEGIS pre-approval is additive | Yes | Allow/deny/defer, audit, target gate and race tests | Approval action taxonomy and API DTOs pending |
| ARTEX evidence | `evidence/`, `traffic/evidence.go`, `cmd/artex-evidence-verify/`, `server/stream_evidence.go` | Filesystem/object archive, DB metadata, traffic references | Preserve immutable native evidence IDs/hashes and expose signed references | Yes | Hash verification, evidence export/import and provenance tests | Evidence object schema and lifecycle needs full review |
| ARTEX findings/retests | `agent/finding_*.go`, `server/finding_*.go`, `db/findings.go`, `cvss/` | PostgreSQL, CVSS, traffic evidence | Normalize only into AEGIS projection; preserve native status/history | Yes | Finding state, duplicate, retest, CVSS and report tests | Handler-level schemas and all finding lifecycle transitions pending |
| ARTEX migrations/schema | `db/schema.sql`, `db/migrate.go`, `db/migrations/*.sql` | PostgreSQL, embedded migration runner/checksums | ARTEX owns its database and migration lifecycle; never share writes | Yes | Fresh install, upgrade from supported versions, rollback/restore tests | 52 migration files need detailed semantic dependency map |
| ARTEX LLM/provider profiles | `agent/provider.go`, `agent/bedrock_gateway.go`, `llmpool/`, `llmpolicy/`, `llmrec/`, `server/llm_*.go` | Provider SDKs, secret storage, profile/usage DB | Configure native engine providers separately from AEGIS model gateway | Yes | Provider/model matrix, retry/failover, redaction and usage tests | Exact provider names and env/config keys pending |
| ARTEX sandbox/egress | `sandbox/`, `landlock/`, `egress/`, `egress-guard/`, `server/isolation*.go` | Docker/OS sandbox, Landlock, Linux capabilities, network rules | Isolated ARTEX execution plane with its own policy enforcement | Yes | Escape tests, path grants, egress deny, resource and kill-switch tests | Runtime profiles and platform matrix pending |
| ARTEX browser | `server/sharedbrowser*.go`, `traffic/browser_proxy.go`, `extension/` | Chromium, CDP, proxy, websocket/SSE | Keep native browser service; AEGIS deep-links and observes events | Yes | Start/control/input/stream and takeover tests | Browser extension handshake and event schema pending |
| ARTEX MCP/integrations | `cmd/artex-mcp-*`, `mcphttp/`, `server/mcp_*.go`, `chatbridge/`, `notify/` | MCP SDK/transport, credentials, chat and notification APIs | Preserve each integration and its auth/config as native plugin capability | Yes | MCP transport, auth, tool discovery and delivery retry tests | Full integration config/secret inventory pending |
| ARTEX deployment/monitoring | `docker-compose*.yml`, `Dockerfile*`, `deploy/helm/artex/`, `telemetry/` | Docker, Kubernetes/Helm, PostgreSQL, optional services | Deploy as isolated engine stack; AEGIS monitors health without owning internals | Yes | Compose/Helm, network policy, backup/restore and telemetry tests | Profile-by-profile runtime verification pending |
| Strix CLI | `strix/interface/main.py`, `cli_args.py`, `cli.py`, `platform_cli.py` | Python 3.12+, Pydantic, Agents SDK, Docker, LiteLLM | Invoke native CLI as a worker process with preserved flags/config/output | Yes | CLI option, exit code, resume and noninteractive tests | Full parser and cloud subcommand inventory pending |
| Strix TUI | `strix/interface/tui/`, Go sidecar `internal/app`, `internal/protocol`, Python backend | Go 1.24, Bubble Tea, Python TUI bridge | Keep native TUI; AEGIS can deep-link or later reproduce event view | Yes | Protocol conformance, approvals, panels and reconnect tests | Full key bindings/commands and event schema pending |
| Strix agent factory | `strix/agents/factory.py`, `strix/agents/prompt.py` | OpenAI Agents SDK, Pydantic, LiteLLM | Preserve root/child construction and native lifecycle tools | Yes | Agent topology, tool schema and spawn/stop tests | Complete per-run topology and role model pending |
| Strix runner/session | `strix/core/runner.py`, `core/agents.py`, `core/sessions.py` | Agents SDK, Docker session, output store | Native worker process; adapter maps run IDs/events/status | Yes | Run lifecycle, cancel/resume/restart and event replay tests | No stable general remote OSS API verified; wrapper boundary needed |
| Strix host-side tools | `strix/tools/**`, `strix/agents/factory.py` | Agents SDK function tools, local state | Export native tool catalog and schemas; do not reimplement tool behavior | Yes | Every registered tool schema and invocation contract | SDK-provided capabilities and extra tools need exact inventory |
| Strix sandbox Shell/Filesystem | `strix/agents/factory.py`, SDK sandbox manifest, `strix/runtime/` | Agents SDK sandbox, Docker runtime | Keep commands inside Strix worker sandbox | Yes | Mount isolation, file permissions, command timeout and cleanup | Exact SDK tool/version behavior must be pinned |
| Strix security binaries | `containers/Dockerfile`, skills `strix/skills/tooling/` | Docker image packages, PATH, OS tools | Preserve image and tool versions; capability inventory exposed via engine | Yes | SBOM + binary presence/version tests | Skills describe some tools but do not prove full installed image contents |
| Strix skills | `strix/skills/`, `skills/*/SKILL.md`, `strix/tools/load_skill/` | Markdown files, prompt loader, extension paths | Mount original directories and pass native skill names | Yes | Enumerate all skill paths, resolution precedence and load tests | Per-skill config/dependency/side-effect review pending |
| Strix MCP | `strix/tools/mcp/{config,loader,client,registry,agent_tools}.py` | MCP SDK, stdio/HTTP transports, auth | Preserve per-run dynamic registry and connection lifecycle | Yes | Auth, filters, schema discovery, dispatch, reconnect and cleanup tests | All transport/config combinations and auth modes pending |
| Strix browser/proxy | `strix/tools/proxy/`, `strix/runtime/caido_*.py`, browser capability/skills | Caido SDK/service, browser runtime | Native Strix tools; unify evidence references only | Yes | Proxy connection, scope rules, request replay and browser lifecycle | Confirm exact browser capability API and Caido version compatibility |
| Strix code analysis | `strix/core/runner.py`, `interface/scan_setup.py`, code/recon skills, source target options | Git/local source workspace, sandbox, scanners | Pass source/workspace and diff options to native Strix runtime | Yes | Source mount boundaries, diff scope, multi-target and path tests | Tool-to-skill mapping and source artifact provenance pending |
| Strix vulnerability validation | `strix/tools/reporting/tool.py`, `strix/report/dedupe.py`, validation skills | CVSS, Pydantic, HTTP evidence refs | Preserve native report and confidence; AEGIS only correlates metadata | Yes | Evidence validation, duplicate/revision, severity and PoC review tests | AI-assisted validation assurance criteria need runtime evaluation |
| Strix remediation | `strix/tools/apply_patch/`, fix skills, report writer | Sandbox filesystem, patch tool, git | Approval-gated proposal; invoke native patch path only after explicit review | Yes | Diff preview, path confinement, rollback and retest tests | Full patch approval/rollback path not yet audited |
| Strix reporting/viewer | `strix/report/`, `strix/interface/viewer/`, frontend | ReportLab, Pygments, Vite/React | Retain native artifacts; unified report references originals | Yes | PDF/Markdown/JSON/CSV/SARIF and viewer auth tests | Viewer endpoint/event contract pending |
| Strix LLM | `strix/core/runner.py`, `strix/llm/`, `strix/config/`, `pyproject.toml` | OpenAI Agents SDK, LiteLLM, provider SDKs | Native provider configuration for Strix; AEGIS model router separate | Yes | Provider capability, tool calls, vision, streaming, retry and cost tests | Exact provider/model/environment matrix pending |
| Strix CI/CD | `.github/workflows/*.yml`, CI security skill, CLI fail-on/SARIF | GitHub Actions, Docker, SARIF | Call native CLI with pinned version and authorized scope | Yes | Pipeline exit code, SARIF, diff-scope and image tests | Workflow trigger/permissions/secrets matrix pending |
| Strix deployment/config | `containers/`, `scripts/`, `pyproject.toml`, `uv.lock`, `strix/config/` | Docker, Python, Go TUI, secrets/config | Independent engine service/worker deployment | Yes | Clean install, offline/local LLM, secrets, upgrades and restore | Complete config schema and container SBOM pending |

## Source audit links

- [ARTEX API endpoint inventory](ARTEX_API_ENDPOINTS.md)
- [ARTEX source inventory](ARTEX_SOURCE_INVENTORY.md)
- [Strix source inventory](STRIX_SOURCE_INVENTORY.md)
- [Phase 0 audit report and backlog](PHASE0_AUDIT_REPORT.md)

## Verification state as of this revision

- AEGIS authorization policy: **Locally tested** — `core/policy` and `core/cmd/aegis-policy`; this checks a supplied record and URL host/scheme/port only and is not an authorization service or engine safety boundary.
- Source-mapped: core architecture, route registration, principal entrypoints, main agent/runtime modules, major tool families, migration locations, deployment/CI locations.
- Partial: handler contracts, complete CLI options for all binaries, exact tool and skill configuration, provider matrix, runtime image contents, viewer/TUI protocols.
- Not implemented in AEGIS: all engine adapters, unified data projections, orchestration, dashboard and runtime parity tests.
- **No capability is marked fully preserved. Phase 0 remains open.**


## Engine compatibility classification

The integration approach for each capability is now assessed in [ENGINE_COMPATIBILITY_REPORT.md](ENGINE_COMPATIBILITY_REPORT.md). This is a provisional, source-based classification and does not indicate implementation or parity. Categories used: native execution, adapter-based integration, shared AEGIS service, requires upstream modification, not currently compatible, and requires further investigation.

Pinned source revisions for this assessment:
- ARTEX: `80e73dab1ab3dfe7ca3b6fc9d2d9f9592e768091`
- Strix: `1435efc26a73d0fcf7f8f2e572c610980716d71d`

**Compatibility conclusion:** retain ARTEX Go and Strix Python as independent engines with separate native databases, configuration, auth/policy, runtime, CLI and deployment. AEGIS owns cross-engine identity, engagement authorization, audit and normalized projections; adapters preserve native engine behavior. No capability is declared integrated or fully preserved.


## Verification classification (upstream CI evidence, 2026-12-29)

Status vocabulary for this audit: **verified** = direct evidence from a completed upstream workflow or runtime test for the exact pin; **partially verified** = some relevant jobs passed but scope is incomplete; **unverified** = no direct test evidence; **incompatible** = demonstrated contract conflict; **blocked** = required evidence cannot currently be obtained.

| Capability / verification surface | Status | Evidence and limitation |
|---|---|---|
| ARTEX shell scripts and shell tests | Partially verified | Upstream CI run #7194 shell job completed successfully. |
| ARTEX web extension checks/build | Partially verified | Upstream CI run #7194 web job completed successfully. |
| ARTEX govulncheck | Partially verified | Upstream CI run #7194 govulncheck job completed successfully; this is not a complete dependency/license audit. |
| ARTEX Go test/build/checks | Blocked / unverified | Go-related jobs were skipped in run #7194. No local run was possible with Go 1.23.2 vs declared 1.26.12. |
| Strix Python lint/type/security checks | Verified | Run #1302 lint job passed: uv lock check, Ruff, mypy and Bandit. |
| Strix Python tests | Verified | Run #1302 pytest jobs passed on Python 3.12 and 3.14. |
| Strix Go TUI | Verified | Run #1302 TUI job passed gofmt, go vet, build and race tests. |
| Strix viewer build | Verified | Run #1302 viewer job passed npm ci/build and committed-bundle check. |
| Strix wheel packaging | Verified | Run #1302 wheel job passed packaging, sidecar/viewer inclusion and clean-environment CLI checks. |
| Strix standalone binary | Verified | Run #189 binary job passed TUI build, PyInstaller build, version and provider-dependency checks. |
| Strix Docker image / installed binaries / SBOM | Blocked | No image build or package inventory available in the current runner. |
| Per-handler/API/CLI/skill parity | Unverified | Static inventories are not complete contracts or end-to-end parity tests. |

CI run references: [ARTEX #7194](https://github.com/BaaRai/ARTEX/actions/runs/52473663424), [Strix #1302](https://github.com/usestrix/strix/actions/runs/51636809258), [Strix Binary #189](https://github.com/usestrix/strix/actions/runs/51636809054).


## Supply-chain evidence update

See [DEPENDENCY_INVENTORY.md](DEPENDENCY_INVENTORY.md) for exact manifest/lockfile-derived records: ARTEX 87 go.mod requirement entries and 238 go.sum lines; Strix 128 uv.lock package records. ARTEX exact-pin govulncheck printed “No vulnerabilities found” using Go 1.27.5. Strix Python tests reported 3,077 passed, 3 xfailed and 121 warnings on both supported CI Python versions. No SBOM or complete license scan is available.


Detailed CI outputs: [UPSTREAM_CI_TEST_REPORT.md](UPSTREAM_CI_TEST_REPORT.md). Dependency lock evidence: [DEPENDENCY_INVENTORY.md](DEPENDENCY_INVENTORY.md). Local reproducibility requirements: [AUDIT_ENVIRONMENT.md](AUDIT_ENVIRONMENT.md).


## Required verification classifications (2026-12-29)

Use these exact labels; they are not interchangeable:
1. **Source inspected** — source and contract reviewed.
2. **Upstream CI verified** — relevant upstream job passed at the exact pinned commit.
3. **Locally reproduced** — executed in the isolated AEGIS audit environment with logs.
4. **Integration tested** — AEGIS adapter/service tested end-to-end with original engine.
5. **Not verified** — insufficient evidence.
6. **Blocked** — concrete environment/access/implementation blocker.

### Reconciled area-level status

| Area | Primary classification | Evidence / limitation |
|---|---|---|
| ARTEX API route registrations and permission gate | Source inspected | 342 API registrations catalogued; per-handler request/response/side-effect contracts incomplete. |
| ARTEX agent assembly and planner/worker | Source inspected | Assembly hook and dynamic tool composition inspected; exhaustive constructor/role inventory incomplete. |
| ARTEX Go build/test/race matrix | Blocked | CI run #7194 skipped Go jobs; local runner has Go 1.23.2, no PostgreSQL and no GitHub network. |
| ARTEX shell/web CI | Upstream CI verified | Relevant jobs passed at exact pin; not Go verification. |
| ARTEX govulncheck | Upstream CI verified | Workflow reported no vulnerabilities found; not a complete SBOM/license/image scan. |
| Strix Python lint/tests | Upstream CI verified | Exact-pin CI passed lint and pytest on Python 3.12/3.14. |
| Strix TUI/viewer/wheel/binary CI | Upstream CI verified | Exact-pin CI jobs passed; this does not establish AEGIS integration. |
| Strix CLI/config/MCP/TUI/viewer source facts listed in audit | Source inspected | Full command/route/setting/event inventories remain incomplete. |
| Strix Docker runtime/image package set | Blocked | No Docker/Podman or image build environment. |
| ARTEX/Strix AEGIS adapters | Not verified | No integration adapter has been implemented or tested in Phase 0. |
| AEGIS integration acceptance suite | Source inspected | Test specifications created; none executed. |
| Local reproduction / end-to-end integration | Not verified | No dedicated Ubuntu runner available; no AEGIS adapter implementation. |

Do not mark a capability “verified” solely because its source is mapped or because an unrelated CI job passed. Per-capability records must retain source paths, dependencies, integration strategy, required tests and limitations.


Integration test specification: [INTEGRATION_ACCEPTANCE_TESTS.md](INTEGRATION_ACCEPTANCE_TESTS.md). No acceptance test is yet integration-tested.


## Expanded source inventory and local execution evidence (Phase 0 push)

### Source-inspected capabilities

| Capability | Original source locations | Dependencies / integration approach | Verification status | Required tests / limitations |
|---|---|---|---|---|
| ARTEX API routing/auth | `server/server.go`, `server/routes.go`, route handler families under `server/*_api.go` | Native HTTP service; adapter must preserve permission wrapper, handler DTOs, object ownership and streaming semantics. | Source inspected | 342 API registrations catalogued; only representative handler bodies/contracts have been manually inspected. All handler schemas/side effects remain incomplete. |
| ARTEX agent roles | `agent/planner.go`, `agent/worker.go`, `agent/mainagent.go`, `agent/toolcatalog.go`, `agent/assembly.go` | Keep native Go agent runtime; register/dispatch through service adapter; preserve per-role tool subsets. | Source inspected | Exact per-tool schema and dynamic deferred-tool lifecycle remain incomplete. |
| ARTEX LLM providers | `agent/provider.go`, `llmpool/*`, `server/llmpool.go` | Preserve Anthropic, OpenAI chat/responses, Ollama, Bedrock gateway, profiles and ordered health-aware failover. | Source inspected | Provider contract and retry semantics need fixture tests against local mock endpoints. |
| ARTEX CLI/worker binaries | `cmd/*/main.go`, `sandbox/*`, `landlock/*`, `egress/*` | Keep native executables and their environment/protocol contracts. | Source inspected | 13 entrypoints inventoried; OS-specific runtime tests and all env interactions incomplete. |
| ARTEX Go build/static/SQL checks | Pinned `.github/workflows/ci.yml`, `go.mod`, `scripts/sql/*` | Ubuntu 24.04 + Go 1.26.12 + PostgreSQL 16 in ephemeral isolated runner. | Locally reproduced — passed | Exact checks completed in AEGIS run #1; full race suite still running at the last poll. |
| Strix skill library | `strix/skills/*`, `skills/*/SKILL.md` | Preserve all 78 built-in and 9 top-level procedural packs; run only with matching native binaries, sandbox and tool context. | Source inspected | Every skill Markdown file reviewed; not every optional command has been installed/executed. |
| Strix cloud CLI | `strix/interface/cloud/spec.py`, `runner.py`, `platform_cli.py` | Managed-cloud command adapter separate from local scan runtime; 139 declarative operations/23 groups. | Source inspected | Full per-operation HTTP field/error contract still needs a machine-readable extraction and cloud account integration test. |
| Strix config | `strix/config/settings.py`, `loader.py`, `tools/mcp/config.py` | Preserve env > saved JSON > defaults; main, dedupe, approval, context, runtime, web/MCP settings. | Source inspected | Full validation and precedence tests not yet run in AEGIS workflow. |
| Strix TUI/viewer | `strix/interface/tui/backend/*`, `strix/interface/viewer/*`, `strix/interface/tui/live_view.py` | Preserve protocol v3, correlated commands, revisioned collections, viewer capability sessions and route auth. | Source inspected | Event/route schemas and complete state transitions remain partially mapped. |
| Strix browser/proxy | `strix/tools/proxy/*`, `strix/runtime/caido_*`, `strix/runtime/session_manager.py`, browser skill | Keep native agent-browser/Chromium and Caido run-scoped proxy session. | Source inspected | Live browser/proxy operation still requires isolated fixture runtime test. |

### Local run status at latest report update

- ARTEX Go formatting/module/build/cross-build/vet/SQL/hookvm checks: **Locally reproduced — passed** in [run #1](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52500825945).
- ARTEX full Go race suite: **Not verified until job completes**; still in progress at last poll.
- First Strix local CI and image attempts: failed due errors in AEGIS audit workflow setup (wrong working directory and wrong Docker build context), not upstream failures. Corrected workflow is queued in [run #5](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52503278670).
- No Strix image, SBOM, Trivy report or AEGIS integration test is yet claimed complete.


### ARTEX Go verification status update

The exact pinned ARTEX Go 1.26.12 build/static/SQL integration checks and full all-package race suite are now **Locally reproduced — passed** in [run #1](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52500825945). Ubuntu 24.04 and PostgreSQL 16.16 were used. The separate root-only permission/migration tests remain pending in the four-shard matrix. This is not yet AEGIS engine-to-engine integration testing.


### Strix local execution update

- Strix Python 3.14 pytest: **Locally reproduced — passed on rerun** at the exact pin, CPython 3.14.10: 3,077 passed, 3 xfailed, 121 warnings. The first attempt had one intermittent process-reaping assertion failure (3,076 passed, 1 failed); the rerun passed without source changes.
- Strix Python 3.12 lint/test stage: passed in the current run; remaining TUI, viewer and wheel steps were still running at last poll.
- Strix Docker image: original image build passed; source/image SBOM and Trivy steps were still running.
- ARTEX race matrix: `other` and `traffic-db` shards passed in the current parallel run; `server-a` and `server-b` remained in progress. Root-only tests are in `server-a`.


### Strix image supply-chain verification update

The original pinned Strix Docker image build is **Locally reproduced — passed**. Syft image CycloneDX SBOM and Trivy image/source reports were generated and inspected. The image scan found 233 findings (0 Critical, 110 High, 103 Medium, 13 Low, 7 Unknown); source lockfile scan found 7 Critical plus 62 High. License metadata coverage is partial (2,062/5,697 image package entries). The separate Python environment SBOM is pending. See [STRIX_IMAGE_SCAN_REPORT.md](STRIX_IMAGE_SCAN_REPORT.md).


### Local verification matrix — run #2

- ARTEX: all four upstream-equivalent Go race shards passed; server test partition coverage/disjointness checks passed; root-only permission/migration regressions passed.
- Strix Python 3.12 and 3.14: 3,077 passed, 3 xfailed, 121 warnings on each runtime.
- Strix lint, TUI build/race, viewer build, wheel packaging/clean install and original Docker image build: passed.
- Strix image SBOM and Trivy source/image scans: generated and inspected. The image has 110 High findings and source lockfiles have 7 Critical findings; see the dedicated report.
- Not tested: AEGIS adapters, engine registration, task mapping, finding/evidence normalization, cross-engine failure isolation or authorization integration.


### Strix Python environment SBOM update

A locked CPython 3.12.16 environment SBOM is now generated. It contains 138 package PURLs, 120 license records and 18 packages without extracted license metadata. The installed environment confirms AnyIO 4.14.1, Pillow 12.3.0 and PyJWT 2.13.0, matching seven Critical lockfile advisories. Trivy's mounted-venv scan returned no findings despite these installed versions, so the lockfile scan remains authoritative and the venv scan coverage gap is outstanding.


### ARTEX source SBOM update

Source SBOM generated: 786 package PURLs (593 npm, 170 Go, 23 GitHub); 589 license records, 197 missing. Trivy source scan found zero dependency vulnerabilities but 10 Dockerfile misconfigurations (3 High root-user findings, 7 Low missing-healthcheck findings). ARTEX image builds and image-level scans remain pending.


### ARTEX API contract extraction update

The AST extractor has mapped 342 permission-enforced route registrations to 337 unique handler methods with no missing handler symbols. It identifies 7 dynamic route patterns, permissions, 146 query/path parameter reads, request type expressions for 56 routes, response/status expressions, DB-like calls and file-I/O indicators. This is **Source inspected**, not full request/response/side-effect verification. See [ARTEX_API_ENDPOINTS.md](ARTEX_API_ENDPOINTS.md) and its exact-pin artifact link.

## Verification state update — 2026-12-29

The matrix above describes native capabilities and intended integration; this execution evidence does **not** mean those capabilities are integrated into AEGIS.

| Engine capability | Exact-pin native verification | AEGIS preservation/integration state |
|---|---|---|
| ARTEX Go service | Go 1.26.12 build, vet, cross-builds, SQL checks, hookvm, full race suite and four-shard/root regression matrix passed | Not implemented; no adapter |
| ARTEX route handlers | AST extractor parsed 342 registrations, mapped 337/337 unique handler symbols; 342 API registrations (335 static, 7 dynamic) plus a separate SPA fallback explain the older 343 total entries | Semantic contract incomplete; no adapter |
| ARTEX source dependencies | Source SBOM generated; 786 package PURLs, 589 license records; Trivy source scan 0 dependency findings and 10 Dockerfile misconfigurations | Image-level scans pending; legal review incomplete |
| Strix Python runtime | Python 3.12.16 lint/tests passed; Python 3.14.11 pytest 3,077 passed, 3 xfailed, 121 warnings | Not integrated; no adapter |
| Strix TUI/viewer/wheel | TUI build/race, viewer build, wheel packaging/clean-install passed | Native surfaces verified; AEGIS dashboard not implemented |
| Strix sandbox image | Original image built; SBOM and Trivy scans generated; 233 image findings, including 110 High | Not production-cleared; 7 Critical source-lock findings require remediation/disposition |
| Strix dependency/license inventory | Python env SBOM and image SBOM generated; 2,062/5,697 image package components have extracted license metadata | Incomplete license coverage; legal review required |
| Cross-engine task/finding/evidence/agent/model workflows | No AEGIS integration tests executed | Not implemented; Phase 1 not started |

Do not change a row to “preserved” or “integrated” until the native interface is connected through an adapter and relevant acceptance tests pass.


### ARTEX image supply-chain status

All four original ARTEX images (main, runner, worker, egress-proxy) are **Locally reproduced — built** and scanned. Trivy found 64 Critical and 1,521 High findings across the four images (7,890 total findings). Main/runner run as root; license metadata missing for 1,612/3,090 per-image package entries. See [ARTEX_IMAGE_SCAN_REPORT.md](ARTEX_IMAGE_SCAN_REPORT.md). This is a material security blocker; image builds passing does not mean images are production-safe.


### Strix cloud command contract update

The complete declarative command/request inventory is now **Source inspected** and machine-extracted: 139 commands across 23 groups, with method/path, 120 query and 166 body parameter definitions, required flags, binary output and polling metadata. Response schemas and live HTTP error/transport behavior remain incomplete. See [STRIX_CLOUD_CONTRACTS.md](STRIX_CLOUD_CONTRACTS.md).

### ARTEX image verification update

| Capability | Exact-pin native verification | AEGIS preservation/integration state |
|---|---|---|
| ARTEX service images | Main, runner, worker and egress-proxy Docker builds passed; SBOMs generated; Trivy found Critical/High findings in all four images | Build verified, security clearance pending; remediation/rebuild required before production |


### Strix viewer API contract update

All 16 local viewer API routes (8 GET, 8 POST) are source-mapped with session/email-verification gates, request bodies, response behavior and callback dependencies in [STRIX_VIEWER_API.md](STRIX_VIEWER_API.md). This is **Source inspected**; no live viewer/OTP/relay integration is claimed.


### Strix TUI protocol contract update

Protocol v3, handshake/framing, capabilities, 10 command paths and payloads, event schemas, collection revision/delta/resync and global keybindings are source-mapped in [STRIX_TUI_PROTOCOL.md](STRIX_TUI_PROTOCOL.md). Source inspected; no AEGIS sidecar integration test.

| Strix Cloud CLI | 139 declarative commands extracted across 23 groups; request fields, idempotency, binary, wait and link metadata mapped | Optional external integration only; response schemas and server authorization not verified; no AEGIS adapter |

| Strix skill library | 78 built-in skill docs and 9 operational packs inventoried at exact pin | Stock sandbox lacks kubectl required by Kubernetes skill; Nmap installed but execution probe fails; runtime parity not complete |

| Strix TUI/viewer | Protocol v3 and native viewer routes/security controls mapped; upstream TUI race tests and viewer build passed | Native components must be preserved; remote viewer hardening and live security tests remain open |


### Strix skill dependency coverage

All 78 built-in skill docs and 9 top-level packs are now machine-inventoried by source path, frontmatter, tool mentions, install commands, environment-like tokens and MCP references. This is **Source inspected**, not runtime skill verification. Some skill-referenced tools are not installed in the base sandbox image; see [STRIX_SKILL_DEPENDENCIES.md](STRIX_SKILL_DEPENDENCIES.md).

| Strix agent tools/runtime config | 44 base tools, 47 decorated function definitions, 10 TUI command handlers and direct/dynamic env reads inventoried | Effective tools are dynamic (root/child, SDK FS/Shell, MCP, extras and provider wrappers); no AEGIS adapter |
