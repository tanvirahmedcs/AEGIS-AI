# AEGIS Core

The `core` directory contains the Go control-plane foundation and API for AEGIS AI. It is an early-stage developer implementation, not the complete AEGIS product and not a production-ready assessment launcher.

## Implemented components

- `aegis-api`: health, readiness, and native ARTEX/Strix discovery endpoints.
- Optional PostgreSQL-backed login/logout when `AEGIS_DATABASE_URL` is configured.
- Organization-scoped project list/read/create routes with membership-role authorization and audit intent records.
- Argon2id password hashing and opaque bearer sessions; only SHA-256 token digests are persisted.
- One-time first-owner provisioning command (`aegis-admin`) protected by a deployment-provided bootstrap-token digest.
- Organization membership roles and a conservative RBAC permission matrix.
- Project and engagement domain/store foundations, plus durable authorization-scope records.\n- Durable PostgreSQL assessment-task queue primitives: idempotent enqueue, atomic worker lease claim, heartbeat, cancellation request, and lease-checked terminal transition. These primitives do not execute engine assessments.
- Numbered PostgreSQL migrations with an advisory lock and immutable checksum ledger.
- Append-only PostgreSQL audit events with per-organization hash-chain verification.
- Native engine discovery adapters: ARTEX health/version probe and Strix CLI version probe.

The authoritative feature-by-feature ledger is [IMPLEMENTATION_STATUS.md](IMPLEMENTATION_STATUS.md).

## Requirements

- Go version compatible with the `go` directive in `go.mod`.
- PostgreSQL 16 for database-backed features and integration tests.
- ARTEX and Strix installed and reachable only if you want to exercise engine discovery. Discovery can report unavailable engines without preventing the API from starting.

## Local development

```bash
cd core
go mod download
go test -race ./...
go vet ./...
go build ./...
go run ./cmd/aegis-api
```

The API listens on `127.0.0.1:8080` by default. Without `AEGIS_DATABASE_URL`, only health/readiness and engine-discovery routes are available. With PostgreSQL configured, startup applies numbered migrations before enabling database-backed identity and project routes.

## API configuration

| Variable | Purpose | Default |
|---|---|---|
| `AEGIS_LISTEN_ADDR` | HTTP bind address | `127.0.0.1:8080` |
| `AEGIS_DATABASE_URL` | PostgreSQL connection URL | Unset; DB-backed features disabled |
| `AEGIS_ARTEX_URL` | ARTEX API base URL | `http://127.0.0.1:8787` |
| `AEGIS_STRIX_BIN` | Strix executable path/name | `strix` |

Do not place secrets in source control, shell history, issue comments, or logs. Use protected environment injection or a secret manager.

## First-owner provisioning

Generate a high-entropy one-time bootstrap token outside the application. Store only its SHA-256 digest in the deployment secret manager and supply the plaintext token only to the provisioning invocation.

```bash
export AEGIS_DATABASE_URL='postgres://...'
export AEGIS_BOOTSTRAP_TOKEN_SHA256='<64-character SHA-256 hex digest>'
export AEGIS_BOOTSTRAP_TOKEN='<high-entropy one-time token>'
export AEGIS_BOOTSTRAP_EMAIL='admin@example.com'
export AEGIS_BOOTSTRAP_PASSWORD='<unique password of at least 12 bytes>'
export AEGIS_BOOTSTRAP_ORG_NAME='Example Organization'
export AEGIS_BOOTSTRAP_ORG_SLUG='example-organization'
go run ./cmd/aegis-admin
```

The command provisions one owner, organization, and active membership transactionally. A database marker prevents reuse after successful bootstrap. Remove the plaintext token from the environment and secret injection immediately after use. Never commit any bootstrap value.

After provisioning, the API exposes:

- `POST /v1/auth/login` — JSON email/password; returns a bearer token and expiry.
- `POST /v1/auth/logout` — revokes the authenticated bearer session.
- `GET /v1/orgs/{orgID}/projects` — lists projects for an active organization member.
- `GET /v1/orgs/{orgID}/projects/{projectID}` — reads an organization-scoped project.
- `POST /v1/orgs/{orgID}/projects` — creates a project subject to RBAC and audit recording.

Consult the API handlers and tests for exact request and response schemas. This is not yet a complete identity or organization-management system.

## Native engine discovery

The API registers both discovery adapters during startup:

- `AEGIS_ARTEX_URL`: the ARTEX adapter calls native `GET /api/health`, checks the service identity, and reads its version.
- `AEGIS_STRIX_BIN`: the Strix adapter invokes `strix --version` directly (without a shell), with a bounded timeout, and validates the returned version.

Use `GET /v1/engines` to inspect engine availability and version. A healthy probe confirms only that the discovery check succeeded. It does **not** confirm assessment readiness, target authorization, policy compliance, or permission to execute tools.

## Authorization and security boundary

The current URL policy primitive checks HTTP(S) scheme, hostname, and effective port against explicit include/exclude scope. It does not itself enforce DNS resolution, resolved IP restrictions, redirect revalidation, DNS-rebinding protection, or network egress. These controls must be implemented and enforced at the worker/network boundary before any assessment dispatch is introduced.

Production exposure also requires further work, including MFA/SSO, password recovery, distributed login rate limiting, session/device management, complete resource-level authorization, approval lifecycle, TLS/private-network deployment, secrets management, monitoring, and operational recovery.

## Current non-goals

The current core does not dispatch assessments, orchestrate agents, route LLM requests, normalize findings, or provide a dashboard. The durable task queue is not connected to an execution worker. ARTEX and Strix remain independent native engines; the current adapters are discovery-only. Do not expose this API to untrusted networks or use it to run live assessments.

## Related documentation

- [Root project overview](../README.md)
- [Documentation index](../docs/README.md)
- [Architecture](../docs/ARCHITECTURE.md)
- [Integration plan](../docs/INTEGRATION_PLAN.md)
- [Implementation status](IMPLEMENTATION_STATUS.md)
- [Licensing review](../docs/LICENSING.md)
