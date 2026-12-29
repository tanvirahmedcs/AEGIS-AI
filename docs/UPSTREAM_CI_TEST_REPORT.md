# Upstream CI Test Report — exact pinned revisions

**Collected:** 2026-12-29  
**Evidence source:** GitHub Actions run/job summaries and selected raw job logs.  
**Important:** These are upstream-hosted executions. They are not local runs in the AEGIS audit runner.

## ARTEX

- Repository: `BaaRai/ARTEX`
- Commit checked out by runner: `80e73dab1ab3dfe7ca3b6fc9d2d9f9592e768091` (raw log confirms exact SHA).
- Workflow: [CI run #7194](https://github.com/BaaRai/ARTEX/actions/runs/52473663424)
- Event/branch: push / main.
- Run time: 2026-12-29 07:32:41Z to 07:35:00Z.
- Runner: GitHub-hosted Ubuntu 26.04.1 LTS, image `ubuntu-26.04` version `20261214.36.1`.

### Job results

| Job | Result | Detail |
|---|---|---|
| changes | Passed | Path-filter evaluation succeeded. |
| shell | Passed | ShellCheck and listed shell tests passed, including verify, backup env, rotate secrets, reset password, changelog, start, build packaging, Docker socket, runner token, backup publication and bot tests. |
| web | Passed | Extension tests, npm ci, Biome, TypeScript, node test runner and static web build passed. |
| govulncheck | Passed | Ran against `./...`; output: **No vulnerabilities found.** |
| go-test | Skipped | Not selected by push path filter. |
| go-stable | Skipped | Not selected by event/condition. |
| go-checks | Skipped | Not selected by push path filter. |
| go | Skipped | Not selected by push path filter. |
| helm | Skipped | Not selected by push path filter. |
| jepa | Skipped | Not selected by push path filter. |

The pinned workflow's `changes` job uses paths filters; Go checks require Go-related changes, workflow_dispatch or fallback conditions. This push did not select the Go jobs. Therefore **ARTEX Go tests, full build, vet and cross-compilation are not verified by this run**.

### Security scan detail

The govulncheck log confirms:
- Checkout SHA exactly matches the pinned commit.
- The action received both `go-version: stable` and `go-version-file: go.mod`; it warned that `go-version` takes precedence.
- Resolved Go version: **1.27.5**.
- Command: `govulncheck -C "$WORK_DIR" -format "$OUTPUT_FORMAT" "$GO_PACKAGE"`, with `WORK_DIR=.`, `OUTPUT_FORMAT=text`, `GO_PACKAGE=./...`.
- Output: `No vulnerabilities found.`

This is a positive govulncheck result for the code paths analyzed at that time. It is not a complete dependency license scan, SBOM, container scan or proof of absence of all vulnerabilities.

## Strix

- Repository: `usestrix/strix`
- Commit checked out by runner: `1435efc26a73d0fcf7f8f2e572c610980716d71d` (raw log confirms exact SHA).
- CI workflow: [run #1302](https://github.com/usestrix/strix/actions/runs/51636809258).
- Binary workflow: [run #189](https://github.com/usestrix/strix/actions/runs/51636809054).
- Event/branch: push / main.
- Run time: 2026-12-24 17:42:42Z onward.
- Runner: GitHub-hosted Ubuntu 26.04.1 LTS, image `ubuntu-26.04` version `20261214.36.1`.

### CI run #1302 job results

| Job | Result | Commands/checks |
|---|---|---|
| lint | Passed | `uv lock --check`, frozen Ruff check/format, mypy and Bandit. |
| pytest (3.12) | Passed | `uv run --frozen pytest -q`; CPython 3.12.16; 3,077 passed, 3 xfailed, 121 warnings; 300.38 seconds. |
| pytest (3.14) | Passed | `uv run --frozen pytest -q`; CPython 3.14.11; 3,077 passed, 3 xfailed, 121 warnings; 322.54 seconds. |
| tui | Passed | gofmt check, `go vet ./...`, `CGO_ENABLED=0 go build -trimpath -o /dev/null ./cmd/strix-tui`, `go test -race ./...`. |
| viewer | Passed | `npm ci --no-audit --no-fund`, `npm run build`, committed static bundle consistency check. |
| wheel | Passed | `uv build --wheel`, sidecar/viewer inclusion checks, clean-environment install/CLI checks and Vertex AI/Bedrock dependency installation checks. |

Pytest warnings include Pydantic TypedDict `ReadOnly` warnings and LiteLLM/Pydantic deprecated instance-attribute access warnings. Three xfailed tests are recorded as expected failures; the logs do not report test-runner skips in those pytest jobs.

### Binary run #189

| Job | Result | Commands/checks |
|---|---|---|
| binary | Passed | `make tui-build`, `uv run --frozen pyinstaller strix.spec --noconfirm`, `dist/strix --version`, TUI sidecar bundle and provider dependency checks. |

### What these Strix results do not verify

- Strix Docker image build and runtime package resolution.
- Exact installed versions of all Docker security binaries.
- Container SBOM, image vulnerability scan or complete package license scan.
- Per-skill operational behavior and all external integrations.
- AEGIS adapter behavior or cross-engine parity.

## Local AEGIS audit runner

Local probe (Debian 13) found Git but no outbound DNS to GitHub; no Docker/Podman; Go 1.23.2; Python 3.13.5; Node 22.16.0; uv 0.10.0; no Syft, Trivy, Grype, PostgreSQL or Redis server. An actual `git clone` attempt failed with `Could not resolve host: github.com`.

No local upstream test/build was run. The CI evidence above is actual upstream-hosted execution; it must not be described as local reproducibility.


## ARTEX Go job selection and exact required commands

The pinned CI source confirms the Go jobs were skipped because run #7194 was a docs/shell/web-focused push that did not satisfy the Go path filter. A manual `workflow_dispatch` is the supported way to run all areas, including Go, without changing source paths.

Pinned Go checks require Go 1.26.12 from `go.mod`, PostgreSQL on localhost:5432, and:
`ARTEX_PG_DSN=postgres://artex:testpass@localhost:5432/artextest?sslmode=disable`.
The workflow starts PostgreSQL, creates/updates `artex` as SUPERUSER with password `testpass`, and creates `artextest`.

Commands in the pinned Go checks job:
```bash
gofmt -l $(git ls-files '*.go')
go mod tidy -diff
go mod verify
go build ./...
GOOS=darwin GOARCH=arm64 go build ./...
GOOS=darwin GOARCH=amd64 go build ./...
GOOS=windows GOARCH=amd64 go build ./...
go vet ./...
go test ./traffic/hookvm
```
It also creates `artextest_sqlscripts` with `SQL_DSN=postgres://artex:testpass@localhost:5432/artextest_sqlscripts?sslmode=disable`, runs `go run ./.github/scripts/setup-index-db.go`, applies/rolls back the task-query index SQL and validates asset-IP index behavior.

The separate four-shard race test runs `go test -race` across server-a/server-b/traffic-db/other; it verifies complete/disjoint server test partitioning, uses `-gcflags='modernc.org/sqlite/lib=-d=checkptr=0'`, timeout 20m, and executes root-only permission/migration regressions on server-a. Full shard script is in the pinned workflow.

The stable Go job is advisory and `continue-on-error: true`; it uses latest stable Go and runs `go build ./...`, `go vet ./...`, `go test -p 2 ./...`. It is not the pinned required check.

No commands above were executed locally in this audit. Source inspection is not local reproduction.


The AEGIS end-to-end acceptance suite remains a specification only: [INTEGRATION_ACCEPTANCE_TESTS.md](INTEGRATION_ACCEPTANCE_TESTS.md). No integration tests were executed.


## AEGIS-controlled isolated audit workflow — first execution

The repository now contains `.github/workflows/phase0-engine-audit.yml`. It provisions ephemeral `ubuntu-24.04` GitHub-hosted runners, checks out the exact upstream SHAs with credentials disabled, and defines ARTEX Go/PostgreSQL checks, Strix Python/TUI/viewer/wheel checks, and Strix Docker/SBOM/scanner steps. It uses no deployment secrets.

### Run #1

- Run: [AEGIS workflow run #1](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52500825945)
- AEGIS workflow commit: `11a4f73ddee739671bb1ec8afe27372a87c52d1a`
- Runner: GitHub-hosted Ubuntu 24.04.
- ARTEX checkout: exact pin `80e73dab1ab3dfe7ca3b6fc9d2d9f9592e768091`.
- ARTEX PostgreSQL setup and all Go check commands completed successfully: `gofmt`, `go mod tidy -diff`, `go mod verify`, native build, Darwin arm64/amd64 and Windows amd64 cross-builds, `go vet`, SQL index setup/apply/rollback/invalid-definition tests and `go test ./traffic/hookvm`.
- ARTEX full `go test -race -p 2 -gcflags='modernc.org/sqlite/lib=-d=checkptr=0' -timeout 20m ./...` was still running at the last status poll. No result is claimed until the job completes.
- Strix Python job failed before tests because the initial workflow invoked its upstream composite setup action from the AEGIS root, where no `pyproject.toml` exists. This is an AEGIS workflow working-directory error, not a Strix test failure.
- Strix image job failed before image build because the initial workflow passed the AEGIS root as Docker context; `containers/docker-entrypoint.sh` was therefore absent. This is an AEGIS workflow context error, not an upstream Dockerfile failure.
- No SBOM or vulnerability scan was generated in run #1.

### Corrective workflow revision

The workflow was corrected to run Python/uv setup and `uv sync --frozen` from the Strix checkout directory and to use the Strix checkout as the Docker build context. The corrected workflow is committed as `bf8706ed392f587f07f2a9401ce991501129d240`; its push-triggered run is queued behind run #1. The run result must be added here after completion. Do not count run #1's Strix job failures as upstream compatibility failures.


## Current corrected workflow definition

The latest workflow revision (commit `a03cc70917efd0db24de6b56d156f8855fabb998`) includes:
- ARTEX native/module/cross-build/vet/SQL/hookvm checks.
- ARTEX four upstream-equivalent race shards (`server-a`, `server-b`, `traffic-db`, `other`) with server test partition completeness/disjointness checks and root-only permission/migration regression tests.
- ARTEX source CycloneDX/SPDX SBOM and Trivy filesystem scan.
- Strix Python 3.12 lint/tests, TUI race/build, Node 24 viewer build and wheel smoke test.
- Strix Python 3.14 pytest reproduction.
- Strix original Docker image build using the Strix checkout as Docker context, complete dpkg package inventory, tool-version probes, source/image SBOMs and Trivy source/image scans.

The latest push-triggered run is queued behind the first ARTEX all-package race job. Its results are pending. The queued run is not evidence of a pass.


## ARTEX isolated Go verification — completed

[AEGIS run #1](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52500825945), job `ARTEX pinned Go build, static and integration tests` (`162422010311`) completed with **success** at the exact ARTEX pin.

### Runner and services

- OS: GitHub-hosted Ubuntu 24.04.
- Go: `go1.26.12 linux/amd64` (from the pinned `go.mod`).
- PostgreSQL: `16.16 (Debian 16.16-1.pgdg13+1)`, x86_64.
- Test role: `artex` with SUPERUSER and test password; database `artextest`; SQL script database `artextest_sqlscripts`.
- Checkout verified: `80e73dab1ab3dfe7ca3b6fc9d2d9f9592e768091`.

### Completed checks

All passed:
- `gofmt` cleanliness.
- `go mod tidy -diff`.
- `go mod verify`.
- `go build ./...`.
- Darwin arm64, Darwin amd64 and Windows amd64 cross-builds.
- `go vet ./...`.
- SQL index database setup, apply, rollback, idempotence and unexpected-definition rejection.
- `go test ./traffic/hookvm`.
- Full all-package race suite: `go test -race -p 2 -gcflags='modernc.org/sqlite/lib=-d=checkptr=0' -timeout 20m ./...`.

The race suite produced 52 successful package result lines (51 distinct package paths because `traffic/hookvm` was tested once directly and again in `./...`). Four packages were reported as `[no test files]`: `cmd/artex-android-surface`, `cmd/artex-archive-check`, `internal/testnet`, and `server/perm`. No `FAIL` or race-detector failure was present in the job log. The server package race tests completed in 528.037 seconds.

The PostgreSQL log contained repeated lock-timeout messages for a row-locking query and an intentional `browser MCP row is read-only` trigger rejection. The test job nevertheless completed successfully; these log messages are recorded, not reclassified as failures.

**Important limitation:** this first successful all-package race run did not execute the workflow's separate root-only permission/migration regressions. The four-shard upstream-equivalent matrix now includes those tests in `server-a`; its result is pending.


## Parallel exact-pin verification runs

- [Parallel run #1](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52503969387) started four ARTEX race shards and Strix Python 3.12/3.14 + TUI/viewer/wheel checks. The ARTEX shard jobs and Strix test jobs were still running at the last poll. The image job failed before Docker build because the Dockerfile path was resolved relative to the workspace while the context was the Strix subdirectory (`lstat containers: no such file or directory`). No image/SBOM was produced by that job.
- The image path was corrected to `-f strix-src/containers/Dockerfile` with build context `strix-src`.
- [Parallel run #2](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52504086132) uses the corrected path. Its ARTEX race shards, Strix Python tests and Docker image build were running at the last poll. Do not claim their results until jobs finish.
- A separate ARTEX source SBOM job has since been added to the parallel workflow; its next push-triggered run is pending.


## Strix local Python 3.14 first result — one failure

In [parallel run #1](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52503969387), the isolated Python job resolved CPython **3.14.10** (not 3.14.11 used by the previously recorded upstream CI run). It reported **3,076 passed, 1 failed, 3 xfailed, 121 warnings** in 295.07 seconds. The single failure was:

`tests/test_agent_processes.py::test_reap_stops_the_processes_of_that_agent_only - assert 2 == 3`.

This appears to be a process-reaping/concurrency-sensitive assertion, but it is not yet classified as a flaky test without a controlled rerun. The pinned upstream CI run on Python 3.14.11 passed 3,077 tests. The AEGIS workflow has now pinned Python to 3.12.16 and 3.14.11 to match the upstream CI environment and will rerun the suite. Do not treat this first local Python 3.14 result as a pass or as a confirmed upstream regression.


## Strix Python 3.14 discrepancy resolved by rerun

The second isolated execution at the same Strix pin and the same CPython **3.14.10** resolved the prior one-test discrepancy: [parallel run #2](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52504086132), job `162433128442`, completed successfully with **3,077 passed, 3 xfailed, 121 warnings in 325.46 seconds**. This supports classifying the first `test_reap_stops_the_processes_of_that_agent_only` failure as intermittent in this environment, not a confirmed code regression. The initial failure remains in the record. The newer workflow also pins the upstream CI patch versions (3.12.16/3.14.11) for an additional parity run.


## Parallel run #2 — exact-pin execution matrix completed successfully

[AEGIS parallel run #2](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52504086132) completed all seven jobs successfully at the exact upstream pins.

### ARTEX race-test shards

- `server-a`: passed; test-list partition completeness/disjointness checks passed; root-only permission, run-directory, archive ownership, key lockdown, symlink/hardlink race and JEPA directory permission regressions passed.
- `server-b`: passed; second disjoint server test partition.
- `traffic-db`: passed.
- `other`: passed (47 package results in shard output).
- PostgreSQL: 16.16 on each isolated service. Go version: 1.26.12. All shards checked out `80e73dab1ab3dfe7ca3b6fc9d2d9f9592e768091`.

### Strix tests and builds

- Python 3.12 job: **3,077 passed, 3 xfailed, 121 warnings in 311.25 seconds**; lint, Ruff formatting, mypy and Bandit passed.
- Python 3.14 job: **3,077 passed, 3 xfailed, 121 warnings in 325.46 seconds**. This rerun also resolved the one intermittent process-reap test failure from the first local run.
- TUI: gofmt, `go vet ./...`, `CGO_ENABLED=0 go build -trimpath -o /dev/null ./cmd/strix-tui`, `go test -race ./...` passed.
- Viewer: `npm ci --no-audit --no-fund`, `npm run build` (Vite 6.4.4) and committed static bundle consistency check passed.
- Wheel: `uv build --wheel`, package content assertions, clean Python 3.12 installation, `strix --version`, `strix --help` and Vertex AI/Bedrock imports passed.
- Original Strix Docker image: build passed; image package SBOM and Trivy source/image scans generated. See [STRIX_IMAGE_SCAN_REPORT.md](STRIX_IMAGE_SCAN_REPORT.md).

The initial Python 3.14 failure remains documented as an intermittent test result; the successful rerun is not used to erase it. The latest workflow additionally pins 3.12.16/3.14.11 to match upstream CI patch versions.


## Strix application Python SBOM run

[Run 1](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52505876568) completed successfully. It checked out the exact Strix SHA, installed the frozen `uv.lock` environment on CPython 3.12.16, emitted `uv pip list` and `uv tree`, and generated CycloneDX/SPDX SBOMs. Syft reported 138 package PURLs (130 PyPI, 6 NuGet, 1 LuaRocks, 1 Gem), with 120 license records and 18 missing.

Trivy's `uv.lock` scan reported 150 advisories, including 7 Critical, and the installed dependency tree confirms AnyIO 4.14.1, Pillow 12.3.0 and PyJWT 2.13.0 are present. Trivy's separate scan of the mounted `.venv` directory returned an empty report despite those packages; this is a scanner coverage gap, not evidence of zero vulnerabilities. The lockfile scan and Syft installed-environment SBOM together establish the critical package presence.


## ARTEX source SBOM and Trivy scan

[Parallel run #6](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52505058892) generated CycloneDX and SPDX SBOMs at the exact ARTEX pin. Syft 1.20.0 found 786 package PURLs (593 npm, 170 Go, 23 GitHub), with license metadata on 589 and missing on 197. Trivy 0.76.1 source scan reported zero dependency CVEs and 10 Dockerfile misconfigurations (3 High root-user, 7 Low missing-HEALTHCHECK). Artifact SHA-256: `5555f112a21eec53bfc04c228f7a7c511f748b1253f0d80184827fb5939899d7`. Image-level ARTEX builds/scans remain pending.

## AEGIS isolated exact-pin reproduction — 2026-12-29

These are AEGIS-controlled GitHub-hosted executions. They are **Locally reproduced in an isolated runner**, not upstream vendor CI and not runs on the user's workstation.

### ARTEX

At `80e73dab1ab3dfe7ca3b6fc9d2d9f9592e768091`, Ubuntu 24.04, Go 1.26.12 and PostgreSQL 16.16:

- Native build, module integrity, gofmt, vet and Darwin arm64/amd64 + Windows amd64 cross-builds passed.
- SQL index setup/apply/rollback/idempotence/invalid-definition checks and `go test ./traffic/hookvm` passed.
- Full all-package race suite passed.
- Four upstream-equivalent shards passed: server-a, server-b, traffic-db and other. Server test partition coverage/disjointness checks and root-only permission/migration regressions passed.

Evidence: [initial Go verification](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52500825945) and [four-shard run](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52505058892).

### Strix

At `1435efc26a73d0fcf7f8f2e572c610980716d71d`:

- CPython 3.12.16 locked environment, lint/format, mypy, Bandit and pytest passed.
- CPython 3.14.11 pytest passed: **3,077 passed, 3 xfailed, 121 warnings**.
- TUI formatting/vet/build/race tests passed.
- Node 24 viewer build passed.
- Wheel packaging, clean install and CLI smoke checks passed.
- Original Strix Docker image built; image/source SBOM and Trivy reports generated and inspected.

Evidence: [parallel run #6](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52505058892), including [Strix Python/TUI/viewer/wheel](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52505058892/job/162436439907), [Python 3.14](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52505058892/job/162436440402) and [image/SBOM scan](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52504086132/job/162433128952).

### ARTEX route extraction

The corrected AST extractor completed successfully at the exact ARTEX pin: [run #5](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52507971322), [artifact](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52507971322/artifacts/18139940006). It parsed 342 route registrations (335 static patterns, 7 dynamic expressions), mapped 337/337 unique handler symbols to source, and found no missing handler symbols among parsed entries. Request-type hints were found on 56 routes, response-expression hints on 333, status-expression hints on 332, DB-like call references on 193 and file-I/O references on 29. These are static syntax hints, not full API contract proofs. The 343 total HTTP route entries are reconciled as 342 permission-wrapped API registrations plus one SPA fallback outside the API permission wrapper. The broad-substring SSE false-positive heuristic was corrected in the latest extractor source.

### Supply-chain evidence

- ARTEX source SBOM: 786 package PURLs; 589 license records; Trivy source scan reported zero dependency vulnerabilities and 10 Dockerfile misconfigurations. ARTEX image-level builds/scans remain pending in [parallel run #7](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52505716864).
- Strix image scan: 233 findings (0 Critical, 110 High, 103 Medium, 13 Low, 7 Unknown); 108 unique IDs.
- Strix source/lockfile scan: 150 findings including 7 Critical, 62 High, 54 Medium and 27 Low.
- Strix image SBOM license metadata: 2,062/5,697 package components; 3,635 without extracted license metadata.
- Strix Python environment SBOM: 138 package PURLs, 120 with license metadata, 18 without.

See [DEPENDENCY_INVENTORY.md](DEPENDENCY_INVENTORY.md) and [STRIX_IMAGE_SCAN_REPORT.md](STRIX_IMAGE_SCAN_REPORT.md). Missing SBOM license metadata is not legal approval; Trivy source results are not proof of zero risk.


## ARTEX image build and image scan run

[Parallel run #6](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52505058892) built the original pinned ARTEX main, runner, worker and egress-proxy images successfully. Syft generated per-image CycloneDX SBOMs; Trivy 0.76.1 generated vulnerability/misconfiguration reports. Across the images: 7,890 findings, including 64 Critical and 1,521 High. The main image alone has 55 Critical/1,230 High. Main and runner Docker configs run as root; worker and egress-proxy use UID/GID 10001. The first dpkg-query text inventory is malformed; Syft package SBOMs remain authoritative. See [ARTEX_IMAGE_SCAN_REPORT.md](ARTEX_IMAGE_SCAN_REPORT.md), artifact [artex-container-images-sbom-trivy](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52505058892/artifacts/18137044774).

## ARTEX container image verification — 2026-12-29

All four pinned ARTEX service images built successfully in AEGIS parallel audit [run #7](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52505716864). Syft 1.20.0 CycloneDX SBOMs and Trivy 0.76.1 scans were generated and inspected. Artifact: [ARTEX image evidence](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52505716864/artifacts/18139321524).

The main image has 55 Critical and 1,230 High findings; worker has 7 Critical; runner and egress proxy each have 1 Critical. Main has 34 distinct Critical CVE IDs. See [ARTEX_IMAGE_SCAN_REPORT.md](ARTEX_IMAGE_SCAN_REPORT.md) for complete per-image counts, unique CVEs, SBOM license coverage and triage notes. The image builds passed; security clearance did not. The accompanying dpkg text exports were corrected and validated in [run #11](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52509000703); direct package counts are 537/106/178/91 for main/runner/worker/egress proxy.

## Strix Cloud request-contract extraction — 2026-12-29

The pinned `spec.py` command table was loaded and serialized successfully in [cloud-contract run #2](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52508396530). It contains 139 commands across 23 groups, with request-side body/query metadata and binary/wait/link/idempotency flags. This was a static source extraction, not a live cloud API test. See [STRIX_CLOUD_COMMANDS.md](STRIX_CLOUD_COMMANDS.md).

## Strix skill inventory and image-tool cross-check

The exact-pin static skill inventory completed successfully: 78 built-in skill documents, 9 operational packs, 87 Markdown records. Full report: [STRIX_SKILL_INVENTORY.md](STRIX_SKILL_INVENTORY.md); artifact: [skill inventory run #1](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52509876672/artifacts/18138749153). This was a static extraction, not execution of every skill.

The image cross-check found kubectl missing from the stock image despite being referenced by the Kubernetes skill. Nmap is installed but the root version probe fails with Operation not permitted. These gaps are not covered by passing Strix Python/TUI/viewer tests.

## Strix TUI/viewer source-contract review

Beyond the passing TUI race/build and viewer frontend build, the protocol v3 IPC and all local viewer HTTP routes have been source-mapped in [STRIX_TUI_VIEWER_AUDIT.md](STRIX_TUI_VIEWER_AUDIT.md). No live browser/remote exposure, oversized-body, bearer-link leakage or cross-run authorization tests were executed.

## Strix runtime surface extraction

The exact-pin static AST inventory completed in [runtime surface run #3](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52512022932). It covers 145 Python and 60 Go files and reports direct/dynamic environment reads, tool decorator/factory candidates, TUI command handlers and viewer route literals. This is source inventory, not a runtime environment isolation test. See [STRIX_RUNTIME_SURFACE.md](STRIX_RUNTIME_SURFACE.md).
