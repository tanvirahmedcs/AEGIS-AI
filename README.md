# AEGIS AI — Unified Security Intelligence Platform

AEGIS AI is an independent control plane designed to coordinate the full, native capabilities of [ARTEX](https://github.com/BaaRai/ARTEX) and [Strix](https://github.com/usestrix/strix), while adding centralized planning, multi-agent coordination, model routing, shared security intelligence, and a unified dashboard.

> **Development status: audit in progress; initial policy foundation implemented.** A dependency-free Go policy library and `aegis-policy` CLI validate explicit authorization records and check HTTP(S) target host/scheme/port scope. This is a local policy check only: AEGIS cannot create or retain approvals, prove the approver's identity, resolve DNS safely, launch assessments, or integrate ARTEX/Strix. Do not use it as an assessment launcher.

## Architecture principle

**Preserve both engines; do not rewrite them into smaller substitutes.** ARTEX remains a native Go service with its own agent/planner, graph, PostgreSQL, traffic, evidence, sandbox, UI and CLI. Strix remains a native Python runtime with its agent system, skills, tools/MCP, Docker sandbox, CLI/TUI, viewer and reports. AEGIS connects them through versioned adapters and maintains a separate unified intelligence/control plane.

## Phase 0 documents

- [ARTEX source audit](docs/ARTEX_AUDIT.md)
- [ARTEX source inventory](docs/ARTEX_SOURCE_INVENTORY.md)
- [ARTEX API endpoint inventory](docs/ARTEX_API_ENDPOINTS.md)
- [Strix source audit](docs/STRIX_AUDIT.md)
- [Strix source inventory](docs/STRIX_SOURCE_INVENTORY.md)
- [Feature matrix](docs/FEATURE_MATRIX.md)
- [Architecture](docs/ARCHITECTURE.md)
- [Engine integration plan](docs/INTEGRATION_PLAN.md)
- [Licensing review](docs/LICENSING.md)
- [Development roadmap](docs/DEVELOPMENT_ROADMAP.md)
- [Phase 0 audit report](docs/PHASE0_AUDIT_REPORT.md)

Phase 0 now includes exact-pin build/test reproduction, source inventories, an AST-derived ARTEX route/handler index, and generated SBOM/Trivy evidence. Semantic handler contracts, full per-skill/cloud/TUI/viewer contracts, ARTEX image scans, license/advisory disposition, and adapter acceptance tests remain open. The matrix does not mark native features as integrated or preserved.

## Repository principles

- Keep ARTEX and Strix in separate processes/containers with native dependencies.
- Preserve native APIs, CLIs, TUI/viewers, configuration and operational workflows.
- Keep engine-native data as source of truth; normalize through provenance-preserving projections.
- Enforce authorization and scope at both AEGIS and engine boundaries.
- Use approval gates for intrusive or high-impact actions.
- Treat model output and target content as untrusted.
- Never claim feature parity without automated tests against pinned upstream versions.

## Licensing

ARTEX is AGPL-3.0; Strix is Apache-2.0. AEGIS's license is undecided pending legal review. Separate processes do not automatically resolve license obligations. See [docs/LICENSING.md](docs/LICENSING.md).

## Build status

No ARTEX or Strix adapter is implemented and no assessment execution is exposed by AEGIS. Authentication, organization/project RBAC, durable unified storage, agent orchestration, model routing, dashboard, and engine parity tests remain future work. Phase 0 remains open; Phase 1 foundation work has begun but is incomplete. See [the policy CLI](core/README.md) and [roadmap](docs/DEVELOPMENT_ROADMAP.md).


## Audit references

- [Phase 0 consolidated audit](docs/PHASE_0_AUDIT_REPORT.md)
- [ARTEX audit](docs/ARTEX_AUDIT.md)
- [ARTEX image scan report](docs/ARTEX_IMAGE_SCAN_REPORT.md)
- [Strix audit](docs/STRIX_AUDIT.md)
- [Strix runtime surface inventory](docs/STRIX_RUNTIME_SURFACE.md)
- [Strix agent tool registry](docs/STRIX_AGENT_TOOL_REGISTRY.md)
- [Strix TUI and viewer audit](docs/STRIX_TUI_VIEWER_AUDIT.md)
- [Strix skill inventory](docs/STRIX_SKILL_INVENTORY.md)
- [Strix Cloud command contract](docs/STRIX_CLOUD_COMMANDS.md)
- [Dependency inventory](docs/DEPENDENCY_INVENTORY.md)
- [Engine compatibility report](docs/ENGINE_COMPATIBILITY_REPORT.md)
- [Upstream compatibility policy](docs/UPSTREAM_COMPATIBILITY_POLICY.md)

- [Upstream CI test report](docs/UPSTREAM_CI_TEST_REPORT.md)
- [Pinned dependency inventory](docs/DEPENDENCY_INVENTORY.md)
- [Audit environment specification](docs/AUDIT_ENVIRONMENT.md)
- [Upstream compatibility policy](docs/UPSTREAM_COMPATIBILITY_POLICY.md)

- [Integration acceptance tests](docs/INTEGRATION_ACCEPTANCE_TESTS.md)

- [Phase 0 pinned engine audit workflow](.github/workflows/phase0-engine-audit.yml)

- [Strix image and dependency scan report](docs/STRIX_IMAGE_SCAN_REPORT.md)

- [ARTEX container image SBOM and vulnerability report](docs/ARTEX_IMAGE_SCAN_REPORT.md)

- [Strix cloud command request contracts](docs/STRIX_CLOUD_CONTRACTS.md)

- [Strix local viewer HTTP API](docs/STRIX_VIEWER_API.md)

- [Strix TUI protocol v3 contract](docs/STRIX_TUI_PROTOCOL.md)

- [Strix skill-by-skill dependency inventory](docs/STRIX_SKILL_DEPENDENCIES.md)
