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
- [x] Argon2id password hash/verify primitives and opaque 256-bit bearer session service.
- [x] PostgreSQL user/session store with hashed token persistence, expiry checks and revocation.
- [x] Bearer authentication middleware and authenticated-user request context.
- [x] Organization, membership and conservative owner/admin/operator/viewer permission model.
- [x] PostgreSQL membership lookup and organization/membership schema migration.
- [x] Unit tests for role permissions and cross-tenant/inactive membership denial.
- [x] Identity/session migration and unit tests for password, login, logout and middleware.

## Not implemented; required for production

- [ ] Production identity completion: MFA, SSO/OIDC, password reset, email verification, account lockout, distributed login rate limiting, user provisioning/admin bootstrap, secure cookie/CSRF policy and session/device management. Password/session primitives and bearer middleware are implemented, but not yet wired to API routes.
- [ ] Membership invitations/lifecycle, resource-level RBAC/ABAC enforcement, API wiring, broader tenant-isolation integration tests, authorization approver verification and network-level DNS/IP/redirect/egress enforcement (still blocks business API exposure).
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

A successful GitHub Actions run for the merged foundation verified gofmt, `go test -race ./...`, `go vet ./...` and `go build ./...`, including PostgreSQL audit integration. Identity/session, initial organization-role, project/engagement and durable authorization-scope foundations have been committed on `feat/aegis-identity-foundation`; CI validation is pending. These repositories are not yet wired into API resource handlers. No complete ARTEX/Strix integration or product acceptance claim is made.
