# Strix source-level inventory

**Pinned upstream snapshot:** `usestrix/strix` at `1435efc26a73d0fcf7f8f2e572c610980716d71d`  
**Package version observed:** `1.8.1` in `pyproject.toml`  
**Inventory basis:** recursive Git tree, package/dependency metadata, CLI/agent/tool/MCP/runtime source reads, and selected tests.  
**Important:** this is a detailed source map, not a claim that all execution paths or optional integrations have passed runtime tests.

## Repository composition and core dependencies

- Python 3.12+ package, console entrypoint `strix = strix.interface.main:main`.
- Go 1.24 TUI sidecar under `strix/interface/tui/`.
- Vite/React live viewer under `strix/interface/viewer/frontend/`, with built static assets included in the Python package.
- Agent SDK: `openai-agents[litellm]`; direct OpenAI SDK and LiteLLM; Pydantic/Pydantic Settings.
- Runtime: Docker SDK and custom sandbox client; Caido SDK for proxy functionality.
- Reporting: ReportLab, pypdf, Pygments; CVSS library.
- Other dependencies include requests, Google auth, boto3, cryptography, PyYAML and Rich.
- Tests: pytest + pytest-asyncio; Ruff, mypy, Pyright, Bandit and pre-commit in development tooling.

Pinned dependencies are in `pyproject.toml` and `uv.lock`. AEGIS should pin Strix releases/commit and invoke the native package/runtime rather than importing internal modules as a long-lived ABI.

## CLI and TUI

### CLI entrypoint and top-level scan options

- Entrypoint: `pyproject.toml [project.scripts]`, `strix/interface/main.py:main`.
- Argument parser: `strix/interface/cli_args.py` (593 lines).
- Execution dispatch: `strix/interface/cli.py:run_cli`.
- Cloud/platform CLI: `strix/interface/platform_cli.py`, `strix/interface/cloud/`.

Source-defined top-level options include:
- `-v/--version`, `--update`.
- `-t/--target` (repeatable), `--target-list`.
- `--instruction`, `--instruction-file`.
- `--skills`, `--skills-dir`.
- `--workspace-file`.
- `-n/--non-interactive`, `--fail-on`.
- `-m/--scan-mode` (`quick|standard|deep`), `--scope-mode` (`auto|diff|full`), `--diff-base`.
- `--config`, `--mcp-config`, `--mcp-server`, `--mcp-exclude`.
- `--max-budget/--max-budget-usd`, `--max-turns`.
- `-r/--resume` with optional run name.
- Additional options beyond this excerpt must be fully transcribed from the complete parser before AEGIS can claim CLI parity.

Cloud/platform operations are implemented separately in `platform_cli.py` (login/status/logout/device flow, workspace and scope selection, cloud scan/session operations and related billing/payment/session helpers). These call Strix-hosted APIs and are not equivalent to self-hosted OSS runtime features. AEGIS must distinguish open-source local execution from managed cloud services.

### TUI

- Go Bubble Tea sidecar: `strix/interface/tui/cmd/strix-tui/main.go`, `internal/app/`, `internal/protocol/protocol.go`, `internal/render/`.
- Python bridge/backend: `strix/interface/tui/backend/`, `runtime.py`, `sidecar.py`, `live_view.py`, `history.py`, `approval_history.py`.
- TUI panels cover scan/session state, agent graph, approvals, findings/vulnerability reports, MCP, proxy, coverage, threat model, todo/notes, terminal, code/file edit, image, report, and tool output renderers.

This is a terminal UI protocol and panel workflow, not an independent second scanning engine. Preserve its protocol and native operation until the AEGIS dashboard has demonstrated equivalent controls and event rendering.

## Agent runtime and orchestration

- Agent construction: `strix/agents/factory.py` (`build_strix_agent`, `make_child_factory`, dynamic `register_agent_tools`).
- Prompts and skill rendering: `strix/agents/prompt.py`.
- Scan lifecycle: `strix/core/runner.py:run_strix_scan`.
- Agent processes, coordination and sessions: `strix/core/agents.py`, `strix/core/sessions.py`, `strix/tools/agents_graph/tools.py`.
- Execution interface: `strix/interface/cli.py`, `scan_setup.py`, `interactive.py`.
- Native run state and artifacts: `strix/core/paths.py`, `strix/tools/output_store.py`, `strix/report/state.py`.

Factory's base toolset includes:
`think`, `load_skill`, todo create/list/update/mark-done/mark-pending/delete, note create/list/get/update/delete, `register_test_object`, coverage record/update/list, threat-model get/save/amend, `web_search`, `web_get_contents`, vulnerability report create/update/delete/list/get, dependency report create, proxy request list/view/repeat, sitemap list/view, scope rules, MCP list/search/schema/describe/call, agent graph view/message/wait/create/stop. Root and child agents receive distinct finish tools. Sandbox Shell and Filesystem capabilities are attached separately. Optional/extra agent tools can be registered before agent construction.

Do not treat the static toolset as the complete security-tool inventory: many security executables are available inside the sandbox terminal and selected by skills/tooling guidance. Tool names and runtime availability must be verified from the container image and tool invocation traces.

## Security tools and capabilities

### Host-side function tools (factory + tool modules)

| Family | Implementations |
|---|---|
| Agent graph/orchestration | `strix/tools/agents_graph/tools.py`: `view_agent_graph`, `send_message_to_agent`, `wait_for_agents`, `create_agent`, `agent_finish`, `stop_agent` |
| Coverage ledger | `strix/tools/coverage/tools.py`: `record_coverage`, `update_coverage`, `list_coverage` |
| Lifecycle | `strix/tools/finish/tool.py`: `finish_scan`; `strix/tools/wait_for_user/tool.py`: `wait_for_user` |
| Skills | `strix/tools/load_skill/tool.py`: `load_skill` |
| MCP | `strix/tools/mcp/agent_tools.py`: `list_mcps`, `describe_mcp`, `search_mcp_tools`, `get_mcp_tool_schema`, `call_mcp` |
| Notes | `strix/tools/notes/tools.py`: create/list/get/update/delete |
| Proxy/Caido | `strix/tools/proxy/tools.py`: `list_requests`, `view_request`, `repeat_request`, `list_sitemap`, `view_sitemap_entry`, `scope_rules` |
| Reporting | `strix/tools/reporting/tool.py`: vulnerability/dependency report creation, update/delete/list/get; validation, dedupe and CVSS logic |
| Test objects | `strix/tools/test_objects/tools.py`: `register_test_object` and state persistence |
| Thinking | `strix/tools/thinking/tool.py`: `think` |
| Threat model | `strix/tools/threat_model/tools.py`: get/save/amend |
| Todo | `strix/tools/todo/tools.py`: create/list/update/mark-done/mark-pending/delete |
| Web research | `strix/tools/web_search/tool.py`: `web_search`, `web_get_contents` |
| Sandbox-native | OpenAI Agents SDK Shell + Filesystem capabilities configured in `strix/agents/factory.py`; security CLI binaries in the container image |

### Security executables / skills

Skills in `strix/skills/tooling/` document operational workflows for Agent Browser, ffuf, httpx, Hurl, Hypothesis, Katana, Naabu, Nmap, Nuclei, OpenGrep, Python, sqlmap and Subfinder. The Docker image and PATH determine actual executable availability. This list is the skills-documented toolset, not an exhaustive list of every binary installed in the container; verify with image package inventory and runtime probes.

## Skills and configuration

- Built-in skill documents: `strix/skills/` (analysis, cloud, coordination, custom, frameworks, protocols, reconnaissance, scan modes, technologies, tooling, vulnerabilities).
- User skill extension: `--skills-dir`, `STRIX_SKILLS_DIR`, and user config.
- Skill loader: `strix/tools/load_skill/tool.py`, prompt construction in `strix/agents/prompt.py`.
- Skill docs include vulnerability-specific guidance (IDOR, SSRF, SQLi, XSS, RCE, XXE, SSTI, request smuggling, auth/JWT, business logic, etc.), scan modes, frameworks, cloud and tool use.
- The repository also has top-level operational SKILL.md packs in `skills/` (CLI pentest, CI scanning, code review, remediation, managed platform workflows). These are operator/agent instruction packs and must not be confused with runtime built-in skills.

AEGIS strategy: mount/ship the native skill directories intact and pass user-selected skills through the native CLI/config. AEGIS must not paraphrase skills into a smaller replacement set.

## MCP integrations

- Config schema: `strix/tools/mcp/config.py`.
- Loader and run filtering: `strix/tools/mcp/loader.py`.
- Transport construction/auth: `strix/tools/mcp/client.py`, `auth.py`, `session.py`.
- Connection lifecycle/catalog/reconnect: `strix/tools/mcp/registry.py`.
- Agent-facing MCP functions: `strix/tools/mcp/agent_tools.py`.
- Runner wiring: `strix/core/runner.py`.

MCP supports configured stdio and HTTP transports through SDK server classes; authentication headers and connection health/session management are implemented. Preserve per-run connection selection, allow/exclude filters, auth, tool schema discovery, dispatch, reconnect and failure reporting. Never flatten dynamic MCP tools into a static AEGIS tool list.

## Browser, proxy and traffic

- Browser: browser capability and Agent Browser tooling in container; screenshot/image tool renderer and browser skills.
- Proxy/Caido: `strix/tools/proxy/caido_api.py`, `strix/tools/proxy/tools.py`, `strix/runtime/caido_bootstrap.py`, `caido_handle.py`.
- Request/sitemap views and safe replay are exposed to agents and TUI/viewer.
- Proxy integration is Caido-centric; do not claim a general-purpose built-in MITM proxy equivalent to ARTEX without further code verification.

AEGIS strategy: leave Strix's browser/proxy lifecycle native. Aggregate request references and evidence metadata, not raw proxy control, until an adapter protocol has been tested.

## Code analysis and vulnerability validation

- White-box and repository target support: CLI target parsing and scan setup, `strix/core/runner.py`, source-aware skills, diff-scope options.
- Dependency vulnerability reporting: `create_dependency_report` in `strix/tools/reporting/tool.py`.
- Finding validation and report data validation: `strix/tools/reporting/tool.py` includes required-field validation, CVE/CWE parsing, CVSS calculation, code-location validation, HTTP exchange reference validation, duplicate checks, update-class checks, remediation/fix-verification fields.
- Vulnerability PoC and evidence fields are represented in report artifacts. Validation is agent-assisted and should not be mistaken for deterministic proof in every class; AEGIS must retain confidence, evidence and counterevidence.
- Remediation/patch tools: `strix/tools/apply_patch/` and skills packs; exact authorization and file-change behavior requires dedicated tests.

## Docker sandbox and execution

- Backend registry: `strix/runtime/backends.py` (Docker default; downstream custom backend registration hook).
- Docker connection: `strix/runtime/docker_connection.py`.
- Custom Docker client: `strix/runtime/docker_client.py`.
- Session lifecycle: `strix/runtime/session_manager.py`, `deferred_session.py`, `status.py`.
- Container image and entrypoint: `containers/Dockerfile`, `containers/docker-entrypoint.sh`.
- CLI environment checks: `strix/interface/environment.py`.

The source describes a manifest-driven sandbox session, Docker resource/network setup, exposed ports, bind mounts, host gateway, and session cleanup. AEGIS must use the Strix runtime boundary, not run its shell/browser tools inside the AEGIS API container. The backend registry currently identifies Docker as the built-in backend; custom backends are downstream extension points, not built-in parity targets.

## Reporting, viewer and persistence

- Reports/artifacts: `strix/report/writer.py`, `runs.py`, `state.py`, `usage.py`, `pricing.py`, `dedupe.py`, `sarif.py`, `coverage.py`.
- Viewer server/auth/CLI/PDF/transcript: `strix/interface/viewer/`.
- Viewer frontend: `strix/interface/viewer/frontend/`; bundled static build under `static/`.
- Run/session/output persistence: `strix/core/`, `strix/tools/output_store.py`.
- Formats include Markdown, JSON, CSV and SARIF; PDF generation is part of viewer/report path.

Keep original report directory layout and artifact formats. AEGIS may add a unified report but must link to, retain and export native Strix artifacts.

## LLM integrations

- SDK/provider setup: `strix/core/runner.py`, `strix/interface/scan_setup.py`, `strix/agents/factory.py`.
- LiteLLM + OpenAI Agents SDK dependencies declared in `pyproject.toml`.
- Azure AI helper: `strix/llm/azure_ai.py`.
- Model retry/provider errors, request logging, context budgeting and compaction: `strix/llm/`, `strix/core/sessions.py`.
- Configuration and CLI model selection: `strix/config/`, `strix/interface/cli_args.py`.

The package supports provider abstraction through LiteLLM and SDK model configuration. Exact provider/model-specific support, environment variable names, tool-call/vision/streaming compatibility and fallback rules require a provider matrix from config and runtime source; do not assume all LiteLLM providers support identical capabilities.

## CI/CD, configuration and deployment

- Workflows: `.github/workflows/ci.yml`, `binary.yml`, `build-release.yml`, `workflows.yml`.
- Container: `containers/Dockerfile`, build scripts and install scripts under `scripts/`.
- Package/dependencies: `pyproject.toml`, `uv.lock`, `strix.spec`.
- Config: `strix/config/`, `strix/utils/secret_files.py`, user JSON config, MCP config.
- CI security scanning skill: top-level `skills/ci-security-scanning-with-strix/SKILL.md`.

Self-hosted OSS execution requires Docker and a supported LLM configuration. Hosted Strix cloud CLI/API workflows, billing, cloud session and team features are not to be represented as included self-hosted capabilities unless license/availability is confirmed.

## Dependency and independent-operation assessment

| Subsystem | Major dependency boundary | AEGIS strategy | Can remain independent? | Required verification / blocker |
|---|---|---|---|---|
| CLI/TUI | Python package, Go TUI sidecar, SDK protocol | Spawn native CLI/TUI or embed via link/deep link | Yes | Exact flags, exit codes, resume and TUI protocol tests |
| Agent runtime | OpenAI Agents SDK, Pydantic, LiteLLM, native run state | Native worker process and lifecycle wrapper | Yes | Event extraction, child agent lifecycle, stop/resume tests |
| Tool registry | Python function tools + SDK Shell/Filesystem | Capability discovery/export; preserve native tool names and schemas | Yes | Registry snapshot and invocation contract tests |
| Security binaries | Container image packages and skills | Keep inside Strix sandbox; surface only approved task metadata | Yes | Image SBOM and tool presence/version probes |
| Skills | Built-in Markdown and user extension directories | Mount and pass through original skills | Yes | Full skills inventory and skill resolution tests |
| MCP | MCP SDK, stdio/HTTP transport, auth/session | Preserve dynamic per-run registry | Yes | Transport/auth/reconnect/filter/schema tests |
| Browser/proxy | Browser capability, Caido SDK/service | Native runtime; evidence references into AEGIS | Yes | Browser lifecycle, Caido API, scope/replay tests |
| Code analysis | Local/git source mounts, diff scope, tooling skills | Native scan options and source bundle | Yes | Multi-target, path isolation, diff-scope tests |
| Sandbox | Docker Engine/SDK, agent SDK sandbox | Separate worker network and daemon boundary | Yes | Isolation, cleanup, resource/network and mount tests |
| Reporting/viewer | ReportLab, Pygments, Vite/React bundle | Preserve native artifacts; add AEGIS aggregation | Yes | PDF/SARIF/CSV/Markdown and viewer auth tests |
| LLM | OpenAI Agents SDK, LiteLLM, provider-specific adapters | Native provider config for Strix; separate AEGIS gateway | Yes | Provider capability matrix and failure-mode tests |
| CI/CD | GitHub Actions and pipeline scripts | Invoke native CLI with pinned image and scope | Yes | Pipeline exit semantics, SARIF and diff tests |

## Remaining source audit tasks

- Extract every CLI option (including later parser lines), cloud subcommand and config key into machine-readable inventories.
- Enumerate complete runtime agent topology and every SDK-provided Shell/Filesystem/Browser tool exposed by version.
- Inventory every installed container binary with versions and map each to a skill/tool call.
- Inspect all built-in and top-level skill documents for dependencies, configuration and operational semantics.
- Trace patch/remediation approval and rollback paths.
- Extract provider/model compatibility and environment variable matrix.
- Inspect viewer routes/events/auth and TUI protocol messages.
- Run upstream pytest, image build and end-to-end tests in isolated CI; no runtime tests were run during this static pass.


## Exact Strix built-in skill inventory (tree-derived)

The following Markdown files exist under `strix/skills/` in the pinned snapshot. This is a path inventory; each document still needs individual content/dependency/configuration review before it can be considered audited.

- **analysis:** `counterevidence`, `fix_verification`, `severity_calibration`, `source_aware_discovery`
- **cloud:** `aws`, `azure`, `gcp`, `kubernetes`
- **coordination:** `root_agent`, `source_aware_whitebox`
- **custom:** `api_spec_testing`, `dependency_cve_scanning`, `npx_confusion`, `source_aware_sast`
- **frameworks:** `django`, `fastapi`, `nestjs`, `nextjs`, `springboot`
- **protocols:** `graphql`, `oauth`
- **reconnaissance:** `asset_discovery`, `infrastructure_lifecycle`, `internal_network`
- **scan_modes:** `deep`, `diff`, `quick`, `standard`
- **technologies:** `active_directory`, `auth0`, `electron_desktop_apps`, `firebase`, `grafana_prometheus`, `llm_applications`, `supabase`
- **tooling:** `agent_browser`, `ffuf`, `httpx`, `hurl`, `hypothesis`, `katana`, `naabu`, `nmap`, `nuclei`, `opengrep`, `python`, `sqlmap`, `subfinder`
- **vulnerabilities:** `agentic_system_security`, `argument_injection`, `authentication_jwt`, `broken_function_level_authorization`, `browser_security`, `business_logic`, `csrf`, `header_injection`, `http_request_smuggling`, `idor`, `information_disclosure`, `insecure_deserialization`, `insecure_file_uploads`, `llm_prompt_injection`, `mass_assignment`, `nosql_injection`, `open_redirect`, `path_traversal_lfi_rfi`, `prototype_pollution`, `query_language_injection`, `race_conditions`, `rce`, `semantic_confusion`, `sql_injection`, `ssrf`, `ssti`, `subdomain_takeover`, `weak_password_detection`, `xss`, `xxe`

There are also top-level operational skill packs under `skills/`: `api-security-testing`, `application-security-testing`, `ci-security-scanning-with-strix`, `find-security-vulnerabilities-in-code`, `fix-security-vulnerabilities-with-strix`, `managed-pentesting-with-strix`, `owasp-top-10-testing`, `penetration-testing-with-strix`, and `web-app-penetration-testing`. These are separate from built-in runtime skills.

## Strix base function-tool names

The factory's `_BASE_TOOLS` tuple currently wires the following names (in addition to separately attached SDK Shell/Filesystem capabilities and root/child finish tools):

`think`, `load_skill`, `create_todo`, `list_todos`, `update_todo`, `mark_todo_done`, `mark_todo_pending`, `delete_todo`, `create_note`, `list_notes`, `get_note`, `update_note`, `delete_note`, `register_test_object`, `record_coverage`, `update_coverage`, `list_coverage`, `get_threat_model`, `save_threat_model`, `amend_threat_model`, `web_search`, `web_get_contents`, `create_vulnerability_report`, `create_dependency_report`, `update_vulnerability_report`, `delete_vulnerability_report`, `list_reports`, `get_report`, `list_requests`, `view_request`, `repeat_request`, `list_sitemap`, `view_sitemap_entry`, `scope_rules`, `list_mcps`, `search_mcp_tools`, `get_mcp_tool_schema`, `describe_mcp`, `call_mcp`, `view_agent_graph`, `send_message_to_agent`, `wait_for_agents`, `create_agent`, `stop_agent`.

The tuple is a factory-level baseline, not the entire tool universe: dynamic MCP tools, extra registered tools, SDK sandbox capabilities and container executables must be tracked separately.


## Strix TUI protocol and keyboard interaction inventory

- Python protocol: `strix/interface/tui/backend/protocol.py`, protocol version **3**; capabilities include state revisions, collection deltas, structured command errors, agents collection and action approvals.
- Go protocol types: `strix/interface/tui/internal/protocol/protocol.go`; message envelope, agent, connection, event, hello, approval, snapshot, state update, collection bootstrap/operation/delta, command error and command result.
- Backend/controller: `strix/interface/tui/backend/controller.py`, `server.py`, `live_view.py`, `projection.py`, `messages.py`.
- Sidecar and lifecycle: `strix/interface/tui/sidecar.py`, `runtime.py`, `history.py`, `approval_history.py`.
- Main key handling in `internal/app/update.go`: F1 help; Ctrl+C/Ctrl+Q quit; Ctrl+O open/attach action; Tab/Shift+Tab focus; Esc back/cancel; Up/Down selection/history; Enter/Space activate; PgUp/PgDn, Home/End scroll/navigation; mouse wheel and click handling. Context-specific overlays also handle Esc, left/right, Tab/Shift+Tab, Enter, C, Up/Down and paging.
- Rendered panels/components include agents graph, approvals, chat, scan status, findings/vulnerability reports, MCP, proxy, coverage, threat model, todo, notes, terminal, code/file edits, image, report list, and tool-specific output renderers.

The key inventory above is source-derived from the main update loop, not a full keyboard map for every overlay. Each overlay's update handler and the JSON command/event names must be mapped and contract-tested before AEGIS can claim TUI parity.

## Strix viewer route and auth audit status

Viewer server implementation is `strix/interface/viewer/server.py` (678 lines), with authentication in `auth.py`, CLI in `cli.py`, transcript/PDF support in adjacent modules, and frontend event types in `frontend/src/types/events.ts`. A simple decorator scan did not identify route declarations; the server appears to assemble its HTTP routes through another registration mechanism. Therefore route enumeration must inspect the full server construction and route table at runtime. Do not infer the viewer API from React fetch calls alone.
