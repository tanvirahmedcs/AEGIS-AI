# AEGIS AI — Phase 0 audit progress report

**Report date:** 2026-12-29  
**Upstream snapshots reviewed:**  
- ARTEX: `BaaRai/ARTEX` commit `80e73dab1ab3dfe7ca3b6fc9d2d9f9592e768091`
- Strix: `usestrix/strix` commit `1435efc26a73d0fcf7f8f2e572c610980716d71d`

## Executive summary

The initial source-level pass confirms that the two engines have materially different native execution models and should remain independently deployable. ARTEX is a Go service with a PostgreSQL-backed dual graph, planner/worker engine, extensive API, traffic capture/proxy, approval and OS-isolation controls. Strix is a Python agent runtime built on the OpenAI Agents SDK/LiteLLM, with Docker sandbox sessions, dynamic MCP, skill system, Caido proxy tools, CLI/TUI and viewer/reporting.

A static route extraction found 343 ARTEX API route registration entries (including helper-generated families). The ARTEX repository tree has 2,888 tracked files and the Strix tree inventory was inspected at commit above. This is not equivalent to reviewing every line of all files or validating runtime behavior. Phase 0 therefore remains **IN PROGRESS**, not complete.

## New audit artifacts

- [ARTEX API endpoint registrations](ARTEX_API_ENDPOINTS.md) — 343 source registration entries with handler and permission metadata.
- [ARTEX source inventory](ARTEX_SOURCE_INVENTORY.md) — API, CLI, agents, graphs, proxy, evidence, DB, LLM, sandbox, deployment and integration map.
- [Strix source inventory](STRIX_SOURCE_INVENTORY.md) — CLI/TUI, runtime, tools, skills, MCP, browser/proxy, code analysis, sandbox, reporting, LLM and CI map.
- [Feature matrix](FEATURE_MATRIX.md) — capability-level implementation and integration status.
- [Architecture](ARCHITECTURE.md), [integration plan](INTEGRATION_PLAN.md), [licensing](LICENSING.md), [roadmap](DEVELOPMENT_ROADMAP.md).

## Verified source observations

### ARTEX

- Recursive tree at pinned commit: 2,888 tracked files (not truncated).
- 343 API route registration entries statically extracted: 328 in `server/server.go`, 15 in helper route files. Some route paths are assembled dynamically; exact concrete path expansion remains outstanding.
- 13 executable Go entrypoints under `cmd/*/main.go`.
- 52 SQL files under `db/migrations/` plus schema baseline `db/schema.sql`.
- Planner and worker implementations: `agent/planner.go`, `agent/worker.go`; tool assembly: `agent/assembly.go`, `agent/tools.go`.
- Asset and exploration graph stores are distinct; preserve native IDs, node/edge kinds, anchors and provenance.
- Traffic and interception are substantial native subsystems; do not replace them with a generic proxy.
- OS sandboxing, egress controls, target gating, command interception and human approvals are distributed across `sandbox/`, `landlock/`, `egress/`, `intercept/`, `server/`.

### Strix

- Python package version 1.8.1 observed in `pyproject.toml`; console entrypoint is `strix.interface.main:main`.
- Agent construction and tool registry: `strix/agents/factory.py`; scan orchestration: `strix/core/runner.py`.
- Dynamic per-run MCP registry with auth, tool discovery, sessions and reconnection.
- Native Docker sandbox runtime in `strix/runtime/`; built-in backend registry lists Docker, with downstream custom backend hook.
- Built-in function tools are separate from security binaries in the sandbox image; skills document common tool workflows but do not prove every executable is installed.
- Native CLI/TUI/viewer and report artifacts are independent operational interfaces that must remain available during AEGIS integration.

## Feature-matrix verification policy

No feature is marked **Fully preserved**. A feature can only reach that state after native workflow mapping, configuration and output parity, evidence/provenance retention, cancellation/error semantics, and automated tests against pinned upstream commits. Documentation, source-path presence, or an adapter method alone are insufficient.

## Additional source work completed in this audit pass

- Captured all 343 statically registered ARTEX API route entries with handler/permission declarations.
- Listed the 13 ARTEX executable entrypoints and inspected argument protocols for the auxiliary binaries.
- Enumerated ARTEX skill documents and key subsystem source paths.
- Enumerated Strix's built-in skill paths and the base function-tool tuple from its agent factory.
- Inspected Strix CLI option declarations, TUI protocol version/capabilities, main keyboard event loop, viewer server entrypoint and Docker backend registry.
- Added explicit dependency, independent-operation, integration strategy, tests and blockers columns to the expanded feature matrix.

## Blockers to Phase 0 completion

1. Handler-level contract extraction for all ARTEX routes: DTOs, permission checks, errors, streaming, pagination, upload limits, side effects and native frontend consumers.
2. Exhaustive ARTEX CLI positional grammars, dedicated FlagSet options, all 13 executable environment contracts and full agent/tool constructor inventory.
3. ARTEX DB model and graph operation map with all migration semantics.
4. ARTEX provider list and exact per-provider environment/config/capability matrix.
5. Strix full CLI/cloud subcommand and configuration-key inventory.
6. Strix exhaustive skill inventory and per-skill dependencies; exact installed container executable/SBOM inventory.
7. Strix complete agent topology, SDK capability/tool list, viewer route table and runtime event protocol.
8. Strix provider/model compatibility, viewer routes/events/auth and remediation approval/rollback audit.
9. Runtime verification: ARTEX Go tests and Compose/Helm profiles; Strix pytest and Docker image tests. These were not executed in this static audit.
10. Legal review of distribution/hosting implications for AGPL-3.0 ARTEX and Apache-2.0 Strix.

## Prioritized implementation backlog (gated)

| Priority | Work item | Why / acceptance evidence | Gate |
|---|---|---|---|
| P0 | Finish ARTEX API contracts | All 343 route registrations mapped to DTOs, auth, effects, stream contracts and tests | Phase 0 |
| P0 | Finish Strix tool/skill/image inventory | Exact function tools, SDK capabilities, skills, installed binaries and versions | Phase 0 |
| P0 | Finish configuration/provider matrices | Every config key, secret, provider and model capability traced | Phase 0 |
| P0 | Run upstream test/build matrices | Green reproducible tests on pinned commits and documented profiles | Phase 0 |
| P0 | Licensing/distribution decision | Written legal review and attribution/SBOM approach | Before redistribution |
| P1 | AEGIS foundation | Auth/RBAC, project/engagement, authorization record, audit events, DB migrations and policy envelope | After Phase 0 sign-off |
| P1 | Engine adapter contracts | Versioned health/capability/job/event/cancel/artifact interfaces with contract tests | After foundation |
| P1 | ARTEX adapter | Calls native API/CLI without bypassing native policy; preserves graph and evidence references | Engine test environment |
| P1 | Strix worker adapter | Invokes native CLI/runtime, preserving skills, MCP, workspace, Docker sandbox and artifacts | Engine test environment |
| P2 | Unified intelligence projections | Idempotent asset/finding/evidence projections with source provenance | Both adapters stable |
| P2 | Model gateway and orchestrator | Capability-aware model routing, task DAG and approvals; never overrides engine policies | Foundation stable |
| P2 | Dashboard and unified reporting | Real engine data, native deep links and preserved report artifacts | Stable APIs |
| P3 | Integrations and deployment hardening | CI/CD, notifications, monitoring, backups, multi-host deployment | Parity tests |

## Phase 0 exit criteria

Phase 0 is complete only when the remaining tasks above are closed or explicitly dispositioned with source evidence, tests and known limitations. Until then, do not start ARTEX/Strix replacement implementations and do not describe either engine as integrated.

## Implementation milestone decision

The next approved implementation milestone is **Phase 1 — AEGIS foundation**, but it is gated on Phase 0 sign-off. Safe independent preparation (design of versioned contracts and audit automation) can proceed; no engine replacement, execution adapter, or dashboard-first implementation is approved before the audit gate.


## Deep-dive addendum

See [Phase 0 deep-dive addendum](PHASE0_DEEP_DIVE_ADDENDUM.md) for newly inspected ARTEX authorization/config/tool-assembly facts, Strix CLI/settings/Docker/viewer facts, and explicit runtime-verification limits. This pass does not close any Phase 0 gate; no upstream build/test was run.


## Latest audit increment — compatibility and execution feasibility

### Pinned upstream revisions

- ARTEX: `80e73dab1ab3dfe7ca3b6fc9d2d9f9592e768091` ([commit](https://github.com/BaaRai/ARTEX/commit/80e73dab1ab3dfe7ca3b6fc9d2d9f9592e768091)).
- Strix: `1435efc26a73d0fcf7f8f2e572c610980716d71d` ([commit](https://github.com/usestrix/strix/commit/1435efc26a73d0fcf7f8f2e572c610980716d71d)).

Both commit objects were retrieved from GitHub and the returned commit SHA matched the requested pin.

### Compatibility assessment

Added [ENGINE_COMPATIBILITY_REPORT.md](ENGINE_COMPATIBILITY_REPORT.md), classifying original capabilities and defining independent operation. The assessment is provisional. It deliberately avoids treating source presence as successful integration.

### Runtime and SBOM execution feasibility check

A local execution-environment probe returned:
- Docker: unavailable; Podman: unavailable.
- Git: available, but outbound DNS/network access unavailable. An attempted clone of Strix failed with `Could not resolve host: github.com`.
- Go: 1.23.2, below ARTEX's declared Go 1.26.12 requirement.
- Python: 3.13.5; Strix upstream CI tests Python 3.12 and 3.14.
- Node: 22.16.0; Strix viewer CI uses Node 24.
- uv: 0.10.0.
- SBOM/security scanners `syft`, `trivy`, `grype`: unavailable.

Consequences:
- Neither upstream repository could be checked out at its exact pinned revision in this execution environment.
- ARTEX build/test was not attempted because the installed Go toolchain is incompatible with its declared go directive.
- Strix Python/TUI/viewer suites and Docker image build were not run: source checkout/dependency retrieval is blocked; Docker/Podman are absent; local Node is not the CI version.
- No SBOM was generated. No resolved image package versions or vulnerability scan results are claimed.
- License/advisory inventory is not complete. The upstream repository license declarations are documented separately, but transitive dependency licenses and CVEs require lockfile/package/image scanning at the pinned revisions.

**Actual command result:** `git clone --filter=blob:none --no-checkout https://github.com/usestrix/strix.git /tmp/strix-audit` failed with `fatal: unable to access 'https://github.com/usestrix/strix.git/': Could not resolve host: github.com`. The chained checkout therefore did not execute. No test suite ran; no tests passed, failed or were skipped by a test runner. Runtime verification is blocked, not green.

### Updated Phase 0 assessment

Phase 0 remains **IN PROGRESS**. The compatibility report is committed, but handler-level contracts, complete inventories, dependency/advisory/SBOM outputs and exact-pinned runtime tests remain open. Runtime execution requires a network-enabled isolated runner with Docker/BuildKit, Go 1.26.12, Python 3.12 and 3.14, Node 24, uv, and SBOM/vulnerability tooling (or equivalent reproducible CI runners). The audit must resume there before sign-off.


## Latest upstream CI evidence

The detailed exact-pin workflow/job results are in [UPSTREAM_CI_TEST_REPORT.md](UPSTREAM_CI_TEST_REPORT.md). Strix pytest passed with 3,077 passed, 3 xfailed and 121 warnings on each CI Python version; ARTEX govulncheck reported no vulnerabilities, while its Go test/build jobs were skipped by path filters. Local builds/tests and Strix Docker/SBOM work remain pending.
