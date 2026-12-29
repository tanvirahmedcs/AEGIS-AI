# AEGIS implementation status

This file is the implementation ledger for the executable product. It must be updated when a capability changes state.

## Implemented in this branch

- [x] Go module and standalone API executable.
- [x] Typed ARTEX/Strix engine adapter boundary.
- [x] Concurrent engine registry, deterministic discovery, identity validation, and per-engine health failure isolation.
- [x] Read-only health, readiness, and engine-discovery HTTP endpoints.
- [x] HTTP response security headers, bounded server timeouts, and graceful shutdown.
- [x] Explicit authorization record and HTTP(S) target/scheme/port scope evaluator in `policy`.
- [x] PostgreSQL connection abstraction and durable append-only audit event store.
- [x] Per-organization serialized SHA-256 audit hash chain and verification routine.
- [x] PostgreSQL trigger rejecting audit event update/delete.
- [x] Unit tests and PostgreSQL integration test for audit append, chain verification, and immutability.
- [x] CI workflow with PostgreSQL service, Go formatting, module verification, race tests, vet and build.

## Not implemented; required for production

- [ ] User identity, password/SSO login, session lifecycle, MFA, recovery, rate limiting and secure cookie/Bearer policies.
- [ ] Organizations, projects, memberships, RBAC/ABAC and tenant isolation.
- [ ] Durable authorization CRUD, approval workflow, action-bound approval tokens, revocation and audit integration.
- [ ] API persistence for core domain objects, migrations/versioning and backup/restore.
- [ ] Durable task queue, idempotency, retry policy, worker leases, cancellation and recovery.
- [ ] ARTEX adapter at `80e73dab1ab3dfe7ca3b6fc9d2d9f9592e768091` with native workflow parity.
- [ ] Strix adapter at `1435efc26a73d0fcf7f8f2e572c610980716d71d` with native workflow parity.
- [ ] Engine authentication, mTLS, sandboxing, per-engagement credentials, target and resolved-IP egress enforcement.
- [ ] Provider abstraction, capability-aware LLM routing, fallback, budgets, prompt-injection boundaries and secrets management.
- [ ] Planner, task DAG, agent registry, delegation, shared memory, tool permissions and human approval gates.
- [ ] Canonical assets, findings, evidence, reports, provenance, risk history and cross-engine correlation.
- [ ] Functional web dashboard and API-backed administration.
- [ ] Notifications, CI/CD, issue tracking and external integrations.
- [ ] End-to-end, parity, security, performance, resilience and deployment acceptance suite.
- [ ] Production deployment manifests, observability, retention, disaster recovery and operations runbooks.

## Current safety boundary

The API does not dispatch assessments. The engine registry is empty unless adapters are explicitly registered by a future runtime. Do not expose the current API to untrusted networks or use it for live assessments. A URL scope check alone is not sufficient authorization: workers must enforce resolved IP, redirect, DNS rebinding, network egress, action and approval constraints at execution time.

## Verification

A successful GitHub Actions run for the initial foundation commit verified gofmt, `go test -race ./...`, `go vet ./...` and `go build ./...`. Later commits added the PostgreSQL audit store and integration test; their workflow run must pass before these additions are marked validated. No complete ARTEX/Strix integration or product acceptance claim is made.
