# Identity and session foundation

Provides Argon2id password hashing, opaque random bearer sessions, SHA-256 token digests at rest, expiry/revocation checks, PostgreSQL persistence, and middleware that injects the authenticated user into request context.

There is deliberately no public registration endpoint. Provisioning is not yet implemented; users must not be inserted directly into production without an authenticated administrative workflow.

## Remaining security gates

This is not a complete production identity system. MFA, SSO/OIDC, password reset, email verification, account lockout, distributed login rate limiting, tenant memberships, RBAC/ABAC, session/device management, CSRF protections for cookie sessions, and administrative provisioning remain unimplemented. Middleware must only be served over TLS. Do not expose business endpoints until tenant authorization is enforced at every resource boundary.

Argon2id parameters: 64 MiB, three iterations, two lanes. Session tokens contain 256 bits of random entropy; only SHA-256 digests are persisted. Session TTL is bounded to 30 days.
