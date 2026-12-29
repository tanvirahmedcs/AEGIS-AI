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
