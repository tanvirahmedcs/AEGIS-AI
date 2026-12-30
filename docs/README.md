# AEGIS AI Documentation

This directory contains architecture decisions, upstream source audits, compatibility evidence, integration contracts, and development planning.

## Start here

| Order | Document | Purpose |
|---:|---|---|
| 1 | [Project README](../README.md) | Product overview, current status, local run instructions |
| 2 | [Architecture](ARCHITECTURE.md) | Target architecture, boundaries, and design principles |
| 3 | [Feature matrix](FEATURE_MATRIX.md) | ARTEX/Strix capability inventory and integration state |
| 4 | [Integration plan](INTEGRATION_PLAN.md) | Adapter and control-plane integration strategy |
| 5 | [Development roadmap](DEVELOPMENT_ROADMAP.md) | Delivery phases and outstanding work |
| 6 | [Implementation ledger](../core/IMPLEMENTATION_STATUS.md) | Code-level implemented/not-implemented status |
| 7 | [Licensing review](LICENSING.md) | Upstream license analysis and open questions |

## Phase 0 — Source and compatibility audit

| Document | Coverage |
|---|---|
| [Consolidated Phase 0 audit](PHASE_0_AUDIT_REPORT.md) | Combined audit findings, evidence, and open gaps |
| [Phase 0 audit report](PHASE0_AUDIT_REPORT.md) | Earlier audit summary |
| [Deep-dive addendum](PHASE0_DEEP_DIVE_ADDENDUM.md) | Additional source-level investigation |
| [Audit environment](AUDIT_ENVIRONMENT.md) | Reproducibility environment and tooling |
| [Upstream CI test report](UPSTREAM_CI_TEST_REPORT.md) | Exact-pin upstream CI reproduction evidence |
| [Dependency inventory](DEPENDENCY_INVENTORY.md) | Dependency and toolchain inventory |
| [Engine compatibility report](ENGINE_COMPATIBILITY_REPORT.md) | Compatibility constraints and integration risks |
| [Upstream compatibility policy](UPSTREAM_COMPATIBILITY_POLICY.md) | Pinning and upgrade policy |
| [Integration acceptance tests](INTEGRATION_ACCEPTANCE_TESTS.md) | Required acceptance coverage |

## ARTEX audit

| Document | Coverage |
|---|---|
| [ARTEX audit](ARTEX_AUDIT.md) | Detailed source and runtime audit |
| [ARTEX source inventory](ARTEX_SOURCE_INVENTORY.md) | Packages, executables, skills, and source map |
| [ARTEX API endpoints](ARTEX_API_ENDPOINTS.md) | API route and handler inventory |
| [ARTEX image scan report](ARTEX_IMAGE_SCAN_REPORT.md) | Container image and vulnerability scan evidence |

## Strix audit

| Document | Coverage |
|---|---|
| [Strix audit](STRIX_AUDIT.md) | Detailed source and runtime audit |
| [Strix source inventory](STRIX_SOURCE_INVENTORY.md) | Packages, runtime, and source map |
| [Strix runtime surface](STRIX_RUNTIME_SURFACE.md) | CLI and runtime surfaces |
| [Strix agent tool registry](STRIX_AGENT_TOOL_REGISTRY.md) | Built-in and dynamic agent tool contracts |
| [Strix skill inventory](STRIX_SKILL_INVENTORY.md) | Built-in and operational skill packs |
| [Strix skill dependencies](STRIX_SKILL_DEPENDENCIES.md) | Per-skill dependency mapping |
| [Strix TUI and viewer audit](STRIX_TUI_VIEWER_AUDIT.md) | Terminal UI and web viewer investigation |
| [Strix TUI protocol](STRIX_TUI_PROTOCOL.md) | TUI protocol contract |
| [Strix viewer API](STRIX_VIEWER_API.md) | Local viewer HTTP API |
| [Strix cloud commands](STRIX_CLOUD_COMMANDS.md) | Cloud CLI command inventory |
| [Strix cloud contracts](STRIX_CLOUD_CONTRACTS.md) | Cloud request and response contracts |
| [Strix image scan report](STRIX_IMAGE_SCAN_REPORT.md) | Container image and dependency scan evidence |

## Documentation conventions

- The root README is the concise, user-facing project entry point.
- The core README documents only the executable Go module and its actual behavior.
- This index links to detailed audit records; audit documents should retain their evidence and historical context.
- `core/IMPLEMENTATION_STATUS.md` is the authoritative implementation ledger. Update it whenever code changes.
- Use explicit status labels such as **implemented**, **partial**, **planned**, and **blocked**. Do not describe a design proposal or discovery probe as a completed integration.
- Keep upstream revisions, commands, CI run references, and known limitations exact and reproducible.
