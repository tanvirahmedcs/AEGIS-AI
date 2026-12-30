# AEGIS AI

**Unified Security Intelligence & Assessment Control Plane**

AEGIS AI is an open-source security platform under active development. Its long-term architecture brings together the native capabilities of [ARTEX](https://github.com/BaaRai/ARTEX) and [Strix](https://github.com/usestrix/strix), with a unified control plane for authorization, orchestration, agent coordination, model routing, evidence, findings, and reporting.

> **Project status — 30 December 2026:** AEGIS is an early-stage implementation, not a production-ready security product. The current Go service provides health/readiness endpoints, native engine health/version discovery, foundational identity and tenant controls, project endpoints, authorization-scope primitives, and an append-only audit store. It does **not** launch or orchestrate security assessments. ARTEX and Strix execution adapters, runtime-enforced authorization, the AI orchestration layer, unified findings, and the web dashboard are not complete.

[![Repository](https://img.shields.io/badge/GitHub-AEGIS--AI-181717?logo=github)](https://github.com/tanvirahmedcs/AEGIS-AI)
[![Status](https://img.shields.io/badge/status-active%20development-orange)](docs/DEVELOPMENT_ROADMAP.md)
[![Go](https://img.shields.io/badge/Go-core-00ADD8?logo=go&logoColor=white)](core/go.mod)
[![Security](https://img.shields.io/badge/security-authorized%20testing-2E8B57)](#security-and-authorized-use)

---

## Contents

- [Project vision](#project-vision)
- [Design principles](#design-principles)
- [Architecture](#architecture)
- [Current implementation](#current-implementation)
- [Repository layout](#repository-layout)
- [Prerequisites](#prerequisites)
- [Run the current API](#run-the-current-api)
- [Configuration](#configuration)
- [API endpoints](#api-endpoints)
- [Native engine discovery](#native-engine-discovery)
- [Documentation](#documentation)
- [Security and authorized use](#security-and-authorized-use)
- [Upstream projects and pinned revisions](#upstream-projects-and-pinned-revisions)
- [Licensing](#licensing)
- [Development and contribution](#development-and-contribution)
- [Roadmap](#roadmap)
- [Disclaimer](#disclaimer)

## Project vision

AEGIS is intended to provide one coherent operating layer across multiple specialist security engines without discarding their native strengths.

The target platform is designed to provide:

- **Unified control plane:** organizations, projects, engagements, authorization records, policies, task lifecycle, and audit history.
- **Native engine interoperability:** independent ARTEX and Strix services connected through versioned adapters.
- **AI-assisted planning:** a planner that decomposes approved objectives into bounded tasks and delegates them to suitable agents and engines.
- **Agent coordination:** agent registry, task dependencies, delegation, shared context, cancellation, and human oversight.
- **Model flexibility:** provider abstraction, capability-aware routing, fallback, usage budgets, and policy controls.
- **Unified security intelligence:** normalized assets, findings, evidence, provenance, severity, risk history, and cross-engine relationships.
- **Operational experience:** APIs, dashboard, reports, notifications, integrations, and self-hosted deployment.

These are architectural goals, not a claim that every capability is currently implemented. See the [implementation ledger](core/IMPLEMENTATION_STATUS.md) and [roadmap](docs/DEVELOPMENT_ROADMAP.md) for verified status.

## Design principles

1. **Preserve native engines.** Do not rewrite ARTEX or Strix as reduced AEGIS-native substitutes.
2. **Keep process and data boundaries explicit.** Each engine retains its native runtime, dependencies, tools, skills, configuration, and operational interface.
3. **Make authorization enforceable.** A written scope record is not enough; workers must enforce target, resolved-IP, redirect, DNS-rebinding, action, and egress policy at execution time.
4. **Require human approval for sensitive actions.** Approval must be attributable, scoped, time-bound, revocable, and auditable.
5. **Preserve provenance.** Normalized records must retain the originating engine, native identifiers, timestamps, and evidence references.
6. **Treat AI output as untrusted.** Hypotheses are not confirmed vulnerabilities. Target content and tool output must not override system policy.
7. **Fail closed.** Missing authorization, unavailable policy services, unknown engine state, or invalid configuration must not silently permit execution.
8. **Prove compatibility.** Feature parity requires automated tests against pinned upstream versions.

## Architecture

```text
                         AEGIS AI
┌─────────────────────────────────────────────────────────────┐
│ API / Dashboard / Identity / Organizations / Projects       │
├─────────────────────────────────────────────────────────────┤
│ Authorization • Policy • Human Approval • Audit             │
├─────────────────────────────────────────────────────────────┤
│ Planner • Task DAG • Agent Registry • Shared Context         │
├─────────────────────────────────────────────────────────────┤
│ Model Router • Provider Adapters • Budgets • Secret Boundary │
├─────────────────────────────────────────────────────────────┤
│ Engine Adapters • Task Lifecycle • Result Normalization      │
└───────────────────────┬───────────────────┬─────────────────┘
                        │                   │
             ┌──────────▼────────┐ ┌────────▼─────────┐
             │ ARTEX (native Go) │ │ Strix (native Py)│
             │ API / agents / DB │ │ agents / tools   │
             │ traffic / evidence│ │ Docker / MCP     │
             │ sandbox / CLI / UI│ │ CLI / TUI / viewer│
             └───────────────────┘ └──────────────────┘
```

The diagram describes the intended architecture. The current implementation covers only a subset of the AEGIS control-plane foundations and engine discovery. It does not yet provide the task dispatch or execution flow shown above.

## Current implementation

### Implemented foundations

- Go module and standalone API executable.
- Typed engine interface and concurrency-safe ARTEX/Strix registry.
- ARTEX health/version discovery through its native `GET /api/health` endpoint.
- Strix version discovery through a bounded direct `strix --version` process invocation.
- Health, readiness, and engine discovery endpoints.
- PostgreSQL migrations with an advisory lock and checksum drift detection.
- Password hashing, opaque bearer sessions, and login/logout foundations.
- Organization membership roles and a conservative RBAC permission model.
- Organization-scoped project list/read/create endpoints.
- Authorization-scope evaluation primitives for HTTP(S) URL host, scheme, and port.
- Append-only PostgreSQL audit events with per-organization hash-chain verification.
- Unit and PostgreSQL integration tests for implemented foundations.

### Not yet implemented

- ARTEX and Strix assessment execution and native workflow parity.
- Runtime authorization enforcement for DNS, resolved IPs, redirects, rebinding, and network egress.
- Approval lifecycle, approval-bound execution tokens, and complete engagement APIs.
- Durable task queue, worker leases, retries, cancellation, and recovery.
- AI planner, agent runtime, delegation, shared memory, and model provider routing.
- Canonical asset/finding/evidence/report data model and correlation.
- Complete production identity controls, MFA, SSO/OIDC, account recovery, and distributed rate limiting.
- Operational dashboard, notifications, external integrations, and production deployment.
- End-to-end, security, performance, resilience, and engine-parity acceptance testing.

**Do not interpret a healthy engine-discovery result as authorization or readiness to run an assessment.** The API currently does not dispatch assessments.

## Repository layout

```text
AEGIS-AI/
├── .github/
│   └── workflows/       # CI and audit workflows
├── core/
│   ├── api/              # HTTP API and handlers
│   ├── auth/             # Password and session foundations
│   ├── cmd/              # aegis-api and aegis-admin executables
│   ├── domain/           # Core domain types
│   ├── engineadapter/    # Native engine discovery adapters
│   ├── migrations/       # PostgreSQL schema and migration runner
│   ├── platform/         # Engine interface and registry
│   ├── policy/           # Authorization and target-scope primitives
│   ├── store/            # PostgreSQL persistence and audit chain
│   ├── tenant/           # Organization membership and RBAC
│   ├── go.mod
│   ├── README.md
│   └── IMPLEMENTATION_STATUS.md
├── docs/
│   ├── README.md         # Documentation index
│   ├── ARCHITECTURE.md
│   ├── DEVELOPMENT_ROADMAP.md
│   ├── FEATURE_MATRIX.md
│   ├── INTEGRATION_PLAN.md
│   ├── LICENSING.md
│   └── ...               # Detailed upstream audits and contracts
├── scripts/              # Repository automation and audit helpers
└── README.md
```

The tree above is a high-level guide; consult the repository for the complete file list.

## Prerequisites

For the current Go control-plane module:

- Go version compatible with the `go` directive in [`core/go.mod`](core/go.mod).
- PostgreSQL 16 recommended for database-backed development and integration tests.
- Git.

ARTEX and Strix have separate native prerequisites. Their runtimes are not installed automatically by the current AEGIS API. See the upstream projects and the [engine compatibility report](docs/ENGINE_COMPATIBILITY_REPORT.md).

## Run the current API

From the repository root:

```bash
cd core
go mod download
go test -race ./...
go vet ./...
go build ./...
go run ./cmd/aegis-api
```

The API listens on `127.0.0.1:8080` by default. In a second terminal:

```bash
curl --fail http://127.0.0.1:8080/healthz
curl --fail http://127.0.0.1:8080/readyz
curl --fail http://127.0.0.1:8080/v1/engines
```

The API can start without a database for read-only health and engine-discovery routes. Database-backed identity, project, and audit functionality requires PostgreSQL and `AEGIS_DATABASE_URL`. Follow [core setup and bootstrap instructions](core/README.md) before enabling those routes.

> This is a developer preview. Do not expose it directly to the public internet or use it to launch live assessments.

## Configuration

| Variable | Purpose | Default / requirement |
|---|---|---|
| `AEGIS_LISTEN_ADDR` | API bind address | `127.0.0.1:8080` |
| `AEGIS_DATABASE_URL` | PostgreSQL connection URL | Optional for discovery-only mode; required for DB-backed features |
| `AEGIS_ARTEX_URL` | ARTEX native API base URL | `http://127.0.0.1:8787` |
| `AEGIS_STRIX_BIN` | Strix CLI executable | `strix` on `PATH` |

Never commit credentials, tokens, private keys, production database URLs, or real customer assessment data. Supply secrets through an appropriate local secret manager or protected environment injection.

## API endpoints

The current API surface includes:

| Method | Endpoint | Purpose | Availability |
|---|---|---|---|
| `GET` | `/healthz` | Process health | Current |
| `GET` | `/readyz` | Readiness | Current |
| `GET` | `/v1/engines` | ARTEX/Strix discovery status | Current |
| `POST` | `/v1/auth/login` | Create bearer session | Requires database configuration |
| `POST` | `/v1/auth/logout` | Revoke bearer session | Requires database configuration |
| `GET` | `/v1/orgs/{orgID}/projects` | List organization projects | Requires database and membership |
| `GET` | `/v1/orgs/{orgID}/projects/{projectID}` | Read organization project | Requires database and membership |
| `POST` | `/v1/orgs/{orgID}/projects` | Create project | Requires database, permission, and audit store |

These endpoints are not a complete production API. Consult source code and tests for request/response details; the route set may evolve during development.

## Native engine discovery

AEGIS currently probes the native engines independently:

- **ARTEX:** configure `AEGIS_ARTEX_URL`; the adapter requests `GET /api/health` and validates the service identity and version.
- **Strix:** configure `AEGIS_STRIX_BIN`; the adapter runs `strix --version` directly, without a shell, under a bounded timeout.

Discovery is deliberately separate from assessment execution. It does not prove that an engine is correctly configured for an engagement, that a target is authorized, or that an assessment can safely run.

## Documentation

Start with the [documentation index](docs/README.md).

| Document | Description |
|---|---|
| [Architecture](docs/ARCHITECTURE.md) | Target system architecture and boundaries |
| [Integration plan](docs/INTEGRATION_PLAN.md) | How native engines are intended to connect |
| [Feature matrix](docs/FEATURE_MATRIX.md) | Engine capabilities and integration status |
| [Development roadmap](docs/DEVELOPMENT_ROADMAP.md) | Phases, priorities, and outstanding work |
| [Implementation status](core/IMPLEMENTATION_STATUS.md) | Implemented code versus outstanding requirements |
| [ARTEX audit](docs/ARTEX_AUDIT.md) | ARTEX source and runtime investigation |
| [Strix audit](docs/STRIX_AUDIT.md) | Strix source and runtime investigation |
| [Licensing review](docs/LICENSING.md) | Upstream license considerations |

## Security and authorized use

AEGIS is intended for security work performed with explicit, documented authorization. Only assess systems that you own or are explicitly permitted to test.

Before any future assessment-execution feature is enabled, the platform must enforce:

- Verifiable ownership or authorization records and bounded engagement scope.
- DNS resolution and resolved-IP validation, including private, loopback, link-local, and metadata-service protections.
- Redirect revalidation and DNS-rebinding-resistant connection controls.
- Network-level egress restrictions enforced outside the model and outside untrusted target content.
- Least-privilege engine identities, isolated workers, resource limits, and secret separation.
- Human approval for intrusive or high-impact actions, with approval bound to the exact action, target, engagement, and time window.
- Auditable task creation, execution, cancellation, and evidence retention.
- Strict separation between AI-generated hypotheses and verified findings.

The current URL policy primitive is not a substitute for these controls. No assessment execution is exposed by the current API.

## Upstream projects and pinned revisions

AEGIS tracks these upstream source revisions for compatibility investigations:

| Engine | Upstream | Audited revision |
|---|---|---|
| ARTEX | [BaaRai/ARTEX](https://github.com/BaaRai/ARTEX) | [`80e73dab1ab3dfe7ca3b6fc9d2d9f9592e768091`](https://github.com/BaaRai/ARTEX/commit/80e73dab1ab3dfe7ca3b6fc9d2d9f9592e768091) |
| Strix | [usestrix/strix](https://github.com/usestrix/strix) | [`1435efc26a73d0fcf7f8f2e572c610980716d71d`](https://github.com/usestrix/strix/commit/1435efc26a73d0fcf7f8f2e572c610980716d71d) |

Pinned revisions are audit baselines, not a claim that every upstream feature is already integrated.

## Licensing

The upstream projects have different licenses: ARTEX is AGPL-3.0 and Strix is Apache-2.0. The appropriate license and distribution model for AEGIS require careful review. Separate processes do not automatically eliminate license obligations. See [LICENSING.md](docs/LICENSING.md). No legal advice is provided here.

## Development and contribution

Development is organized around verifiable implementation slices:

1. Read the [architecture](docs/ARCHITECTURE.md), [roadmap](docs/DEVELOPMENT_ROADMAP.md), and [implementation ledger](core/IMPLEMENTATION_STATUS.md).
2. Preserve upstream engine source and behavior; implement adapters and control-plane capabilities in AEGIS.
3. Add unit, integration, security, and compatibility tests with each feature.
4. Record exact upstream versions, test commands, CI evidence, and known limitations.
5. Update the implementation ledger and documentation whenever behavior changes.
6. Keep changes in reviewable pull requests. Do not merge or deploy without the repository owner's approval.

Bug reports and feature requests should include reproduction steps, expected behavior, actual behavior, relevant logs with secrets removed, and the affected commit or version. Do not publish vulnerabilities or sensitive customer data in public issues.

## Roadmap

The high-level delivery sequence is:

1. Complete source, dependency, compatibility, and licensing audits.
2. Finish identity, tenant isolation, authorization records, approvals, and runtime policy enforcement.
3. Implement durable task lifecycle and native ARTEX/Strix execution adapters.
4. Build planner, agent coordination, shared context, and model routing.
5. Normalize assets, findings, evidence, risk, and reporting with provenance.
6. Deliver the dashboard, deployment packaging, observability, and operational controls.
7. Pass end-to-end, engine-parity, security, resilience, and deployment acceptance tests.

Phase completion is evidence-based. A roadmap item is not complete until implementation and its required tests exist.

## Disclaimer

AEGIS AI is provided for research and development. It is not currently production-ready and must not be relied on as a security boundary or as an autonomous assessment system. Operators remain responsible for obtaining authorization, configuring isolated environments, reviewing results, and complying with applicable laws and upstream license obligations.
