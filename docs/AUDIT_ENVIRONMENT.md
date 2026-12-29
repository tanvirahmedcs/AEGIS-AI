# Reproducible Upstream Audit Environment

**Purpose:** disposable environment for verifying the exact ARTEX and Strix pins. This document is a preparation specification; it does not claim the environment has been provisioned.

## Host

- Ubuntu 24.04 LTS, immutable VM image or ephemeral CI runner.
- x86_64 architecture initially; capture architecture and image digest.
- Docker Engine + BuildKit + Compose plugin.
- Git and checksum utilities.
- Go 1.26.12 matching ARTEX go.mod; also record CI's observed Go 1.27.5 govulncheck toolchain separately.
- Python 3.12 and 3.14; uv version pinned.
- Node.js 24 and npm.
- PostgreSQL matching upstream CI requirements; Redis only where source/CI actually requires it.
- Syft, Trivy and Grype pinned to explicit releases; record vulnerability database timestamps.

## Isolation and credentials

- One disposable VM per audit cycle; no production credentials.
- Separate ARTEX and Strix checkouts, Docker networks, databases and volumes.
- No host Docker socket mounted inside engine/scan containers.
- Default-deny egress; allow only required source/package registries and explicitly approved test endpoints.
- No real external target scans; use unit fixtures and loopback test services.
- Store logs, SBOMs, image digests and test artifacts as immutable audit artifacts.

## Pinned inputs

- ARTEX: `BaaRai/ARTEX@80e73dab1ab3dfe7ca3b6fc9d2d9f9592e768091`.
- Strix: `usestrix/strix@1435efc26a73d0fcf7f8f2e572c610980716d71d`.

## Execution plan

1. Record OS/tool versions and verify commit SHA after checkout.
2. ARTEX: follow pinned `.github/workflows/ci.yml`; provision PostgreSQL and `ARTEX_PG_DSN`; run Go formatting, `go mod tidy -diff`, `go mod verify`, `go build ./...`, cross-compilation, `go vet ./...`, and the full sharded `go test -race` matrix. Run shell/web/Helm jobs only as their workflow requires. Preserve any upstream skips as explicit results.
3. Strix: `uv lock --check`, frozen uv sync, Ruff, mypy, Bandit, pytest under Python 3.12 and 3.14, Go TUI format/vet/build/race tests, viewer `npm ci`/build with Node 24, wheel build/install checks, binary packaging checks.
4. Build Strix Docker image from pinned Dockerfile. Record build args, base image digest, package-manager database state, image digest, all installed package versions and security binary `--version` outputs.
5. Generate SPDX and CycloneDX SBOMs for ARTEX Go build/source, Strix Python lock/wheel, and Strix container image where tools support the artifact. Run Trivy/Grype against exact artifacts; record scanner versions, database timestamps, findings, exceptions and exit codes.
6. Attach raw logs, machine-readable test summaries, SBOMs and scan results. Update audit and feature matrix; never edit upstream source solely to satisfy tests.

## Current readiness

The current assistant execution runner is Debian 13 with Go 1.23.2, Python 3.13.5, Node 22.16.0, no Docker/Podman, no Syft/Trivy/Grype, no PostgreSQL/Redis server and no outbound DNS to GitHub. Therefore this environment specification has not been executed here. Upstream GitHub Actions results are documented separately and are not local reproducibility evidence.
