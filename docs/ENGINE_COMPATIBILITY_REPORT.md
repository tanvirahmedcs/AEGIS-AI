# Engine Compatibility Report

**Status:** Preliminary source-based compatibility assessment — Phase 0 remains open.  
**Pinned upstreams:** ARTEX `80e73dab1ab3dfe7ca3b6fc9d2d9f9592e768091`; Strix `1435efc26a73d0fcf7f8f2e572c610980716d71d`.

This report classifies integration boundaries, not feature parity. “Native execution” means AEGIS launches or links to the original engine's own implementation; it does not mean AEGIS has already integrated it. Each classification remains provisional until handler/tool contracts and runtime contract tests are complete.

## Classification key

- **Native execution** — retain and execute the original engine workflow unchanged.
- **Adapter-based integration** — translate AEGIS job/control/event/artifact envelopes to an existing native interface.
- **Shared AEGIS service** — capability belongs to the AEGIS control plane and is not duplicated inside engines.
- **Requires upstream modification** — native interface currently lacks a required supported hook; prefer an external wrapper first and revisit only with evidence.
- **Not currently compatible** — incompatible semantics or security constraints prevent safe integration as currently understood.
- **Requires further investigation** — source contract or runtime behavior is not sufficiently mapped.

## ARTEX compatibility matrix

| Original capability | Classification | Proposed boundary and rationale | Independent operation / remaining verification |
|---|---|---|---|
| ARTEX planner, worker scheduler and task lifecycle | Native execution + adapter-based integration | ARTEX remains authoritative for native planning and execution. Adapter submits native jobs and maps status/cancel/events without replacing planner behavior. | Preserve standalone ARTEX CLI/API and DB. Need job lifecycle, retries, resume, cancellation and event contracts. |
| 342 API route registrations and handlers | Adapter-based integration + requires further investigation | Prefer supported API routes, but map each route's DTO, permission, response, effects, pagination and stream before exposure. Do not proxy all routes indiscriminately. | Standalone API remains. Handler-level mapping incomplete; some routes may remain engine-local. |
| ARTEX authentication, sessions and permission system | Native execution | Keep engine authentication and route permissions active even behind AEGIS. AEGIS identity must not silently bypass native authorization. | Standalone login/session behavior preserved. Need identity mapping, token lifetime and revocation tests. |
| ARTEX assets and exploration graphs | Native execution + adapter-based integration | Keep native graph stores and IDs. AEGIS consumes provenance-preserving projections and links back to native records. | Native DB remains authoritative. Need complete schema/graph operation and migration audit. |
| ARTEX evidence, findings and traffic recording | Native execution + adapter-based integration | Preserve native evidence blobs, request/response captures, hashes and finding lifecycle. AEGIS stores references/projections, not lossy copies. | Native evidence workflows remain usable. Need artifact API, streaming, retention and integrity tests. |
| ARTEX intercept proxy, browser and shared browser | Native execution | Keep native proxy/browser services and policy enforcement. AEGIS may deep-link and correlate metadata. | Standalone proxy/browser path retained. Need protocol, auth, scope and session contract tests. |
| ARTEX native tool registry, skills and MCP | Native execution + adapter-based integration | Keep dynamic assembly, per-skill deferred tools, MCP sessions, tool unlocks and cleanup native. Adapter only invokes native job/tool mechanisms. | Native engine can operate with its original registry. Complete tool schemas, MCP modes and agent constructor inventory pending. |
| ARTEX LLM providers and model routing | Native execution | Preserve native provider profiles, capability selection and failover. AEGIS model routing is a separate control-plane service and must not override engine-specific policy. | ARTEX provider config remains independently usable. Full provider/env/model contract matrix pending. |
| ARTEX sandbox, Landlock, egress and approvals | Native execution | Native security boundary remains authoritative. AEGIS policy can impose stricter preflight gates but must never weaken native scope, egress or approval checks. | Native execution remains possible standalone. Require adversarial policy tests and sandbox integration verification. |
| ARTEX CLI and auxiliary binaries | Native execution + adapter-based integration | Launch native binaries as subprocesses only where API coverage is insufficient; preserve argument, env, exit-code and output contracts. | All 13 entrypoints remain separately runnable. Complete flags/env/protocol inventory pending. |
| ARTEX PostgreSQL schema and migrations | Native execution | Separate ARTEX database/schema and migration lifecycle; do not merge upstream migrations into AEGIS DB. | ARTEX can upgrade and run independently. Migration-by-migration compatibility and backup tests pending. |
| ARTEX deployment, telemetry and notifications | Native execution + shared AEGIS service | Retain native deploy/telemetry. AEGIS may aggregate health/metrics and provide cross-engine notifications without owning engine internals. | Native Compose/Helm paths retained. Profiles and telemetry contract tests pending. |

## Strix compatibility matrix

| Original capability | Classification | Proposed boundary and rationale | Independent operation / remaining verification |
|---|---|---|---|
| Strix CLI and scan lifecycle | Native execution + adapter-based integration | Execute the native Python CLI/runner as a worker process; pass native target, skill, workspace, instruction and output options. | Keep `strix` CLI and exit semantics. Full cloud command tree and parser contract pending. |
| Strix cloud/platform commands | Requires further investigation | Determine exact cloud API ownership, auth, tenancy, billing and hosted-run semantics before integrating; do not assume local CLI parity. | Cloud features remain outside AEGIS until API and licensing review. |
| Strix agent topology and orchestration | Native execution | Preserve root/child agents, native SDK lifecycle, delegation, messaging and wait/stop semantics. | Native Strix remains operable. Full agent topology and dynamic tool inventory pending. |
| Strix function tools and SDK sandbox tools | Native execution + adapter-based integration | Keep SDK-native tool implementations and their schemas inside Strix. AEGIS maps run metadata and results, not reimplementations. | CLI and native runtime retain complete tool behavior. Exact SDK tool/version contracts pending. |
| Strix skills and external skill packs | Native execution | Mount original skill directories and resolve native skill names through original loader; no conversion into simplified AEGIS prompts. | Standalone skill loading remains. All 78 built-ins and external skill dependencies need per-file verification. |
| Strix Docker runtime and security binaries | Native execution | Preserve native Docker sandbox, image entrypoint, PATH and tool versions. AEGIS schedules/isolates worker containers without sharing host privileges. | Independent Docker-based operation. Image build, resolved versions, SBOM and runtime smoke tests not executed. |
| Strix MCP registry and client | Native execution + adapter-based integration | Preserve per-run registry, auth, discovery, sessions and reconnection. AEGIS may expose configured connections but must not flatten dynamic MCP into a fixed list. | Native MCP setup remains. Transport/auth/config matrix pending. |
| Strix browser, Caido and proxy | Native execution | Keep browser/proxy service and scope controls in Strix. AEGIS stores references and correlation metadata only. | Standalone integration remains. Exact Caido/browser dependencies and lifecycle tests pending. |
| Strix reports, dedupe and vulnerability validation | Native execution + adapter-based integration | Native report remains source of truth; AEGIS correlates normalized metadata with explicit source and confidence. | Original reports and evidence stay available. Need report schema, validation and provenance tests. |
| Strix patch/remediation tools | Native execution; AEGIS approval is shared service | Native patch operation executes only after AEGIS engagement policy and human approval, with original path constraints and rollback retained. | Standalone behavior preserved under native policy. Approval, rollback and retest flow needs audit. |
| Strix viewer, event stream and TUI | Native execution + adapter-based integration | Keep original viewer/TUI and protocol. AEGIS can link to native sessions or consume a documented event adapter; no cloned UI before contract parity. | Viewer/TUI stay available. Complete routes, events, commands, schemas and auth tests pending. |
| Strix LLM providers and model settings | Native execution | Keep LiteLLM/provider settings and per-agent effort-model connections native. AEGIS gateway remains separate and optional. | Native local/cloud provider configuration retained. Full model/provider matrix pending. |
| Strix config, packaging and CI/CD | Native execution | Preserve `uv`, wheel, sidecar and static viewer packaging. AEGIS pins image and package artifacts and records SBOM/provenance. | Native install and CI path retained. Clean wheel/image builds and supply-chain verification pending. |

## Shared AEGIS control-plane services

| Capability | Classification | Boundary |
|---|---|---|
| User identity, authentication and RBAC | Shared AEGIS service | AEGIS governs users, organizations, projects and platform permissions; engine-native auth remains enforced for direct engine access. |
| Engagement authorization and target scope records | Shared AEGIS service | Immutable authorization evidence, scope constraints, expiry and approver identity gate job submission. Native engine scope controls remain an additional enforcement layer. |
| Cross-engine audit log | Shared AEGIS service | Append-only record of user action, approval, job submission, engine result references and administrative changes. Never replace native engine logs. |
| Cross-engine job catalogue and event correlation | Shared AEGIS service + adapter-based integration | Store normalized job IDs/status/timestamps and retain original engine IDs, event payload references and provenance. |
| Unified asset/finding/evidence projections | Shared AEGIS service | Store versioned projections with source-engine references; do not rewrite native evidence or silently merge conflicting findings. |
| Platform secrets and connection metadata | Shared AEGIS service | Encrypt AEGIS-managed credentials; engine-native secrets remain in native stores unless explicit supported credential injection is verified. |
| Global policy, budgets and approvals | Shared AEGIS service | Apply stricter global limits and approvals before launch; engine-local policy remains authoritative and may reject work. |
| Cross-engine dashboard and reporting | Shared AEGIS service | Build only after stable APIs and real engine-backed data; native viewer/report artifacts remain accessible. |

## Not currently compatible / prohibited shortcuts

1. **Single-runtime rewrite:** ARTEX is Go and Strix is Python with a Go TUI sidecar. A forced shared runtime would discard native semantics and is not an accepted integration strategy.
2. **Database unification:** merging engine migrations or using one shared schema risks breaking independent upgrades and provenance. Separate databases are required initially.
3. **Permission bypass:** AEGIS authentication must not become a proxy that bypasses native route permissions, target scope, approvals or sandbox enforcement.
4. **Lossy tool/skill conversion:** replacing native tool registries, MCP, skills or SDK sandbox tools with a smaller common set is not compatible with the parity requirement.
5. **Unreviewed remediation or destructive execution:** no generic AEGIS adapter may grant broader execution than the original engine's explicit scope and approval gates.
6. **Unverified cloud integration:** Strix hosted/cloud semantics cannot be classified as compatible until command/API and tenancy contracts are audited.

## Independent-operation model

- **ARTEX:** remains a separately deployable Go service with its own PostgreSQL database, configuration, secrets, migrations, API authentication, CLI binaries, skills, planner/worker, proxy, sandbox, evidence and native deployment profiles. AEGIS connects through a least-privilege service identity and a versioned adapter. If AEGIS is unavailable, ARTEX continues to run under its own authorization controls.
- **Strix:** remains a separately installable Python package and CLI, with its own `uv.lock`, model configuration, skills, MCP connections, Docker sandbox image, TUI sidecar, viewer, reports and CI workflows. AEGIS launches it as an isolated worker with explicit workspace/scope/secret mounts. If AEGIS is unavailable, users can invoke Strix natively.
- **Failure isolation:** adapter/network/database failure must not corrupt native engine state. AEGIS stores engine references and idempotency keys; retries must not duplicate a scan or remediation. Cancellation is propagated where supported and reported as unknown if the native engine cannot confirm it.
- **Versioning:** pin engine commits and image digests; adapters declare tested engine versions and fail closed on unsupported versions. Upgrades are explicit and require contract/regression tests.

## Evidence gaps and disposition

This assessment is source-based and provisional. Complete handler contracts, full CLI/config inventories, per-skill dependency analysis, all tool/provider schemas, full viewer/TUI protocol, image-resolved package inventory, SBOMs, license/advisory scans, and actual upstream test/build results remain incomplete. No integration is declared implemented or runtime-verified. Revisit all “requires further investigation” rows after those artifacts are complete.


## Verification evidence update — exact-pin upstream CI

GitHub Actions run records were retrieved for the exact pinned commits:
- ARTEX run #7194: shell tests, web extension checks/build and govulncheck passed. Go test/build/check jobs and other conditional jobs were skipped. Therefore ARTEX is **partially verified**, not fully build/test verified.
- Strix CI #1302: lint, Python pytest on 3.12 and 3.14, TUI gofmt/vet/build/race tests, viewer build and wheel packaging checks passed.
- Strix Binary #189: TUI build, PyInstaller binary build, CLI version and provider dependency checks passed.

These are upstream-hosted CI results; they are not local execution in AEGIS's audit runner. Docker image build, resolved package inventory, SBOM, full dependency/advisory review and handler-level integration contracts remain open. Links: [ARTEX run](https://github.com/BaaRai/ARTEX/actions/runs/52473663424), [Strix CI](https://github.com/usestrix/strix/actions/runs/51636809258), [Strix Binary](https://github.com/usestrix/strix/actions/runs/51636809054).


## Dependency and test evidence refinement

The exact-pin ARTEX govulncheck job reported “No vulnerabilities found” using Go 1.27.5, but ARTEX Go test/build jobs were skipped. Strix pytest jobs each reported 3,077 passed, 3 xfailed, 121 warnings on Python 3.12.16 and 3.14.11. The pinned lockfile-derived inventory is in [DEPENDENCY_INVENTORY.md](DEPENDENCY_INVENTORY.md); it is not an SBOM and does not complete license/advisory analysis.


## Verification classification reconciliation

The compatibility report uses six non-equivalent evidence labels: **Source inspected**, **Upstream CI verified**, **Locally reproduced**, **Integration tested**, **Not verified**, and **Blocked**. They must be applied at the smallest meaningful capability level.

- ARTEX Go suite/build: **Blocked** for local reproduction; upstream run #7194 skipped the Go gate because the path filter did not select Go changes.
- ARTEX shell/web and govulncheck jobs: **Upstream CI verified** only for those specific jobs.
- Strix Python, TUI, viewer, wheel and binary jobs: **Upstream CI verified** only for the workflow jobs recorded in the test report.
- Both engines' native CLI/API/runtime independent operation: **Not verified locally**; source architecture inspected but no runtime run in this audit.
- AEGIS adapter integration: **Not verified**; no adapter has been implemented in Phase 0.
- Strix image build and container SBOM: **Blocked** by absent Docker/Podman and scanner tools in current runner.

See [INTEGRATION_ACCEPTANCE_TESTS.md](INTEGRATION_ACCEPTANCE_TESTS.md) for explicit integration acceptance cases. No integration test is claimed passed.


## Latest capability-level reconciliation

| Capability | ARTEX | Strix | AEGIS integration consequence |
|---|---|---|---|
| Native engine source | Source inspected | Source inspected | Keep separate Go and Python services; no shared-runtime rewrite. |
| API/command contracts | Source inspected in part; 342 route registrations and representative handlers | Source inspected in part; 139 cloud operations and local CLI | Adapter must consume original interfaces; remaining DTO/response/event details block final adapter contract. |
| Agent/tool system | Source inspected: role-specific ToolSet, DB-managed schema/description/defaults, dynamic augmentation | Source inspected: 44 base tools, runtime extra-tool registry, Filesystem/Shell SDK capabilities, MCP dispatch | Preserve per-agent tool visibility, dynamic tool lifecycle and raw tool schema; static flattening is incompatible. |
| Provider routing | Source inspected: Anthropic, OpenAI chat/responses, Ollama, Bedrock gateway, profile pool/failover | Source inspected: main/dedupe/action-approval model connections and model routing | Shared AEGIS LLM service may broker provider credentials only if it preserves each engine's provider-specific request, streaming, retries and session semantics. |
| Skill system | Source inspected: 23 ARTEX skills, DB skill catalog and deferred skill/MCP tools | Source inspected: 78 built-in + 9 top-level Markdown packs | Share skill metadata/catalog optionally; execution stays engine-native. |
| TUI/viewer | ARTEX API/SSE and CLI surfaces source inspected | Strix protocol v3, viewer session capability and route families source inspected | Keep distinct native frontends; normalize events only with raw event provenance. |
| Browser/proxy | ARTEX shared browser, recording proxy, traffic/evidence pipeline source mapped | Strix agent-browser/Chromium and Caido proxy/session manager source inspected | These are not interchangeable; use separate adapters and preserve request IDs, captures and approval gates. |
| ARTEX Go build/static/SQL checks | Locally reproduced — passed | N/A | First isolated runner completed the pinned Go checks. |
| ARTEX full Go race suite | Not verified yet (in progress at last poll) | N/A | Do not sign off race coverage until run finishes. |
| Strix local CI/image/SBOM | N/A | Blocked pending corrected run | First attempts failed due AEGIS workflow working-directory/context mistakes; corrected run is queued, so no upstream defect inferred. |
| AEGIS end-to-end adapter | Not verified | Not verified | No adapter implementation or integration pass exists in Phase 0. |

The first ARTEX Go checks are distinct from upstream CI. The first local Strix failures are harness failures. The corrected workflow must complete before any Strix local result is recorded.


### ARTEX verification status update

ARTEX Go build, formatting, module integrity, cross-build, vet, SQL integration and full all-package race suite are now **Locally reproduced — passed** at the exact pinned SHA in [AEGIS run #1](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52500825945). Root-only permission/migration regression tests remain pending in the parallel shard matrix. No AEGIS adapter integration has been tested.


### Strix image and supply-chain verification

Strix pinned image build is now **Locally reproduced — passed**. Image SBOM and Trivy reports are generated. The image scan has 0 Critical but 110 High findings; the source/lockfile scan has 7 Critical and 62 High findings. This does not establish production readiness. Python environment SBOM and corrected package inventory/nmap probe remain pending. AEGIS engine integration remains untested.


### Completed native-engine verification

At the exact pinned commits, ARTEX's Go build/static/SQL checks, full race suite, four shard matrix and root-only permission regressions are now **Locally reproduced — passed**. Strix Python 3.12/3.14 tests, lint, TUI, viewer, wheel and original sandbox image build are also **Locally reproduced — passed**. Strix image/source SBOM and Trivy scans are generated. These are native engine verification results only; **Integration tested** remains false for both engines because AEGIS adapters and end-to-end cross-engine tests have not been implemented.


### Strix application dependency risk

The locked Strix Python application environment SBOM confirms three packages implicated in seven Critical lockfile advisories are installed: AnyIO 4.14.1, Pillow 12.3.0 and PyJWT 2.13.0. This is a material upstream supply-chain risk that must be resolved or explicitly accepted before production use. The Kali sandbox image itself has a separate scan profile. No AEGIS adapter or Phase 1 work should assume the pinned Strix Python dependency set is vulnerability-free.


### ARTEX source supply-chain evidence

ARTEX source SBOM is **Locally reproduced — generated** at the pinned revision: 786 package PURLs and 589 license records. Trivy source scan found no dependency CVEs but did find three High root-user Dockerfile misconfigurations and seven Low missing-healthcheck findings. Image-level SBOMs and scans are still pending. This is not legal license clearance.

## Exact-pin isolated verification and compatibility disposition — 2026-12-29

Native engine verification is now materially stronger than the earlier source-only assessment:

- ARTEX Go 1.26.12 build/module/cross-build/vet/SQL/hookvm and full race coverage passed in isolated Ubuntu runners; all four race shards and root-only permission/migration tests passed. Evidence: [Go run #1](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52500825945), [parallel run #6](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52505058892).
- Strix CPython 3.12.16 lint/tests, TUI, viewer, wheel and CPython 3.14.11 pytest passed at the exact pin. Python 3.14.11 reported 3,077 passed, 3 xfailed and 121 warnings. The original Strix image built and its SBOM/Trivy reports were generated.
- ARTEX source SBOM and Trivy source scan generated; ARTEX image-level builds/scans remain pending.
- ARTEX route extractor mapped 337/337 parsed unique handler symbols across 342 parsed registrations (335 static, 7 dynamic). The earlier 343 total HTTP route-entry count is reconciled as 342 permission-wrapped API registrations plus one SPA fallback route outside the API permission wrapper. Static hints do not equal complete request/response/effect contracts.

### Compatibility is not production readiness

The Strix source/lockfile scan reports seven Critical findings (AnyIO 4.14.1, Pillow 12.3.0, PyJWT 2.13.0) and 62 High findings. The built sandbox image has 110 High findings plus Medium/Low/Unknown findings. ARTEX source Dockerfiles have three High root-user findings and seven Low missing-healthcheck findings. These risks must be remediated or explicitly accepted with documented reachability analysis before production use.

### Adapter status

**No AEGIS adapter is implemented.** Native build/test evidence verifies the engines themselves at their pinned commits only. There is no engine registration, task dispatch, finding/evidence projection, central planner/model router, shared memory, dashboard or end-to-end authorization/scope integration test. All compatibility rows remain design/source compatibility, not implemented feature parity.

### Remaining blockers

- Complete semantic API/CLI/config/tool/provider/skill/TUI/viewer contracts, including errors, side effects, streams and cancellation.
- Preserve the distinction between 342 API registrations and the separate SPA fallback route outside the API permission wrapper.
- Complete ARTEX image SBOM/scans and inspect corrected Strix package inventory/nmap probe.
- Remediate or disposition supply-chain findings and license metadata gaps.
- Build and test adapters under [INTEGRATION_ACCEPTANCE_TESTS.md](INTEGRATION_ACCEPTANCE_TESTS.md).


### ARTEX deployment image compatibility and risk

The original main, runner, worker and egress-proxy images build successfully at the pinned ARTEX revision. Image SBOM/Trivy results show 64 Critical and 1,521 High findings across four images; main and runner run as root, and license extraction is incomplete. Native build compatibility is verified, but production deployment compatibility is **Not verified** until findings are triaged/remediated and root execution is justified or removed.


### Strix managed-cloud command surface

The pinned cloud command specification is now machine-extracted (139 commands/23 groups, request parameter contracts and polling/binary metadata). This is **Source inspected**; the cloud command transport's complete response/error semantics and live integration remain **Not verified**. AEGIS must preserve the distinction between the local scan CLI and managed-cloud CLI.

## ARTEX image compatibility and production risk

The exact pinned ARTEX main, runner, worker and egress-proxy images all build successfully. However, Trivy reports Critical findings in every image (main 55, runner 1, worker 7, egress proxy 1), plus 1,230 High findings in main. These findings do not mean every package is reachable or exploitable, but they are a material production blocker. See [ARTEX_IMAGE_SCAN_REPORT.md](ARTEX_IMAGE_SCAN_REPORT.md) for per-image SBOMs, unique CVEs, image IDs and triage requirements.

Native Go tests passing does not clear image packages or embedded binaries. AEGIS must pin and test exact image digests after remediation, and must not upgrade ARTEX dependencies or replace tools without rerunning the engine's native acceptance suite. The AEGIS adapter remains unimplemented.


### Strix viewer interface compatibility

The local viewer's 16 HTTP API routes are now source-mapped. It is a per-run local presentation/control surface, not a general engine REST API; steering and approvals require TUI callbacks, and HTTP transport has no built-in TLS. AEGIS should ingest native reports/artifacts rather than scrape viewer endpoints. Source inspected; live integration not verified.


### Strix TUI interface compatibility

The complete protocol-v3 source contract is documented in [STRIX_TUI_PROTOCOL.md](STRIX_TUI_PROTOCOL.md), including framing, command paths, events and collection synchronization. AEGIS must preserve native sidecar protocol and event semantics; a generic HTTP wrapper would be lossy. Source inspected; cross-process AEGIS interoperability not tested.

## Strix Cloud request contract mapping

The pinned Strix Cloud CLI command table is fully extracted: 139 commands in 23 groups, with request parameters, methods/paths, binary operations, wait/poll behavior, URL handoffs and idempotency flags. See [STRIX_CLOUD_COMMANDS.md](STRIX_CLOUD_COMMANDS.md). This is request-side CLI compatibility only; it does not provide complete server response schemas or prove server authorization/tenant boundaries. Cloud remains an optional external integration, separate from local Strix runtime.

## Strix skill-to-image compatibility findings

The 78 built-in Markdown skills and 9 operational packs are inventoried at the exact pin. Cross-checking skill references against the built sandbox found kubectl documented by the Kubernetes skill but absent from the pinned Dockerfile and package inventory. Nmap is installed but fails its root version probe with Operation not permitted. These are concrete runtime capability gaps; AEGIS must not claim full Strix skill parity until they are corrected or the affected skill is explicitly disabled/marked unavailable. See [STRIX_SKILL_INVENTORY.md](STRIX_SKILL_INVENTORY.md).

## Strix TUI and viewer compatibility

Protocol v3, capability negotiation, state/collection revisions, chunked bootstrap/delta/resync, structured command errors, local IPC and the native viewer route set are documented in [STRIX_TUI_VIEWER_AUDIT.md](STRIX_TUI_VIEWER_AUDIT.md). Preserve the native Go sidecar and Python viewer; do not replace them with simplified interfaces. The viewer's URL bearer token, non-Secure cookie, unbounded POST body and remote-exposure model require hardening before production use.


### Strix skill/runtime compatibility

All skill documents and top-level packs have source-level dependency inventories. Several referenced optional tools are not explicitly bundled in the base sandbox image and must be provisioned through separately approved host/MCP/plugin dependencies. Do not claim full skill parity solely from the 78+9 document inventory. Runtime validation remains **Not verified**.

## Strix runtime environment and tool assembly

The pinned source now has a static inventory of direct/dynamic env reads and factory tool candidates. AEGIS must preserve the 44-tool base tuple together with root/child lifecycle tools, interactive wait_for_user, registered/per-run extras, SDK Filesystem/Shell capabilities, action approvals, provider conversion and dynamic MCP catalog. See [STRIX_RUNTIME_SURFACE.md](STRIX_RUNTIME_SURFACE.md) and [STRIX_AGENT_TOOL_REGISTRY.md](STRIX_AGENT_TOOL_REGISTRY.md). A static list of 44 names is not feature parity.
