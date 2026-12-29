# Strix source audit

**Repository:** https://github.com/usestrix/strix  
**Branch reviewed:** `main`  
**Package version observed:** `1.8.1` in `pyproject.toml`  
**Review type:** repository-tree inventory, README/docs/packaging review, and targeted source inspection.  
**Status:** preliminary source audit; not yet a line-by-line audit of all modules or a runtime compatibility test.

## Verified architecture and capabilities

Strix is a Python 3.12+ application distributed as the `strix-agent` package with a `strix` CLI entry point. It uses the OpenAI Agents SDK and LiteLLM/provider integrations, Pydantic configuration, Docker-based execution sandboxes, MCP tool connections, skills, and a local viewer/reporting interface. Its repository also contains a Go-based TUI sidecar and a Vite/React viewer frontend.

The upstream README identifies these capabilities:
- Autonomous application security testing and penetration testing.
- Multi-agent collaboration and orchestration.
- Vulnerability validation and proof-of-concept generation.
- CLI workflows, remediation guidance, auto-fix capabilities, and reporting.
- CI/CD and GitHub Actions integration.

The source tree and targeted code inspection confirm dedicated modules for:
- Agent factory, prompts, scope guidance, core runner, agent processes, sessions, execution and action approvals.
- Tool packages for browser automation, shell, proxy/Caido, MCP, code patching, coverage, reporting, threat modeling, notes, skills, and operator handoff.
- MCP connection registry with per-run shared sessions, deferred discovery, and tool dispatch.
- Docker sandbox runtime, backend/session management, and configurable container resources/networking.
- LLM/provider configuration, request logging, context budgeting, retry/failure handling, and model/provider settings.
- Reports, SARIF output, PDF generation, deduplication, usage/cost tracking, and run history.
- CLI, interactive mode, TUI, live viewer, auth, and report UI.
- Security skills covering application/API testing, source-code analysis, OWASP testing, vulnerability classes, reconnaissance, cloud technologies, and tool usage.
- CI workflows and test coverage across execution, approvals, agent processes, MCP, Docker, proxy, CLI, reporting, viewer, and LLM behavior.

## Source areas inventoried

Top-level areas include `containers/`, `docs/`, `scripts/`, `skills/`, `strix/`, and `tests/`. Important source packages include `strix/agents/`, `strix/config/`, `strix/core/`, `strix/interface/`, `strix/llm/`, `strix/report/`, `strix/runtime/`, and `strix/tools/`.

Targeted files inspected include `README.md`, `pyproject.toml`, `LICENSE`, `strix/tools/mcp/registry.py`, and `strix/runtime/docker_client.py`; repository paths also identify the CLI, runner, agent factory, configuration, report writer, tests, container entrypoint, viewer and TUI.

## Important integration implications

1. Strix's public integration surface is currently centered on its CLI/runtime and per-run execution model; do not assume a stable general-purpose remote REST API exists without endpoint-level verification.
2. Preserve its CLI flags, configuration, skills, agent execution lifecycle, approval semantics, viewer/TUI workflows, and output artifacts.
3. The Docker sandbox is a core runtime boundary. AEGIS must not weaken its container configuration or flatten its sandbox into the API container.
4. MCP is a dynamic tool-connection subsystem, not just a list of static tools. Preserve per-run registry/session semantics and tool authorization.
5. The viewer and TUI are original product interfaces. The AEGIS dashboard may embed/link/aggregate them initially rather than replacing their functionality.
6. Strix's upstream README describes both open-source and cloud/enterprise offerings. AEGIS can preserve only functionality available in the public repository and properly licensed dependencies; hosted proprietary services are not assumed to be included.

## Audit gaps / next inspection

- Trace CLI argument parsing through scan setup, runner, session persistence, and process lifecycle.
- Enumerate every built-in tool, skill, and supported MCP transport/configuration.
- Inspect all approval types, patch application behavior, and safe-mode/scope boundaries.
- Map viewer routes, authentication, live event protocol, and report formats.
- Review cloud-facing code paths and clearly separate public self-hosted OSS functionality from hosted/proprietary integrations.
- Run the upstream test suite and container build in an isolated environment, recording commit SHA and toolchain.
- Build a complete feature-by-feature compatibility matrix with evidence links to source files/tests.

## Current AEGIS status

No Strix code has been copied, modified, or embedded in AEGIS. No Strix adapter has been implemented or tested. All capabilities above are **audited/identified**, not yet preserved by AEGIS.
