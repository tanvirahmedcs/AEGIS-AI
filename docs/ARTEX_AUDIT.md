# ARTEX source audit

**Repository:** https://github.com/BaaRai/ARTEX  
**Branch reviewed:** `main`  
**Review type:** repository-tree inventory, README/install/deployment review, and targeted source inspection.  
**Status:** preliminary source audit; not yet a line-by-line audit of all modules or a runtime compatibility test.

## Verified architecture and capabilities

ARTEX is a self-hosted Go application with a Next.js web interface, PostgreSQL persistence, Docker-managed execution components, and an embedded web UI in its Go distribution. The repository has substantial source areas for the agent runtime, server/API, database, traffic capture, interception/policy, sandboxing, evidence, reporting, LLM policy/pooling/recording, notifications, skills, and auxiliary commands.

The upstream README describes a planner/worker loop: a planner decomposes goals into intents, workers execute tools, and results are written to two linked graphs:
- **Asset graph:** shared target inventory and relationships.
- **Exploration graph:** per-task goals, intents, facts, findings, hints, and progress lineage.
- **Anchors:** connect exploration nodes to concrete assets.

The README and inspected source paths also establish:
- Agent assembly and dynamic tool augmentation, including skills and MCP tools.
- Planner scheduling, worker execution, task budgets, compaction, reassessment, and multi-model worker rotation/failover.
- Human approval and tool/action gates, target-scope controls, egress controls, and untrusted-output boundaries.
- HTTP recording/interception proxy and browser/traffic capture paths.
- PostgreSQL-backed assets, findings, task state, evidence, and activity.
- Evidence collection, verification/export tooling, finding triage, CVSS support, reports, and retesting workflows.
- Docker sandbox and runner/worker/egress-proxy services, with additional hardening and platform overlays.
- LLM provider configuration, model pools, health/failover policy, request recording, and local model guidance.
- CLI/server commands and optional integrations such as MCP, Android/ADB, Ghidra, chat bridges, S3-compatible task archives, and notification channels (exact feature status varies by module/configuration).

## Source areas inventoried

The current repository tree contains major areas including:
`agent/`, `cmd/`, `config/`, `db/`, `deploy/`, `egress/`, `evidence/`, `intercept/`, `llmpolicy/`, `llmpool/`, `llmrec/`, `report/`, `sandbox/`, `server/`, `skills/`, `traffic/`, and `web/`, plus Dockerfiles, Compose overlays, install scripts, documentation, and CI workflows.

Targeted files inspected include `README.md`, `go.mod`, `LICENSE`, `docker-compose.yml`, `config/config.go`, `cmd/artex/main.go`, `agent/assembly.go`, `agent/planner.go`, `server/server.go`, `db/assets.go`, `db/findings.go`, and `web/package.json`.

## Important integration implications

1. ARTEX is not just a scanner executable. Its server, UI, database, proxy, graph, agent, evidence, and sandbox lifecycles are tightly connected.
2. The safest initial integration is a separately deployed ARTEX service controlled through a versioned adapter/API boundary. Avoid importing ARTEX Go packages into the AEGIS Python control plane.
3. Preserve ARTEX's own task, company/scope, LLM, tool, approval, traffic, and evidence semantics. AEGIS should map them, not replace them with a lossy generic job model.
4. The integration must account for Docker socket access and per-task containers. The ARTEX execution plane must not share a privileged Docker socket or broad host mounts with the AEGIS API.
5. Asset and exploration graphs are distinct concepts. AEGIS's shared knowledge graph must preserve graph type, edge semantics, provenance, and native IDs.
6. API coverage, auth/session behavior, streaming/event endpoints, task lifecycle, and cancellation still require detailed endpoint-level review.

## Audit gaps / next inspection

- Enumerate every API route and its request/response schema.
- Inspect all database migrations and graph schema/constraints.
- Inventory all built-in tools, skill/MCP extension points, and configuration keys.
- Inspect traffic proxy and browser extension protocols.
- Review sandbox backends, Docker socket boundaries, egress proxy policy, and optional Kubernetes/Podman paths.
- Map CLI commands and every deployment profile.
- Run upstream unit/integration tests in an isolated environment and record the exact commit SHA and environment.
- Build a complete feature-by-feature compatibility matrix with evidence links to source files/tests.

## Current AEGIS status

No ARTEX code has been copied, modified, or embedded in AEGIS. No ARTEX adapter has been implemented or tested. All capabilities above are **audited/identified**, not yet preserved by AEGIS.
