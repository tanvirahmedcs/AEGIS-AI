# Phase 0 deep-dive addendum — source contracts and verification limits

**Audit date:** 2026-12-29  
**Pinned upstreams:** ARTEX `80e73dab1ab3dfe7ca3b6fc9d2d9f9592e768091`; Strix `1435efc26a73d0fcf7f8f2e572c610980716d71d`.

This addendum records only source facts directly inspected in this pass. It does not promote static inspection to runtime verification.

## ARTEX: API authorization contract

Inspected `server/routes.go` at the pinned source revision. API registrations made through `Server.handle` require a non-zero permission and panic at registration if permission is absent. The permission is recorded per ServeMux pattern. The `requirePerm` middleware distinguishes `perm.Public` and `perm.Authenticated`; authenticated routes require a resolved principal. Missing/unknown permission is denied with HTTP 403. The source comments specify that unmatched patterns retain ordinary mux 404/405 behavior. Authentication is applied before permission checks; wildcard patterns intersecting `/api/auth/` receive special principal resolution in `requirePerm`.

**Important limit:** This is the shared authorization mechanism, not a complete per-handler permission/effect catalogue. The 343 extracted registrations still need individual handler inspection, including request decoding, response DTOs, status/error mapping, DB mutations, external calls, uploads, event streams, and long-running background work. Do not infer that all routes are simple JSON request/response endpoints.

The server state in `server/server.go` shows important service boundaries and stateful behavior that API mapping must account for: JWT/session state, password-version invalidation, login/password rate limiters, LLM provider/profile caches and failover health, per-task chat cancellation and turn serialization, trigger queues, scheduler/concurrency controls, upload manager, archive worker, shared browser, and PostgreSQL-backed manager/engine. These are implementation dependencies, not proposed AEGIS replacements.

## ARTEX: configuration and tool assembly facts

Inspected `config/config.go`:
- Config file shape includes `database`, `skill_dir`, and `task_user_agents`.
- Config file path precedence: `ARTEX_CONFIG`, then current-directory `config.json`, then executable-base `config.json`.
- Skill directory precedence: `ARTEX_SKILL_DIR`, config `skill_dir`, then `BaseDir()/skills`.
- PostgreSQL DSN precedence: `ARTEX_PG_DSN`; component environment values `ARTEX_PG_HOST`, `ARTEX_PG_PORT`, `ARTEX_PG_USER`, `ARTEX_PG_PASSWORD`, `ARTEX_PG_DBNAME`, `ARTEX_PG_SSLMODE`; then config-file database fields. No silent default database is used.
- `ARTEX_JWT_KEY_DIR` controls key directory; `ARTEX_TRUSTED_PROXIES` and `ARTEX_FRAME_ANCESTORS` are read by server configuration paths.

Inspected `agent/assembly.go`:
- Tool augmentation is an explicit hook (`ToolAugmentFunc`) receiving context and agent key, returning extra native CoreTools, deferred-tool metadata, and cleanup.
- Base tools remain code-owned; visible skills/MCP tools are added by the hook. Database tool resolution can filter/override built-ins and inject defaults; run-time filters and optional tool-RAG may further narrow the set.
- Deferred MCP tools use an unlock set and per-skill unlock callback. MCP client cleanup is returned to the caller.
- Every reachable tool is wrapped by a panic guard; tool invocation context carries coordination call identity.
- This establishes a layered native tool registry; AEGIS must not flatten it into a lossy static list.

**Still open:** complete all CLI flags/env for 13 entrypoints; every agent constructor/role and base tool schema; dynamic tool augmentation sources; exact provider names, provider-specific fields, model capabilities, retries and environment contracts; every API handler's DTO/effects/stream behavior.

## Strix: CLI and configuration source facts

Inspected `strix/interface/cli_args.py` and `strix/config/settings.py`.
The scan CLI supports repeated targets and target-list files, inline/file instructions, named skills, repeatable external skill directories, workspace file mounts, interactive/non-interactive operation, update/version behavior and severity-based `--fail-on`. Target types documented in the parser include URL, repository, local directory, domain, IP, API specification/Postman collection, and Postman collection URI. This is a partial option summary, not the complete parser contract; the remaining parser declarations and cloud command tree must still be extracted.

Pydantic settings inspected include:
- Main model: `STRIX_LLM`, `STRIX_EFFORT_LLMS`, `STRIX_MODEL_CONNECTIONS`, `STRIX_API_TYPE` / `STRIX_FORCE_API`, `LLM_API_KEY` / `OPENAI_API_KEY`, `LLM_API_BASE` aliases, `LLM_EXTRA_HEADERS`, `LLM_EXTRA_BODY`, `STRIX_REASONING_EFFORT`, cost controls, tool-choice/parallel-call controls, prompt caching, OpenRouter sticky sessions, provider-quota pause, streaming disable and timeout controls.
- Dedupe model: `STRIX_DEDUPE_MODEL`, `STRIX_DEDUPE_REASONING_EFFORT`, `DEDUPE_LLM_API_KEY`, `DEDUPE_LLM_API_BASE`, `DEDUPE_LLM_EXTRA_HEADERS`, `DEDUPE_LLM_EXTRA_BODY`.
- Action approvals: `STRIX_ACTION_APPROVALS`, `STRIX_ACTION_APPROVAL_MODE`, `STRIX_ACTION_APPROVAL_MODEL`, `STRIX_ACTION_APPROVAL_TIMEOUT_SECONDS`, `STRIX_ACTION_APPROVAL_ON_TIMEOUT`, `ACTION_APPROVAL_API_KEY`, `ACTION_APPROVAL_API_BASE`.
- Context settings include automatic compaction and token-buffer/retention controls.

These are confirmed fields from the inspected settings module, not a complete repository-wide environment-key inventory. Additional settings classes, aliases, environment variables read directly outside Pydantic, cloud CLI settings and deployment variables remain to be traced.

## Strix: Docker image package/tool inventory (source declaration only)

Inspected `containers/Dockerfile`. The runtime base is `kalilinux/kali-rolling:latest`; apt packages are therefore rolling/unpinned in this Dockerfile, and their exact installed versions cannot be truthfully stated from source alone. Declared runtime apt package groups include:
- General: wget, curl, git, vim, nano, unzip, tar, apt-transport-https, ca-certificates, gnupg, lsb-release, software-properties-common.
- Build/runtime: gcc, libc6-dev, python3, python3-pip, python3-venv, python3-setuptools, nodejs, npm, pipx, golang-go.
- Network/system: net-tools, dnsutils, whois, iproute2, iputils-ping, netcat-traditional, nmap, ncat, ndiff, procps, htop, libcap2-bin.
- Security/utilities: file, xxd, jq, parallel, ripgrep, grep, less, sqlmap, nuclei, subfinder, naabu, ffuf, gdb, libnss3-tools, chromium, fonts-liberation.
- Additional runtime actions: Nmap receives raw/admin/bind capabilities via `setcap`; a pentester user is created and granted passwordless sudo. The image creates a local testing CA and installs it into the system trust store.

Builder-stage Go tools are installed from `@latest`: httpx, vulnx, gospider, interactsh-client, govulncheck. Katana is built from Git tag `v1.8.0` (with pgx v5.9.0 explicitly selected). Gitleaks is installed at v8.30.1. Builder binaries are copied into the runtime image. Since several Go dependencies use mutable `@latest` and Kali is rolling, source does not establish reproducible exact versions for those tools. A real image build plus SBOM/package query is required to capture resolved versions and installation provenance.

## Strix viewer and TUI contract status

Inspected `strix/interface/viewer/server.py`. The viewer uses a per-process unguessable session capability exchanged for a session cookie; port-specific cookie names avoid collisions between concurrent viewers. The code documents that port reachability alone is not authorization to read run data, steer a live scan, trigger reports or browse history. Response headers include `X-Frame-Options: DENY` and CSP `frame-ancestors 'none'`.

Observed POST dispatch paths:
- `/api/event`
- `/api/auth/otp/start`
- `/api/auth/otp/verify`
- `/api/auth/forget`
- `/api/report/send`
- `/api/feedback`
- `/api/agents/steer`
- `/api/approvals/decide`

Observed GET API dispatch includes `/api/runs` and `/api/capabilities`; the remainder of the GET route table and the complete auth/session guards, request/response schemas, static routes, and frontend event consumers still need mapping. `/api/event` forwards only a whitelist of telemetry event names and selected properties; it does not forward arbitrary payloads.

TUI protocol version 3 and the keyboard/event observations are recorded in `STRIX_SOURCE_INVENTORY.md`; complete event/message schemas, backend commands, state transitions and all overlay key bindings remain outstanding.

## Runtime verification and reproducibility

**No upstream build or test suite was executed in this pass.** GitHub source-file access is not an execution environment. A reproducible run requires isolated checkouts of the exact pinned commits and a machine/container with the respective Go/Python toolchains, dependency access/cache, Docker (for image/sandbox tests), and PostgreSQL or the test harness's required services. Tests that require model-provider credentials, external network targets, Docker privileges or browser dependencies must be separately identified and run only with safe fixtures and explicit authorization.

The following are proposed commands, not reported results:
- ARTEX: `go test ./...`; `go vet ./...`; `go build ./cmd/artex` plus builds for each `cmd/*` entrypoint. Integration/Compose/Helm tests require their declared service profiles and secrets.
- Strix: `uv sync --frozen`; `uv run pytest`; `docker build -f containers/Dockerfile .`; run image-level smoke tests and collect installed package/tool versions inside the built image. Exact CI commands should be reconciled against the pinned Makefile and workflow files before being declared canonical.

## Current Phase 0 disposition

Phase 0 remains **IN PROGRESS**. The source facts above narrow the audit, but do not satisfy exhaustive API/CLI/config/skill/binary/event contracts or runtime verification. Do not begin Phase 1 implementation yet. Preserve ARTEX Go and Strix Python runtimes as separate services, with independent databases and native controls.

## CI-derived test/build commands and toolchain constraints

Additional source inspection of Strix `.github/workflows/ci.yml` and `Makefile` gives a stronger reproducibility target than the preliminary commands above. The upstream CI matrix explicitly runs:
- Python lint job: `uv lock --check`, `uv run --frozen ruff check .`, `uv run --frozen ruff format --check .`, `uv run --frozen mypy strix/`, `uv run --frozen bandit -r strix/ -c pyproject.toml`.
- Python tests: `uv run --frozen pytest -q`, on Python 3.12 and 3.14.
- TUI: `test -z "$(gofmt -l .)"`, `go vet ./...`, `CGO_ENABLED=0 go build -trimpath -o /dev/null ./cmd/strix-tui`, `go test -race ./...` from `strix/interface/tui`.
- Viewer: `npm ci --no-audit --no-fund`, `npm run build`, and verify the committed static bundle has no diff; CI uses Node 24.
- Wheel: `uv build --wheel`; then assert the wheel contains `strix/bin/strix-tui` and `strix/interface/viewer/static/index.html`, excludes frontend source/TUI command source, installs into a clean Python 3.12 environment, and runs `strix --version` and `strix --help`. CI also imports Vertex AI and Bedrock dependencies after install.
- Makefile adds `make check-all` (format, lint, mypy, pyright, Bandit), `make tui-test` (Go race tests), `make tui-lint`, and `make viewer`.

ARTEX `go.mod` declares Go `1.26.12` and pins direct Go module dependencies, including Norma v0.4.11 with a replace to `github.com/BaaRai/Norma v0.4.15`, pgx v5.13.0, AWS SDK modules, and other runtime libraries. This is a source-level toolchain requirement; whether a Go 1.26.12 toolchain is available in a test runner must be checked before execution. The canonical ARTEX test/build workflow file was not yet identified in this pass, so `go test ./...` and per-command builds remain proposed local verification commands, not upstream-CI claims.

**Execution status unchanged:** none of these commands were executed. The commands above are CI-declared or source-proposed test instructions, not pass/fail results.


## Exact execution-environment probe (2026-12-29)

Observed local tools: Docker/Podman absent; Git present but outbound DNS unavailable; Go 1.23.2; Python 3.13.5; uv 0.10.0; Node 22.16.0; npm 10.9.2; syft/trivy/grype absent. Strix CI specifies Python 3.12 and 3.14 and Node 24. ARTEX go.mod specifies Go 1.26.12.

An actual `git clone --filter=blob:none --no-checkout https://github.com/usestrix/strix.git /tmp/strix-audit` attempt failed before checkout with DNS resolution error for github.com. Therefore neither exact-pinned source checkout nor build/test could be run here. No SBOM, resolved container package list, CVE scan, or test result is claimed. This is an environmental blocker, not a test failure or pass.
