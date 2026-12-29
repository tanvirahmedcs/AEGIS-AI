# Strix Audit — pinned source inventory and open contracts

**Pin:** `usestrix/strix@1435efc26a73d0fcf7f8f2e572c610980716d71d`. Source-inspection status only; not runtime verification.

## Confirmed inventory

| Area | Source locations | Confirmed facts | Status |
|---|---|---|---|
| CLI/cloud | `strix/interface/main.py`, `cli_args.py`, `cli.py`, `platform_cli.py` | Scan CLI includes multiple target types, target files, instructions, skills, external skill dirs, workspace mounts, interactive modes and fail-on severity. | Full parser/cloud command tree open |
| Agents | `strix/agents/factory.py`, `prompt.py`, `core/runner.py`, `core/agents.py`, `core/sessions.py` | Root/child agent factory and native runner/session model. 44 base function-tool names enumerated previously. | Partial; SDK/dynamic tools open |
| MCP | `strix/tools/mcp/{config,loader,client,registry,agent_tools}.py` | Dynamic per-run registry, discovery, sessions and reconnect. | Partial |
| Skills | `strix/skills/`, `skills/*/SKILL.md` | 78 built-in skill docs plus 9 top-level operational packs. | Per-file dependencies and side effects open |
| Docker | `containers/Dockerfile` | Kali rolling base; runtime package declarations; builder tools include httpx, vulnx, gospider, interactsh-client, govulncheck via `@latest`, Katana v1.8.0, Gitleaks v8.30.1. | Declared only; resolved image inventory open |
| TUI | `strix/interface/tui/` | Protocol v3, Go sidecar/Python backend. | Full messages, commands, events and state transitions open |
| Viewer | `strix/interface/viewer/server.py`, `auth.py`, frontend | Capability/session-cookie model; partial POST/GET paths documented in deep dive. | Full route/auth/DTO/stream map open |
| LLM/config | `strix/llm/`, `strix/config/`, `pyproject.toml` | LiteLLM/provider and effort-model settings; approvals, dedupe and context controls. | Complete config/env/provider matrix open |

## Manifest-derived dependency facts

Pinned `pyproject.toml`: package `strix-agent` 1.8.1, Apache-2.0, Python `>=3.12`. Runtime dependency constraints include `openai-agents[litellm]>=0.19.0,<0.20`, `openai>=2.45.0,<3`, `litellm>=1.111.0`, `google-auth>=2.0.0`, `boto3>=1.28.0`, `pydantic>=2.11.3`, `pydantic-settings>=2.13.0`, `docker>=7.1.0`, `requests>=2.32.0`, `cvss>=3.2`, `caido-sdk-client>=0.2.0`, `reportlab>=4.0`, `pypdf>=5.0`, `cryptography>=48.0.1,<49`, `pyyaml>=6.0`, plus other dependencies. Dev requirements include pytest, pytest-asyncio, ruff, mypy, pyright and Bandit. `uv.lock` is the resolved graph; exact versions and transitive licenses require parsing/scanning that lock at the pinned commit.

## Required per-skill evidence

For all 78 built-ins and 9 top-level packs: exact path/name, loader precedence, tools/binaries and versions, install source, env/credentials, network destinations, filesystem reads/writes, artifacts, external side effects, scope/approval requirements, destructive risk, MCP/browser/Caido/cloud dependencies, prompt-only versus executable behavior, and validation tests. Counts are inventory facts, not proof every skill's behavior has been reviewed.

## Docker, binary and SBOM status

Dockerfile declarations are not a resolved binary inventory. Kali rolling and mutable `@latest` references require a real image build, digest capture, package query, executable version probing and provenance collection. No image was built, no SBOM generated, and no advisory scan performed.

## TUI and viewer gaps

TUI protocol v3 message families include message envelope, agent, connection, event, hello, approval, snapshot, state update, collection bootstrap/operation/delta, command error and command result. Need every field, enum, direction, command, event, state transition and overlay binding.

Observed viewer POST dispatch paths: `/api/event`, `/api/auth/otp/start`, `/api/auth/otp/verify`, `/api/auth/forget`, `/api/report/send`, `/api/feedback`, `/api/agents/steer`, `/api/approvals/decide`; GET includes `/api/runs` and `/api/capabilities`. These are partial observations, not a complete route table. Extract method/path, request/response schema, auth guard, side effects, streaming and frontend consumer.

## Runtime status

No Strix tests/builds executed. Docker/Podman absent; outbound DNS unavailable; Python 3.13.5 does not match CI matrix Python 3.12/3.14; Node 22 does not match viewer CI Node 24. No pinned checkout, image, SBOM, resolved package versions or advisory results exist. Environment block, not test failure/pass.


## Upstream CI evidence for exact pin

GitHub Actions evidence for the pinned revision:
- CI run #1302: lint job passed uv lock check, Ruff lint/format, mypy and Bandit.
- Python pytest jobs passed on Python 3.12 and 3.14.
- TUI job passed gofmt, `go vet ./...`, `CGO_ENABLED=0 go build` and `go test -race ./...`.
- Viewer job passed `npm ci`, `npm run build` and committed static bundle consistency.
- Wheel job passed `uv build --wheel`, packaged TUI/viewer checks, clean-environment install/CLI checks and Vertex AI/Bedrock dependency checks.
- Binary run #189 passed `make tui-build`, PyInstaller build, `dist/strix --version` and provider dependency checks.

Links: [Strix CI #1302](https://github.com/usestrix/strix/actions/runs/51636809258), [Binary #189](https://github.com/usestrix/strix/actions/runs/51636809054).

This confirms those workflow jobs passed at the pinned revision. It does not establish Docker image build success, exact installed security binary versions, SBOM, advisory completeness or every skill's operational behavior.


### Locked dependency inventory and test output

The pinned `uv.lock` has **128 package records** (including duplicate package names at different version/marker combinations); exact name/version records and lock blob SHA are in [DEPENDENCY_INVENTORY.md](DEPENDENCY_INVENTORY.md). The lockfile has no `license =` fields, so package licenses require artifact/metadata scanning.

The two upstream pytest jobs each reported **3,077 passed, 3 xfailed, 121 warnings**: Python 3.12.16 in 300.38 seconds and Python 3.14.11 in 322.54 seconds. The warnings include Pydantic TypedDict ReadOnly warnings and LiteLLM/Pydantic deprecated attribute access. The CI job succeeded; xfailed tests were expected failures, not skips. See [run #1302](https://github.com/usestrix/strix/actions/runs/51636809258).


### Strix test output detail

Both pytest jobs passed with 3,077 passed, 3 xfailed and 121 warnings on CPython 3.12.16 and 3.14.11. Warnings included Pydantic TypedDict ReadOnly warnings and LiteLLM/Pydantic deprecated instance-attribute access. The workflow ran on Ubuntu 26.04. See the exact CI run link above.


## Pinned revision identity correction and cloud/config contract additions

The correct Strix pin is **`1435efc26a73d0fcf7f8f2e572c610980716d71d`**. GitHub's commit endpoint resolves this exact SHA to “Support independent connections for sub-agent effort models (#2040)”. The shorter SHA previously circulated in a draft note is not a valid commit and must not be used.

Additional source inspected at this pin:
- `pyproject.toml`: project `strix-agent` 1.8.1, Apache-2.0, Python >=3.12, console entry point `strix.interface.main:main`; direct dependency declarations are ranges, not exact resolutions. `uv.lock` supplies resolved package records.
- `strix/interface/platform_cli.py`: cloud login uses OAuth 2.0 device authorization; stores personal API token at `~/.strix/platform-auth.json`; exposes login, status and logout paths. Login options include `--no-browser`, `--scopes`, `--scope-profile` (minimal/recommended/full), `--device-name`, and `--workspace`. Platform URL derives from viewer app URL setting. HTTP timeout 30 seconds; device poll default 5 seconds, max 60 seconds, max expiry 30 minutes. More cloud subcommands and request contracts require full command parser/endpoint mapping.
- `strix/interface/cli_args.py`: scan CLI parser includes repeatable `--target` and `--target-list`; `--instruction`/file; `--skills`; repeatable `--skills-dir`; repeatable `--workspace-file`; `--non-interactive`; `--fail-on`; scan mode quick/standard/deep; scope mode auto/diff/full; diff base; config and MCP config/server selectors. Parser has additional arguments beyond this summary; this is not yet an exhaustive flag contract.
- `strix/config/settings.py`: Pydantic settings use case-insensitive environment names, populate-by-name, ignore extra keys; model, dedupe, action-approval, context, runtime, telemetry and integration settings are grouped in typed settings classes. Runtime defaults to Docker backend and image `ghcr.io/usestrix/strix-sandbox:1.4.2`; this is a configured image tag, not proof that the image is built or digest-pinned.
- `strix/tools/mcp/agent_tools.py`: generic MCP dispatch tools are function tools in the agent base set: list connections, search tool catalog, fetch one exact tool schema, call one remote tool; describe_mcp remains a compatibility fallback. Dispatch is per-run through a registry in run context, not flattened into one tool per remote tool.
- `strix/interface/tui/internal/protocol/protocol.go`: protocol version 3; capabilities include state revisions, collection deltas, structured command errors, agents collection and action approvals. Envelopes carry version/type/request_id/payload; snapshot and collection bootstrap/delta structures are versioned.
- `strix/interface/viewer/auth.py`: local viewer verification record lives at `~/.strix/viewer-auth.json`; token expiry is parsed and fail-closed; writes use secret-file helper; local verified state gates run-history browsing, while relay independently enforces token expiry for report send.

These are **Source inspected** findings. The full cloud command tree, complete config-loader precedence, all skill dependency edges, TUI command/event matrix and viewer route/schema/auth matrix remain incomplete.


## Verification classification and remaining contract scope

- **Source inspected:** pinned Python settings, scan CLI argument parser, cloud login flow, MCP generic dispatch tools, TUI protocol v3 structures and viewer local auth module.
- **Upstream CI verified:** Python lint/tests, TUI build/race tests, viewer build, wheel packaging and standalone binary jobs in exact-pin workflows #1302/#189.
- **Locally reproduced:** none in this audit.
- **Integration tested:** none; AEGIS adapter not implemented.
- **Not verified:** exhaustive cloud command and REST contract, complete environment/config precedence, all skill-to-tool/binary dependencies, full TUI command/event lifecycle, complete viewer route/request/response authorization map, browser/proxy operation against live isolated fixtures.
- **Blocked:** Docker image build, resolved container package inventory, local runtime verification and container SBOM because Docker/Podman and scanners are absent in the current runner.

See [INTEGRATION_ACCEPTANCE_TESTS.md](INTEGRATION_ACCEPTANCE_TESTS.md) for the AEGIS cross-engine acceptance specification.


## Complete Markdown skill catalog and operational dependency map

**Pinned source:** `usestrix/strix@1435efc26a73d0fcf7f8f2e572c610980716d71d`. All Markdown skill documents under `strix/skills/` and the nine top-level `skills/*/SKILL.md` packs were individually fetched and reviewed for their headings, instructions and referenced executables/configuration. The built-in directory contains 78 skill documents; the top-level directory contains 9 workflow packs. `strix/skills/README.md` is a catalogue, not a skill.

### Built-in skill inventory (78)

| Category | Count | Exact skill files (without `.md`) |
|---|---:|---|
| analysis | 4 | `counterevidence`, `fix_verification`, `severity_calibration`, `source_aware_discovery` |
| cloud | 4 | `aws`, `azure`, `gcp`, `kubernetes` |
| coordination | 2 | `root_agent`, `source_aware_whitebox` |
| custom | 4 | `api_spec_testing`, `dependency_cve_scanning`, `npx_confusion`, `source_aware_sast` |
| frameworks | 5 | `django`, `fastapi`, `nestjs`, `nextjs`, `springboot` |
| protocols | 2 | `graphql`, `oauth` |
| reconnaissance | 3 | `asset_discovery`, `infrastructure_lifecycle`, `internal_network` |
| scan_modes | 4 | `deep`, `diff`, `quick`, `standard` |
| technologies | 7 | `active_directory`, `auth0`, `electron_desktop_apps`, `firebase`, `grafana_prometheus`, `llm_applications`, `supabase` |
| tooling | 13 | `agent_browser`, `ffuf`, `httpx`, `hurl`, `hypothesis`, `katana`, `naabu`, `nmap`, `nuclei`, `opengrep`, `python`, `sqlmap`, `subfinder` |
| vulnerabilities | 30 | `agentic_system_security`, `argument_injection`, `authentication_jwt`, `broken_function_level_authorization`, `browser_security`, `business_logic`, `csrf`, `header_injection`, `http_request_smuggling`, `idor`, `information_disclosure`, `insecure_deserialization`, `insecure_file_uploads`, `llm_prompt_injection`, `mass_assignment`, `nosql_injection`, `open_redirect`, `path_traversal_lfi_rfi`, `prototype_pollution`, `query_language_injection`, `race_conditions`, `rce`, `semantic_confusion`, `sql_injection`, `ssrf`, `ssti`, `subdomain_takeover`, `weak_password_detection`, `xss`, `xxe` |

### Top-level operational packs (9)

- `skills/api-security-testing/SKILL.md`
- `skills/application-security-testing/SKILL.md`
- `skills/ci-security-scanning-with-strix/SKILL.md`
- `skills/find-security-vulnerabilities-in-code/SKILL.md`
- `skills/fix-security-vulnerabilities-with-strix/SKILL.md`
- `skills/managed-pentesting-with-strix/SKILL.md`
- `skills/owasp-top-10-testing/SKILL.md`
- `skills/penetration-testing-with-strix/SKILL.md`
- `skills/web-app-penetration-testing/SKILL.md`

These are procedural instructions, not independently registered Python plugins. They depend on the native scan CLI/cloud command path, sandbox tools, target scope and the binaries they invoke. The managed-cloud pack also invokes a remote install script and therefore is not equivalent to local self-hosted runtime.

### Skill-to-runtime dependency findings

| Skill family / documents | Referenced operational dependencies | Dockerfile provision status |
|---|---|---|
| Browser/tooling: agent_browser | `agent-browser`, Chromium, browser profile/screenshot directory | Both CLI and Chromium installed; executable path and user-agent configured. |
| HTTP/recon: ffuf, httpx, katana, naabu, nmap, nuclei, subfinder | Corresponding ProjectDiscovery/Nmap binaries, DNS/network, templates/wordlists | Installed; httpx/katana are Go-built, others via Kali packages. Nuclei templates are updated during image build (mutable external content). |
| SQLi: sqlmap | `sqlmap` and reachable authorized test endpoint | Kali package installed. |
| Source analysis: opengrep, source_aware_whitebox, source_aware_sast, deep/quick/standard | `opengrep`, `/opt/opengrep-rules`, custom Strix rules, `gitleaks`, `trivy fs`, `ast-grep`, tree-sitter grammars | Opengrep 1.31.0 and rule-set commit are pinned with SHA-256; gitleaks 8.30.1, Trivy 0.76.1, ast-grep and tree-sitter installed. Some JS packages use `@latest`. |
| Cloud and framework SAST: aws, azure, gcp, kubernetes, Django, Spring Boot | Cloud APIs/credentials, Kubernetes APIs, opengrep, bandit, trivy, httpx, interactsh-client; optional package audit tools | Base tools listed are installed; cloud credentials and remote services are external. Django instructions mention `pip-audit`; Spring Boot uses pinned rules path. |
| OAuth/JWT: oauth, authentication_jwt | `jwt_tool`, Python, HTTP client, authorized identity provider | jwt_tool cloned from upstream without a pinned commit; Python libs installed. |
| IDOR and parameter discovery | `arjun`, curl/HTTP client | arjun installed with pipx. |
| SSRF/RCE/XXE and OOB verification | `interactsh-client` plus network-reachable callback service | Go-installed; live callback operation depends on external network and authorization. |
| Active Directory | `nmap`, `bloodhound-ce-python` (referenced in skill) | nmap installed; BloodHound CE Python tool is not installed by the inspected Dockerfile. |
| LLM application security | `promptfoo` package/CLI | Skill recommends project-local install at a reviewed version; not baked into the image. |
| Hurl regression | Hurl CLI; skill shows `cargo install --locked hurl` | Not installed by Dockerfile. |
| Dependency CVE/SCA | Trivy, npm/pip/pnpm ecosystem lockfiles, optional `pip-audit`, `pipdeptree` | Trivy present; pip-audit/pipdeptree not guaranteed by image. |
| Python sandbox | Python 3, app venv, requests/httpx/bs4/lxml/PyJWT/cryptography/Caido SDK | Installed in `/app/.venv`. |
| CI workflow pack | GitHub Actions, pinned Strix CLI/package, GitHub code scanning for SARIF | Workflow is user-supplied integration; requires repository/workflow permissions. |

**Interpretation:** skill instructions can mention optional tools that are not installed in the image. The skill file existing does not prove its suggested command is available. AEGIS must preserve skill content and runtime context, and surface missing executable/dependency state rather than silently pretending the skill ran.

## Cloud command contract inventory

The cloud CLI is driven by the declarative command table in `strix/interface/cloud/spec.py` and generic request/parser execution in `strix/interface/cloud/runner.py`. The pinned spec defines 23 command groups:

`scans`, `vulns`, `domains`, `repos`, `supply-chain`, `schedules`, `pr-reviews`, `billing`, `chat`, `knowledge`, `org`, `integrations`, `connectors`, `webhooks`, `analytics`, `audit`, `costs`, `llm-settings`, `settings`, `license`, `tokens`, `uploads`, `workspaces`.

The command table contains operations for scan listing/start/get/delete/agents/cancel/message/report/rerun/retest/SARIF/trace/template; vulnerability list/get/history/update/retest/fix-PR/push; domain and test-user management; repository and supply-chain scan/SBOM/policy operations; schedules; PR reviews; billing/credits/top-up/subscription/portal; cloud chat/files/credentials/terminal/share; knowledge documents/policies; organization/membership; integrations/connectors/webhooks; analytics/audit/cost/LLM/settings/license/token/upload/workspace management. The table's HTTP method, path template, parameter schema, body/query fields, wait path and binary response handling are the source of truth. The complete individual operation-to-field map remains to be transcribed into a machine-readable API contract; do not infer that a command is supported by a self-hosted deployment just because it exists in the CLI spec.

Global runner options include JSON output, token override, expected workspace ID, app URL, timeout, output path/format and wait controls; operation-specific flags are generated from the command parameter schema. Idempotency keys are resolved for supported mutation commands. Raw binary stdout/file output is handled separately from JSON responses.

## Configuration and precedence

`strix/config/loader.py` confirms:
1. Process environment variables win.
2. Saved JSON env block is read from `~/.strix/cli-config.json` unless `apply_config_override(path)` changes the active path.
3. Pydantic field defaults apply last.
4. Settings are memoized until the config override invalidates the cache.
5. `persist_current()` merges currently-set environment values into `{"env": {...}}`, writes via the secret-file helper and preserves stored values when the corresponding env var is unset. Empty env values clear stored entries. Changing any linked main model/API key/API base removes the saved linked connection plus effort-model/model-connection values to avoid mixing credentials from different providers.
6. Settings are case-insensitive, populate by field name, and ignore extra keys; nested connection models use stricter validation.

The pinned `settings.py` field aliases include:
- Main model: `STRIX_LLM`, `STRIX_EFFORT_LLMS`, `STRIX_MODEL_CONNECTIONS`, `STRIX_API_TYPE`/`STRIX_FORCE_API`, `LLM_API_KEY`/`OPENAI_API_KEY`, `LLM_API_BASE`/`OPENAI_API_BASE`/`OPENAI_BASE_URL`/`LITELLM_BASE_URL`/`OLLAMA_API_BASE`, `LLM_EXTRA_HEADERS`, `LLM_EXTRA_BODY`, `STRIX_REASONING_EFFORT`, cost-per-MTok settings, required tool choice, parallel calls, prompt caching, cache block size, OpenRouter sticky sessions, provider quota pause, streaming disable, LLM/preflight/stream timeouts and max tool calls per turn.
- Dedupe model: `STRIX_DEDUPE_MODEL`, `STRIX_DEDUPE_REASONING_EFFORT`, `DEDUPE_LLM_API_KEY`, `DEDUPE_LLM_API_BASE`, `DEDUPE_LLM_EXTRA_HEADERS`, `DEDUPE_LLM_EXTRA_BODY`.
- Action approval: `STRIX_ACTION_APPROVALS`, `STRIX_ACTION_APPROVAL_MODE`, `STRIX_ACTION_APPROVAL_MODEL`, `STRIX_ACTION_APPROVAL_TIMEOUT_SECONDS`, `STRIX_ACTION_APPROVAL_ON_TIMEOUT`, `ACTION_APPROVAL_API_KEY`, `ACTION_APPROVAL_API_BASE`.
- Context limits: `STRIX_CONTEXT_AUTO_COMPACT`, `STRIX_CONTEXT_BUFFER_TOKENS`, `STRIX_CONTEXT_KEEP_TOKENS`, `STRIX_CONTEXT_FALLBACK_TOKENS`, `STRIX_CONTEXT_SUMMARY_TOKENS`, `STRIX_TOOL_OUTPUT_MAX_TOKENS`, `STRIX_TOOL_OUTPUT_MAX_LINES`, `STRIX_TOOL_OUTPUT_MAX_BYTES`.
- Runtime/telemetry/integrations: `STRIX_IMAGE`, `STRIX_RUNTIME_BACKEND`, `STRIX_MAX_CONTEXT_IMAGES`, `STRIX_TELEMETRY`, `STRIX_RUN_RECORD_TIMINGS`, `PERPLEXITY_API_KEY`, `EXA_API_KEY`, `STRIX_WEB_SEARCH_PROVIDER`, `STRIX_EXA_SEARCH_TYPE`, `STRIX_EXA_NUM_RESULTS`, `POSTMAN_API_KEY`, `STRIX_APP_URL`.

The MCP config is a separate file contract: explicit path argument, else `STRIX_MCP_CONFIG`, else `~/.strix/mcp-servers.json`; `STRIX_MCP_ONLY` and `STRIX_MCP_EXCLUDE` select connections per run. Connection records support HTTP streamable transport or local stdio subprocess, bearer auth, tool allowlist/active tools, env, notes, HTTP/SSE/session timeouts and per-connection max concurrency (default 4). Malformed entries are skipped (fail-open); this behavior must be preserved and exposed in AEGIS diagnostics.

## TUI and viewer contract additions

- Go and Python TUI protocol definitions both pin protocol version 3 and capabilities `state-revisions`, `collection-deltas`, `structured-command-errors`, `agents-collection`, `action-approvals`. Envelopes contain version/type/payload and optional request ID. Command frame limit is 64 KiB; collection frame limit is 4 MiB. Collections are `agents`, `events`, `vulnerabilities`; event and vulnerability collections are bounded.
- Confirmed TUI command names in `strix/interface/tui/backend/controller.py`: `setup.add_target`, `setup.set_instruction`, `setup.start`, `setup.confirm_mount`, `agent.send_message`, `approval.decide`, `agent.stop`. `collection.resync` is handled by the backend server. Commands receive correlated `command_result` with typed error code/message/retryable.
- Viewer GET routes: `/api/runs`, `/api/capabilities`, `/api/auth/status`, `/api/run`, `/api/vulnerabilities`, `/api/report`, `/api/transcript`, `/api/approvals`.
- Viewer POST routes: `/api/event`, `/api/auth/otp/start`, `/api/auth/otp/verify`, `/api/auth/forget`, `/api/report/send`, `/api/feedback`, `/api/agents/steer`, `/api/approvals/decide`.
- Viewer session capability is required for run metadata/scan output; historical runs add email verification. `/api/runs` only unlocks history when both the capability and email verification are present. `/api/capabilities` is public and reports whether steering is wired. Auth status hides email unless session capability is present. Viewer sends `X-Frame-Options: DENY` and CSP `frame-ancestors 'none'`. POST telemetry only forwards an explicit event allowlist and selected properties.
- These viewer/TUI source contracts are **Source inspected**. Their complete request body schemas, all event variants and every UI state transition are still not exhaustively mapped.


### Cloud command group/operation count (pinned spec)

Static extraction from `strix/interface/cloud/spec.py` finds **139 declarative operations across 23 groups**:

| Group | Operations |
|---|---|
| scans | list, start, get, delete, agents, cancel, message, report, rerun, retest-all, retests, sarif, sarif-upload, template, trace, trace-event |
| vulns | list, get, history, update, retest, retest-bulk, fix-pr, push, push-bulk |
| domains | list, add, update, remove, verify, auto-verify, test-users list/add/update/remove/provision-inbox/inbox/inbox-message/verify/verify-status |
| repos | list, add, update, remove, supply-chain scan/summary/findings/components/sbom/policy |
| supply-chain | summary |
| schedules | list, create, get, update, delete, template, trigger |
| pr-reviews | list, get, findings, start, settings, settings update |
| billing | credits, topup, subscribe, portal, auto-topup, auto-topup update |
| chat | list, start, get, send, findings, finding, finding file, files, files download, files archive, credentials, credentials set/clear, domains set, terminal, share |
| knowledge | list, add, update, delete, policies, policies add/delete, repos, repos entries, repos profile |
| org | get, update, members, members invite/update/remove, invitations, invitations revoke |
| integrations | list, connect, validate, install, disconnect |
| connectors | list, create, get, status, delete |
| webhooks | list, create, get, update, delete, deliveries |
| analytics | overview, stats, scan-frequency |
| audit | list |
| costs | overview, run |
| llm-settings | get, update |
| settings | notifications, notifications update |
| license | show |
| tokens | list, create, revoke |
| uploads | request, complete, delete |
| workspaces | list, create |

The CLI table is a **managed-platform** surface and should not be conflated with local scan CLI/API. For every command AEGIS must preserve method/path, query/body schema, wait/poll behavior, idempotency support, output/binary mode and cloud entitlement requirements.

### TUI event projection details

The live view consumes SDK `raw_response_event` and `run_item_stream_event`; it projects `response.output_text.delta` to streaming assistant text, `message_output_item` to final chat text, `tool_call_item` to a running tool event, and `tool_call_output_item` to completed/failed tool state. Its own event categories include `chat` and `tool`; MCP connection/tool metadata is separately projected into the connections collection. This is not a lossless dump of every provider SDK event: unknown SDK event types are ignored by this projection. The protocol also transports versioned `state`, `collection_bootstrap`, `collection_delta`, `command_result` and `hello` frames.


## Browser, proxy, sandbox and external binary interfaces

### Browser

The browser capability is delivered to agents through the sandbox shell/filesystem capabilities and the `agent-browser` executable, with Chromium installed in the image. The `agent_browser` skill is instructional; it is not a separate Python browser-agent service. Browser state/artifacts live in the run workspace and are subject to sandbox bind-mount, workspace and cleanup behavior. Preserve the native executable and run-scoped browser profile rather than translating browser instructions into a different automation framework.

### Caido proxy

Source files:
- `strix/tools/proxy/tools.py`: agent-facing function tools.
- `strix/tools/proxy/caido_api.py`: Caido SDK/GraphQL API client and request/sitemap/scope operations.
- `strix/runtime/caido_bootstrap.py`: bootstrap and fallback startup.
- `strix/runtime/caido_handle.py`: lifecycle handle and failure logging.
- `strix/runtime/session_manager.py`: per-run bootstrap/fallback, session lifecycle and cleanup.

Six proxy tools are registered in the root/child agent base set: `list_requests`, `view_request`, `repeat_request`, `list_sitemap`, `view_sitemap_entry`, `scope_rules`. They use a run-context Caido client; proxy request replay supports controlled modifications and is gated by action approval in the tool implementation. Caido API helper functions cover client creation/guest login, list/get request, raw HTTP request/response parse/build, replay send, scope list/get/create/update/delete, sitemap list and sitemap entry view. This is not equivalent to a general-purpose browser proxy interface: AEGIS should preserve the Caido-specific request IDs, scope semantics, session lifecycle and approval checks.

### Sandbox/runtime

- Backend registry: `strix/runtime/backends.py`; supports registered runtime backends and exposes bind-mount support.
- Default settings: Docker backend and image tag `ghcr.io/usestrix/strix-sandbox:1.4.2` (tag only until digest resolution).
- Docker implementation: `strix/runtime/docker_client.py`, using OpenAI Agents SDK sandbox session/manifest APIs and Docker SDK. It configures network, devices, resource limits, log limits, labels and exposed ports; the session manager handles mounts, workspace files, Caido bootstrap/fallback and teardown.
- Run/session lifecycle: `strix/runtime/session_manager.py`; creates/reuses a sandbox session, stages workspace files and source mounts, builds manifest entries, bootstraps Caido or falls back, and discards/cleans sessions.
- Runtime backend registration: `register_backend(name, factory, supports_bind_mounts=...)` permits third-party backends before agent construction. Extra agent tools use a parallel registration hook in `strix/agents/factory.py`.

### External binary provenance classes

**Installed or built by the inspected Dockerfile:** Kali rolling package binaries including nmap/ncat/ndiff, sqlmap, nuclei, subfinder, naabu, ffuf, chromium, node/npm, Python, Go and common network/debug utilities; Go-installed httpx, vulnx, gospider, interactsh-client, govulncheck; Katana v1.8.0; Gitleaks v8.30.1; pipx tools arjun, dirsearch, wafw00f and bandit; Trivy 0.76.1; Opengrep 1.31.0 plus a pinned rule repository; Caido CLI (downloaded by versioned release); agent-browser; selected global npm tools and Python packages.

**Mutable or insufficiently pinned inputs:** Kali `rolling`; apt package versions resolved at image build time; several Go installs using `@latest`; git clone of JWT tooling without a commit pin; npm global package installs using `@latest`; nuclei templates refreshed during build; image tag without digest. These must be resolved by the actual image build inventory and SBOM. The Dockerfile source alone does not establish the installed package versions.

**Skill-referenced but not guaranteed installed:** Hurl (skill instructs `cargo install --locked hurl`), `bloodhound-ce-python`, `promptfoo`, `pip-audit` and `pipdeptree`. These are optional/documented dependencies, not evidence of preinstalled runtime capability.


### Exact cloud command keys extracted from pinned spec

The following are the exact `spec.py` command keys (nested command keys are written with their parent path). This list is the parser/dispatch key inventory, not the full HTTP request/response schema.

| Group | Exact command keys |
|---|---|
| scans | `list`, `start`, `get`, `delete`, `agents`, `cancel`, `message`, `report`, `rerun`, `retest-all`, `retests`, `sarif`, `sarif-upload`, `template`, `trace`, `trace-event` |
| vulns | `list`, `get`, `history`, `update`, `retest`, `retest-bulk`, `fix-pr`, `push`, `push-bulk` |
| domains | `list`, `add`, `update`, `remove`, `verify`, `auto-verify`, `test-users list`, `test-users add`, `test-users update`, `test-users remove`, `test-users provision-inbox`, `test-users inbox`, `test-users inbox-message`, `test-users verify`, `test-users verify-status` |
| repos | `list`, `add`, `update`, `remove`, `supply-chain scan`, `supply-chain summary`, `supply-chain findings`, `supply-chain components`, `supply-chain sbom`, `supply-chain policy` |
| supply-chain | `summary` |
| schedules | `list`, `create`, `get`, `update`, `delete`, `template`, `trigger` |
| pr-reviews | `list`, `get`, `findings`, `start`, `settings`, `settings update` |
| billing | `credits`, `topup`, `subscribe`, `portal`, `auto-topup`, `auto-topup update` |
| chat | `list`, `start`, `get`, `send`, `findings`, `finding`, `finding file`, `files`, `files download`, `files archive`, `credentials`, `credentials set`, `credentials clear`, `domains set`, `terminal`, `share` |
| knowledge | `list`, `add`, `update`, `delete`, `policies`, `policies add`, `policies delete`, `repos`, `repos entries`, `repos profile` |
| org | `get`, `update`, `members`, `members invite`, `members update`, `members remove`, `invitations`, `invitations revoke` |
| integrations | `list`, `connect`, `validate`, `install`, `disconnect` |
| connectors | `list`, `create`, `get`, `status`, `delete` |
| webhooks | `list`, `create`, `get`, `update`, `delete`, `deliveries` |
| analytics | `overview`, `stats`, `scan-frequency` |
| audit | `list` |
| costs | `overview`, `run` |
| llm-settings | `get`, `update` |
| settings | `notifications`, `notifications update` |
| license | `show` |
| tokens | `list`, `create`, `revoke` |
| uploads | `request`, `complete`, `delete` |
| workspaces | `list`, `create` |


### Explicit environment keys in pinned `settings.py`

Static extraction of uppercase environment-key literals in `strix/config/settings.py` finds 62 distinct names/aliases. This list is limited to that settings module; direct `os.environ` reads in other packages and per-tool integrations are separate.

```text
STRIX_LLM
STRIX_EFFORT_LLMS
STRIX_MODEL_CONNECTIONS
STRIX_API_TYPE
STRIX_FORCE_API
LLM_API_KEY
OPENAI_API_KEY
LLM_API_BASE
OPENAI_API_BASE
OPENAI_BASE_URL
LLM_EXTRA_HEADERS
LLM_EXTRA_BODY
STRIX_REASONING_EFFORT
STRIX_LLM_INPUT_COST_PER_MTOK
STRIX_LLM_OUTPUT_COST_PER_MTOK
STRIX_LLM_CACHED_INPUT_COST_PER_MTOK
STRIX_FORCE_REQUIRED_TOOL_CHOICE
STRIX_PARALLEL_TOOL_CALLS
STRIX_PROMPT_CACHE
STRIX_CACHE_BLOCK_TOKENS
STRIX_OPENROUTER_STICKY_SESSIONS
STRIX_PAUSE_ON_PROVIDER_QUOTA
LLM_DISABLE_STREAMING
LLM_TIMEOUT
LLM_PREFLIGHT_TIMEOUT
LLM_STREAM_IDLE_TIMEOUT
LLM_STREAM_FIRST_EVENT_TIMEOUT
LLM_STREAM_TOTAL_TIMEOUT
LLM_MAX_TOOL_CALLS_PER_TURN
STRIX_DEDUPE_MODEL
STRIX_DEDUPE_REASONING_EFFORT
DEDUPE_LLM_API_KEY
DEDUPE_LLM_API_BASE
DEDUPE_LLM_EXTRA_HEADERS
DEDUPE_LLM_EXTRA_BODY
STRIX_ACTION_APPROVALS
STRIX_ACTION_APPROVAL_MODE
STRIX_ACTION_APPROVAL_MODEL
STRIX_ACTION_APPROVAL_TIMEOUT_SECONDS
STRIX_ACTION_APPROVAL_ON_TIMEOUT
ACTION_APPROVAL_API_KEY
ACTION_APPROVAL_API_BASE
STRIX_CONTEXT_AUTO_COMPACT
STRIX_CONTEXT_BUFFER_TOKENS
STRIX_CONTEXT_KEEP_TOKENS
STRIX_CONTEXT_FALLBACK_TOKENS
STRIX_CONTEXT_SUMMARY_TOKENS
STRIX_TOOL_OUTPUT_MAX_TOKENS
STRIX_TOOL_OUTPUT_MAX_LINES
STRIX_TOOL_OUTPUT_MAX_BYTES
STRIX_IMAGE
STRIX_RUNTIME_BACKEND
STRIX_MAX_CONTEXT_IMAGES
STRIX_TELEMETRY
STRIX_RUN_RECORD_TIMINGS
PERPLEXITY_API_KEY
EXA_API_KEY
STRIX_WEB_SEARCH_PROVIDER
STRIX_EXA_SEARCH_TYPE
STRIX_EXA_NUM_RESULTS
POSTMAN_API_KEY
STRIX_APP_URL
```

Provider base URL also accepts provider-specific aliases from the source's connection settings (including OpenAI-compatible and Ollama/LiteLLM base URLs); preserve aliases and field validation rather than rewriting them to a single AEGIS environment variable.


## Local Python 3.14 test observation

The first AEGIS isolated run on CPython 3.14.10 reported 3,076 passed, 1 failed, 3 xfailed and 121 warnings. The failure was `tests/test_agent_processes.py::test_reap_stops_the_processes_of_that_agent_only` (`assert 2 == 3`). Upstream CI at the same pinned Strix SHA passed 3,077 tests on Python 3.14.11. This is an unresolved local discrepancy, not a confirmed product defect or accepted pass. The audit workflow now pins Python 3.14.11 to match the upstream job and repeats the full suite.


### Python 3.14 rerun result

The same pinned Strix revision on the same CPython 3.14.10 was rerun in [parallel run #2](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52504086132), job `162433128442`: **3,077 passed, 3 xfailed, 121 warnings in 325.46 seconds**. The first one-test process-reap failure did not reproduce. Treat it as an intermittent test result in this audit environment, retain the failed-run evidence, and do not mask it.


## Actual Strix image build, SBOM and vulnerability scan

See [STRIX_IMAGE_SCAN_REPORT.md](STRIX_IMAGE_SCAN_REPORT.md) for full scan evidence and [artifact ZIP](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52504086132/artifacts/18136729116).

- Exact pinned Docker image build: **passed**.
- Resolved OS: Kali Rolling 2026.4, linux/amd64; image ID `sha256:fece4220a825faa666233461122b9925c5941f71ba4d86fa90ea9745e7e14f80`.
- Syft 1.20.0 image SBOM: **generated**; 5,697 package PURL entries (1,799 npm, 1,636 Go, 1,064 Cargo, 932 Debian, 266 PyPI); 4,434 unique PURLs.
- Extracted license metadata: 2,062/5,697 package components; 3,635 missing/unknown in SBOM. Legal inventory remains partial.
- Trivy 0.76.1 image scan: **233 findings**, 0 Critical, 110 High, 103 Medium, 13 Low, 7 Unknown; 108 unique IDs, 29 package names.
- Trivy source/lockfile scan: **150 findings**, including 7 Critical, 62 High, 54 Medium and 27 Low. Critical source-lock findings include AnyIO 4.14.1, Pillow 12.3.0 and PyJWT 2.13.0; the exact IDs/fixes are in the scan report. These are source dependency findings and are not all present in the built sandbox image.
- Image scan returned 14 misconfiguration findings; source Dockerfile scan returned 7. Some image-scan targets are embedded Dockerfiles in bundled tools rather than the top-level Strix image configuration.
- The first text dpkg package inventory command had a shell-escaping defect; Syft SBOM is the authoritative package inventory for this run. The nmap version probe as `pentester` returned `Operation not permitted`. Both are being rechecked in the corrected audit workflow.
- The source-directory Syft SBOM did not capture the Python `uv.lock` graph (it found npm/Go/GitHub package refs only). A separate locked Python virtual-environment SBOM/Trivy job is now committed; it has not yet completed.

**Security assessment:** the image build is reproducible at this source pin but the image is not production-cleared. High findings require remediation/triage; source lockfile Critical findings require priority review. The scanner DB snapshot and tool version are recorded in the report.


## Strix local verification result

[AEGIS parallel run #2](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52504086132) passed all Strix local verification jobs at the pinned SHA:
- Python 3.12: 3,077 passed, 3 xfailed, 121 warnings.
- Python 3.14: 3,077 passed, 3 xfailed, 121 warnings.
- Ruff, format, mypy, Bandit, TUI gofmt/vet/build/race tests, viewer npm build/static consistency, wheel build and clean install CLI/provider import smoke tests all passed.
- Original sandbox Docker image build and Syft/Trivy generation passed.

The first 3.14 run had one process-reap assertion failure (3,076 pass); the full rerun passed without source changes. This remains recorded as an intermittent test observation. Image package inventory/nmap probes are being corrected; Python environment SBOM and full license coverage remain pending.


### Installed Strix Python dependency SBOM and confirmed Critical advisories

A separate locked Python environment job completed: [run 52505876568](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52505876568), artifact [strix-python-environment-sbom](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52505876568/artifacts/18137333682). It installed the exact pinned `uv.lock` environment under CPython 3.12.16 and generated Syft CycloneDX/SPDX SBOMs.

- `uv pip list`: 118 package records.
- Syft: 478 components, 138 package PURLs (130 PyPI, 6 NuGet, 1 LuaRocks, 1 Ruby/Gem).
- License metadata: 120/138 packages; 18 missing.
- Installed vulnerable versions confirmed: AnyIO 4.14.1, Pillow 12.3.0, PyJWT 2.13.0. These are transitive dependencies (AnyIO through Caido/LiteLLM/OpenAI/MCP, PyJWT through OpenAI Agents → MCP, Pillow through ReportLab).
- Trivy lockfile scan found 7 Critical, 62 High, 54 Medium and 27 Low findings. The separate Trivy scan of the mounted venv returned an empty result despite these installed versions; treat this as a scanner coverage gap, not a clean bill of health. The lockfile scan is the applicable advisory evidence until installed-environment scanner coverage is corrected.

This confirms the seven Critical findings apply to the Strix application Python runtime, not only unused lockfile entries. They are separate from the Kali sandbox image's own scan.

## Exact-pin isolated verification and supply-chain results — 2026-12-29

This section supersedes earlier statements that Strix native CI reproduction and the original image/SBOM scan were blocked.

### Native runtime verification

At exact Strix pin `1435efc26a73d0fcf7f8f2e572c610980716d71d`:

- CPython 3.12.16 locked environment, Ruff lint/format, mypy, Bandit and pytest passed; TUI gofmt/vet/build/race tests passed; Node 24 viewer build and wheel packaging/clean-install smoke checks passed. See [AEGIS run #6](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52505058892), Strix job [162436439907](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52505058892/job/162436439907).
- CPython 3.14.11 pytest passed with **3,077 passed, 3 xfailed, 121 warnings** in job [162436440402](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52505058892/job/162436440402).

The three xfailed tests are expected failures. Warnings include Pydantic TypedDict ReadOnly and LiteLLM/Pydantic deprecation warnings. This verifies the listed native surfaces, not every skill, cloud command, live integration or AEGIS adapter.

### Original sandbox image and SBOM

The unmodified pinned Strix Dockerfile built successfully. Image: Kali Rolling 2026.4, linux/amd64, local ID `sha256:fece4220a825faa666233461122b9925c5941f71ba4d86fa90ea9745e7e14f80`, 4,068,868,538 bytes. Syft 1.20.0 produced an image CycloneDX SBOM with 5,697 package PURL entries (1,799 npm, 1,636 Go, 1,064 Cargo, 932 Debian/Kali and 266 PyPI), representing 4,434 unique PURLs. License metadata was present for 2,062/5,697 components; 3,635 have no extracted license metadata.

Trivy 0.76.1 results from its 2026-12-29 database snapshot:

| Target | Critical | High | Medium | Low | Unknown | Total |
|---|---:|---:|---:|---:|---:|---:|
| Built sandbox image | 0 | 110 | 103 | 13 | 7 | 233 |
| Source/lockfiles | 7 | 62 | 54 | 27 | 0 | 150 |

The image scan contains 108 unique vulnerability IDs across 29 package names. The source scan's seven Critical findings include AnyIO 4.14.1 (`CVE-2026-63374`, fixed 4.14.2), Pillow 12.3.0 (five Critical CVEs, fixed 13.0.0) and PyJWT 2.13.0 (`CVE-2026-102268`, fixed 2.14.0). A separate installed Python environment SBOM confirms these packages are present in the locked runtime; see [STRIX_IMAGE_SCAN_REPORT.md](STRIX_IMAGE_SCAN_REPORT.md).

The source SBOM does not substitute for the installed Python environment SBOM. Trivy's mounted-venv scan returned no findings despite the vulnerable installed versions; treat this as a scanner-coverage gap, not a clean scan. The lockfile scan remains the applicable advisory evidence.

### Known image inventory limitations

The first `dpkg-query` text export had a shell-escaping defect; Syft's image SBOM is authoritative for that build. The default `pentester` nmap probe returned `Operation not permitted`. A corrected package inventory and root nmap probe are included in a subsequent audit run; results remain pending until that job and artifact are inspected. Kali Rolling, apt resolution and several `@latest` installs remain mutable inputs.

### Remaining Strix contract audit

Open items: full per-skill executable/dependency/credential/network/filesystem/side-effect mapping for all 78 built-in skills and 9 top-level packs; cloud command HTTP request/response/error contracts; complete TUI protocol fields/enums/commands/events/state transitions; viewer route/auth/frontend-consumer mapping; direct environment reads outside `settings.py`; and operational browser/proxy/MCP/credential integration tests.


## Complete Strix cloud command request inventory

The pinned `strix/interface/cloud/spec.py` was imported directly and machine-extracted at [run #52508396530](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52508396530). The JSON artifact contains all **139 commands across 23 groups**, with method/path, query/body parameter names, types, required flags, CLI flags/help, binary response, wait/poll path, link key and idempotency metadata. It records 65 GET, 43 POST, 15 DELETE, 13 PATCH and 3 PUT commands, with 120 query and 166 body parameter declarations. See [STRIX_CLOUD_CONTRACTS.md](STRIX_CLOUD_CONTRACTS.md) and the machine-readable [artifact](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52508396530/artifacts/18138203233).

This completes the declarative cloud command key/request-shape inventory. It does not supply complete response JSON schemas or all HTTP error/retry/pagination semantics; those require `cloud/runner.py` and transport review. No live cloud account operation was executed.


## Complete local viewer HTTP route contract

Pinned `strix/interface/viewer/server.py` has 16 API routes: 8 GET and 8 POST. The complete route/method/request/auth/response/lifecycle mapping is in [STRIX_VIEWER_API.md](STRIX_VIEWER_API.md). Important boundaries:
- Per-process session capability exchanged for a port-specific HttpOnly/SameSite=Strict cookie.
- Email OTP verification separately gates historical run data and report delivery.
- `/api/runs`, `/api/capabilities`, `/api/auth/status` and allowlisted telemetry `/api/event` have limited unauthenticated behavior.
- Agent steering and approval decisions are callback-gated to the TUI/controller.
- Viewer uses HTTP and does not provide built-in TLS; keep loopback-bound or use protected transport. Do not treat it as a general engine REST API.
- Source routes and behavior are mapped; no live OTP relay/report send/steer/approval integration test was executed.


## Complete Strix TUI protocol v3 source contract

The TUI protocol and all 10 command paths are now mapped in [STRIX_TUI_PROTOCOL.md](STRIX_TUI_PROTOCOL.md). This includes framing/handshake, capability negotiation, message types, command payloads/guards, revisioned state and collections, event data shapes, request ID deduplication, resync, size limits and global keybindings.

Protocol v3 uses `hello`/`ready` negotiation, length-prefixed JSON frames, structured command results and revisioned `agents`, `events`, `vulnerabilities` collections. Event types are `chat` and `tool`; event version increments preserve streaming/tool update semantics. This is source-inspected only; no live AEGIS sidecar interoperability test has been run.

## Strix Cloud CLI/API request contract extraction — 2026-12-29

The pinned declarative command table was loaded directly from `strix/interface/cloud/spec.py` and serialized in [cloud-contract run #2](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52508396530), artifact [strix-cloud-contracts](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52508396530/artifacts/18138203233). Full findings and command-group matrix: [STRIX_CLOUD_COMMANDS.md](STRIX_CLOUD_COMMANDS.md).

- **139 CLI commands across 23 groups**: GET 65, POST 43, DELETE 15, PATCH 13, PUT 3; 74 mutations.
- Request-side shape: 45 commands declare 166 body fields (39 required); 26 commands declare 120 query fields (2 required).
- Five binary downloads, three hosted URL handoffs, four wait/poll operations, and four idempotency-key mutations are identified.
- Cloud runner uses `/api/v1`, Bearer tokens, workspace header, 120-second default timeout, JSON request bodies, lowercase query booleans and disabled redirects. Stored tokens are origin-bound.
- Error exit mapping: 0 success, 1 general error, 2 usage, 4 authentication, 5 payment; Ctrl+C 130. HTTP 401/403 are auth errors; 402 is payment-required.
- Idempotent commands are scans start/rerun and schedules create/trigger. The runner uses stable opaque idempotency keys and retries only ambiguous transport or retry-safe 5xx/429/409 outcomes.
- Local source upload requires interactive approval, a reviewed digest or deliberate one-shot `--yes`; source manifests/exclusions are shown, upload destinations are restricted, and ambiguous launch outcomes retain staged uploads for recovery.
- Sensitive command families include chat terminal, credential attachment, asset/test-user mutation, scan launch/retest, issue/fix-PR pushes, connectors/integrations, token/member/webhook management and billing.

The default renderer summarizes credentials without secrets, but JSON mode emits complete credential metadata. AEGIS must redact secrets from logs, shared memory, evidence, telemetry and model context. Hosted billing/install URLs are validated and handed off to a human; payment top-up has explicit non-interactive confirmation.

**Completeness limit:** this is a full extraction of the 139 declarative CLI request definitions, not the managed platform's full server-side OpenAPI contract. Success response schemas, per-endpoint error schemas, object-level authorization, tenant isolation, rate limits, database/external side effects and live API behavior remain unverified. Strix Cloud remains an optional external service, not the local Strix engine API.

## Complete Strix Markdown skill inventory — 2026-12-29

A pinned static extraction completed in [skill inventory run #1](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52509876672), with the full per-document JSON/Markdown artifact at [strix-skill-inventory](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52509876672/artifacts/18138749153). Durable path-by-path inventory: [STRIX_SKILL_INVENTORY.md](STRIX_SKILL_INVENTORY.md).

- 78 built-in skill documents in 11 categories; all have frontmatter name and description.
- 9 top-level operational packs, each with name/description/license/metadata.
- 87 Markdown records total; 283 fenced code blocks; 20 distinct command tokens in code fences; 13 documents with candidate environment-variable names.
- The lexical extractor identifies network/filesystem/process/credential/MCP/state-change language per file. These are broad review flags, not actual execution counts.

**Confirmed stock-image gaps:** the Kubernetes skill references kubectl, but the pinned Dockerfile does not install it and the 932-row image package inventory contains no kubectl. The Nmap package is present (7.993+dfsg-1kali1), but the root version probe fails with `/usr/lib/nmap/nmap: Operation not permitted`. The Dockerfile applies setcap to `$(which nmap)`; the actual binary/capability path needs inspection. The Go version probe also used an invalid `-version` flag; govulncheck reports Go 1.27.5, but the exact Go CLI version probe must be corrected.

This closes the Markdown inventory, not per-skill runtime parity. Each skill still needs tool-registry, dependency, credential, network, filesystem, side-effect, sandbox and approval mapping. Do not claim Kubernetes or Nmap skill parity in the stock sandbox until these gaps are resolved.

## TUI IPC and local viewer contract audit — 2026-12-29

The pinned TUI and viewer surfaces are now mapped in [STRIX_TUI_VIEWER_AUDIT.md](STRIX_TUI_VIEWER_AUDIT.md). The report records protocol v3 capabilities, envelope/state/collection types, IPC transports and limits, command vocabulary, all eight GET and eight POST viewer routes, frontend polling behavior, auth gates, report/approval/steering semantics and residual security risks.

Important controls include a per-process viewer capability, HttpOnly/SameSite session cookie, email-gated history, 0600 local auth record, fail-closed expiry, static/run path traversal guards, approval validation and bounded steering/feedback text. Material residuals: bootstrap token is carried in a URL query, cookie lacks Secure, POST body has no explicit size cap, unauthenticated telemetry endpoint lacks an explicit rate/body cap, and frontend fetchAll can suppress partial endpoint failures. Remote exposure should remain loopback-only unless protected by TLS and a carefully managed bearer link.


## Skill-by-skill dependency inventory

A pinned-source extractor covered all 78 built-in skill Markdown documents and 9 top-level operational skill packs (87 documents total). It found 36 distinct binary/tool references, 71 environment-variable-like uppercase tokens across 27 docs, explicit install commands in 4 docs (11 lines), dependency/prerequisite sections in 29 docs and MCP mentions in 6 docs. The complete per-file inventory and interpretation are in [STRIX_SKILL_DEPENDENCIES.md](STRIX_SKILL_DEPENDENCIES.md) and [JSON artifact](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52511238226/artifacts/18139398154).

Important distinction: tool mentions are not proof of required or bundled executables. The sandbox Dockerfile includes only a subset; cloud CLIs, Kubernetes/Terraform tools, Android ADB, hashcat/john and dirsearch are not explicitly installed by the inspected image definition. Skill execution and optional host/MCP dependencies remain unverified. The extractor is heuristic source inventory, not execution.


### Corrected sandbox package inventory

A later exact-pin build captured 932 resolved Debian/Kali package rows (matching 932 Debian PURLs in the image SBOM). The actual versions include Kali 2026.4, Chromium 156.0.8078.149, Node 24.24.0, npm 12.2.3, Go 1.27.5, Python 3.14.11, ffuf 2.3.0, Nuclei 3.11.1, Subfinder 2.17.0, Naabu 2.7.0, sqlmap 1.10.12, Gospider 1.1.6, Gitleaks 8.30.1, Trivy 0.76.1, Opengrep 1.31.0, Caido 0.56.0 and agent-browser 0.26.0. See [STRIX_IMAGE_SCAN_REPORT.md](STRIX_IMAGE_SCAN_REPORT.md).

Nmap is installed as package 7.993+dfsg-1kali1, but nmap --version fails with Operation not permitted as both the default user and root without additional capabilities. The capability-enabled probe is pending. adb was not found. Do not treat a package being present as proof its binary is usable.

## Runtime environment and tool registry inventory — 2026-12-29

A static AST scan covered 145 Python files and 60 Go files under the pinned Strix package. It found 2 literal reads in central config modules, 26 literal reads outside those modules (21 unique names), 9 dynamic environment-access sites, 6 Go environment references (4 unique runtime names; 2 test references), 47 decorated tool-function definitions, 48 factory-call sites, 10 TUI controller command mappings and 16 viewer API route literals. Full source map: [STRIX_RUNTIME_SURFACE.md](STRIX_RUNTIME_SURFACE.md), [artifact](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52512022932/artifacts/18141500615).

The 44-entry native base tool tuple is only one part of the effective tool set. Root/child lifecycle tools, interactive wait_for_user, globally registered/per-run extras, SDK Filesystem/Shell capabilities, provider-specific CustomTool conversion, selection callbacks and coverage/proxy toggles change the actual registry. Full preservation requirements: [STRIX_AGENT_TOOL_REGISTRY.md](STRIX_AGENT_TOOL_REGISTRY.md).

High-sensitivity direct env reads include STRIX_API_TOKEN and MPPX_STRIPE_SECRET_KEY; MCP config interpolation is dynamic. AEGIS must keep these values out of shared memory/logs/evidence. The scan is static and does not capture every third-party SDK or subprocess-inherited environment variable.
