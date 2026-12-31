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
- [x] Numbered PostgreSQL migration runner with advisory startup lock, atomic migration ledger and checksum drift detection.
- [x] API password login and bearer-authenticated session logout routes, enabled only with configured PostgreSQL.
- [x] One-time bootstrap CLI that verifies a SHA-256 bootstrap token digest and transactionally provisions the first organization owner.
- [x] Authenticated organization-scoped project list, read and create API routes with membership RBAC and audited create intent.
- [x] Native ARTEX health adapter using its documented GET /api/health endpoint and service identity/version validation.
- [x] Native Strix CLI adapter using its documented strix --version probe without shell invocation.
- [x] API startup registers both native adapters with configurable ARTEX URL and Strix executable path; engine discovery reports independent health.\n- [x] Durable PostgreSQL assessment-task schema with organization/project/engagement/authorization foreign keys, idempotency, bounded retry count, worker leases, cancellation requests, and terminal state constraints.\n- [x] Task repository operations for enqueue, organization-scoped read, atomic `SKIP LOCKED` claim, lease heartbeat, lease-owner-checked completion, and cancellation requests.\n- [x] PostgreSQL integration test covering task enqueue, idempotency, claim, heartbeat, lease-owner enforcement, and successful completion.

## Not implemented; required for production

- [ ] Production identity completion: MFA, SSO/OIDC, password reset, email verification, account lockout, distributed login rate limiting, secure cookie/CSRF policy, session/device management and API-level brute-force controls. Password/session primitives, bearer middleware, login/logout routes and one-time initial owner provisioning are implemented; membership lifecycle and resource authorization are not yet wired to business API routes.
- [ ] Membership invitations/lifecycle, complete resource-level RBAC/ABAC enforcement across all resources, engagement/authorization APIs, broader tenant-isolation integration tests, authorization approver verification and network-level DNS/IP/redirect/egress enforcement (still blocks assessment API exposure).
- [ ] Durable authorization approval workflow, approver identity verification, action-bound approval tokens, revocation and audit integration.
- [ ] API persistence for core domain objects, migrations/versioning and backup/restore.
- [ ] Worker process, execution dispatch, retry scheduling/backoff, dead-letter visibility, lease-expiry recovery tests, and end-to-end cancellation. The durable queue schema and repository primitives are implemented; no task is executed by an engine yet.
- [ ] ARTEX assessment execution adapter at `80e73dab1ab3dfe7ca3b6fc9d2d9f9592e768091` with native workflow parity; current adapter only performs health discovery.
- [ ] Strix assessment execution adapter at `1435efc26a73d0fcf7f8f2e572c610980716d71d` with native workflow parity; current adapter only performs CLI version discovery.
- [ ] Engine authentication, mTLS, sandboxing, per-engagement credentials, target and resolved-IP egress enforcement.
- [ ] Provider abstraction, capability-aware LLM routing, fallback, budgets, prompt-injection boundaries and secrets management.
- [ ] Planner, task DAG, agent registry, delegation, shared memory, tool permissions and human approval gates.
- [ ] Canonical assets, findings, evidence, reports, provenance, risk history and cross-engine correlation.
- [ ] Functional web dashboard and API-backed administration.
- [ ] Notifications, CI/CD, issue tracking and external integrations.
- [ ] End-to-end, parity, security, performance, resilience and deployment acceptance suite.
- [ ] Production deployment manifests, observability, retention, disaster recovery and operations runbooks.

## Current safety boundary

The API does not dispatch assessments. The durable task queue is a persistence/coordination primitive only; it does not execute tasks or imply that an assessment is authorized. The engine registry registers native ARTEX and Strix discovery adapters, but these adapters do not launch or control assessments. Do not expose the current API to untrusted networks or use it for live assessments. A URL scope check alone is not sufficient authorization: workers must enforce resolved IP, redirect, DNS rebinding, network egress, action and approval constraints at execution time.

## Verification

The merged control-plane foundation passed its initial CI. The identity/tenant branch passed the isolated format-and-test workflow on 2026-12-29: Go formatting, `go test -race ./...` with PostgreSQL 16 (including the migration runner and audit integration test), `go vet ./...`, and `go build ./...`. The run formatted all Go sources and committed the result as `60392d7fb15d0cd9564eed40ff3de50b272ababb`. Project API integration is present, but broader resource isolation and assessment dispatch are not complete. These repositories are not yet wired into API resource handlers. No complete ARTEX/Strix integration or product acceptance claim is made. The native discovery adapters added in this branch are a health/version boundary only, not assessment execution. The task queue and its PostgreSQL integration test are newly added in the current branch; CI verification is pending.
