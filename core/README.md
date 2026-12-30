# AEGIS core

This Go module contains the first executable AEGIS control-plane foundations. It is not yet the complete product and does not dispatch assessments.

## Current executable components

- `aegis-api`: health/readiness and native-engine discovery endpoints.
- `aegis-api` optional PostgreSQL-backed login/logout endpoints when `AEGIS_DATABASE_URL` is configured.
- Authenticated organization-scoped project list/read/create routes protected by the membership role matrix and audit intent records.
- Argon2id password hashing and opaque bearer sessions; only SHA-256 token digests are stored.
- One-time owner bootstrap command (`aegis-admin`) protected by a deployment-provided token digest.
- Organization membership roles and a conservative RBAC permission matrix.
- Organization-scoped project/engagement repositories and durable authorization-scope records.
- Versioned SQL migrations with an advisory lock and immutable checksums.
- Append-only PostgreSQL audit events with a per-organization hash chain.

## Local development

```sh
cd core
go test -race ./...
go vet ./...
go build ./...
go run ./cmd/aegis-api
```

Without `AEGIS_DATABASE_URL`, the API runs only the read-only foundation routes and explicitly disables authentication routes. With PostgreSQL configured, startup applies numbered migrations before enabling login/logout.

## First-owner provisioning

Generate a high-entropy bootstrap token outside the process, store its SHA-256 digest in your deployment secret manager, and provide the plaintext token only to the one-time admin invocation. Never commit either value.

```sh
export AEGIS_DATABASE_URL='postgres://...'
export AEGIS_BOOTSTRAP_TOKEN_SHA256='<64-character SHA-256 hex digest>'
export AEGIS_BOOTSTRAP_TOKEN='<high-entropy one-time token>'
export AEGIS_BOOTSTRAP_EMAIL='admin@example.com'
export AEGIS_BOOTSTRAP_PASSWORD='<unique password of at least 12 bytes>'
export AEGIS_BOOTSTRAP_ORG_NAME='Example Organization'
export AEGIS_BOOTSTRAP_ORG_SLUG='example-organization'
go run ./cmd/aegis-admin
```

The command provisions one owner, organization, and active membership in a single transaction. The database records that the one-time bootstrap was consumed; subsequent invocations fail. Remove the plaintext bootstrap token from the environment/secret injection after use. The API then supports:

- `POST /v1/auth/login` with JSON `email` and `password`; returns a bearer access token and expiry.
- `POST /v1/auth/logout` with `Authorization: Bearer <token>`; revokes the session.
- `GET /v1/orgs/{orgID}/projects`, `GET /v1/orgs/{orgID}/projects/{projectID}`, and `POST /v1/orgs/{orgID}/projects` for active organization members with the required role.

Terminate TLS at a trusted reverse proxy or serve the API only on a protected private network. Login rate limiting, MFA, OIDC/SSO, password recovery, session/device administration, and complete account lifecycle controls remain required before production exposure.

## Authorization boundary

The authorization policy validates HTTP(S) URL scheme, hostname, and effective port against explicit include/exclude scope. It does not resolve DNS, validate resolved IPs, re-check redirects, prevent DNS rebinding, or enforce network egress. Those checks must be enforced in the actual worker boundary. An authorization record must not be treated as permission to launch a tool until approver identity, evidence, engagement, approval, and network enforcement are verified.

## Engine integration status

ARTEX and Strix remain separate native engines. The registry is designed to host adapters without flattening either engine's native tools, skills, workflows, or runtime. No complete ARTEX/Strix adapter, engagement API, or assessment-dispatch path is implemented yet. The empty engine registry is intentional; it does not invent engine availability.

The module is not production-ready. The implementation ledger in [IMPLEMENTATION_STATUS.md](IMPLEMENTATION_STATUS.md) lists implemented components and remaining gates.

## Native engine discovery

The API registers native engine discovery adapters at startup:

- `AEGIS_ARTEX_URL` — ARTEX HTTP base URL; defaults to `http://127.0.0.1:8787`. The adapter probes ARTEX's native `GET /api/health` endpoint and validates its service identity and version.
- `AEGIS_STRIX_BIN` — Strix CLI executable; defaults to `strix`. The adapter runs `strix --version` directly with a three-second timeout and no shell.

Use `GET /v1/engines` to inspect each engine's independent health and native version. These probes do not launch scans. The native execution adapters, scope enforcement and approval gates remain separate implementation milestones; do not interpret a healthy discovery response as permission or readiness to run an assessment.
