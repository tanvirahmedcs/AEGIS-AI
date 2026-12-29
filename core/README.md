# AEGIS authorization policy prototype

This Go module contains the first executable AEGIS policy component. It validates a supplied authorization record and makes a fail-closed decision about an HTTP(S) URL's scheme, hostname, and effective port:

```sh
cd core
go test ./...
go run ./cmd/aegis-policy validate --authorization authorization.json
go run ./cmd/aegis-policy check \
  --authorization authorization.json \
  --target https://app.example.test \
  --at 2026-06-01T12:00:00Z
```

The module's formatting, race tests, vet, and build run in [core-go CI](../.github/workflows/core-go.yml).

Authorization files are JSON objects with non-empty organization, project, assessment, approver, and evidence-reference fields; a validity interval; and explicit targets, schemes, and port ranges. Targets are exact ASCII hostnames (including their subdomains), IP addresses, or CIDRs. A matching exclusion overrides every allow rule.

This component does **not** authenticate the named approver, store or sign authorization evidence, enforce URL paths, resolve DNS, check resolved addresses, launch tools, or replace native ARTEX/Strix controls. A future worker must independently constrain DNS resolution and network egress, including rebinding and redirects. Do not expose this local CLI as a network API or treat a successful check as permission to run an assessment.


## API and adapter registry foundation

The `aegis-api` executable provides:
- `GET /healthz` process liveness.
- `GET /readyz` control-plane readiness.
- `GET /v1/engines` read-only discovery of registered native engine adapters.

The registry isolates ARTEX and Strix health failures and rejects adapter identity mismatches. No ARTEX or Strix adapter is registered in this milestone, so the endpoint returns an empty list. This is intentional: it does not invent engine availability or expose assessment dispatch before authentication, durable authorization records, approval enforcement, tenant isolation, and egress controls exist.

Run locally:

```sh
cd core
go test -race ./...
go vet ./...
go run ./cmd/aegis-api
curl http://127.0.0.1:8080/healthz
curl http://127.0.0.1:8080/v1/engines
```

This is an executable foundation, not a complete AEGIS deployment. PostgreSQL persistence, user/session authentication, RBAC, organization/project/engagement APIs, audit storage, LLM provider routing, planner/agent runtime, engine adapters, worker queue, dashboard, and end-to-end engine parity are not implemented yet. Do not expose it publicly or use it to run security assessments.
