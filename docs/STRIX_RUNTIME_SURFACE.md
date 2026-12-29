# Strix Runtime Environment, Tool and Local-Surface Inventory

**Source pin:** usestrix/strix@1435efc26a73d0fcf7f8f2e572c610980716d71d  
**Extraction workflow:** [runtime surface run #3](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52512022932)  
**Machine-readable artifact:** [strix-runtime-surface](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52512022932/artifacts/18141500615)

## Extracted source totals

| Surface | Result |
|---|---:|
| Python files scanned under strix/ | 145 |
| Go files scanned under strix/ | 60 |
| Literal env reads in central config modules | 2 reads, 1 unique name |
| Literal env reads outside central config modules | 26 reads, 21 unique names |
| Dynamic env access sites | 9 |
| Go env reads | 6 source references, 4 unique names (2 references are in tests) |
| Tool decorator/factory candidates | 95 (47 unique decorated functions + 48 factory-call sites) |
| TUI controller command handlers | 10 |
| Viewer API route literals | 16 |
| Python parse errors | 0 |

This is a static AST/regex inventory. It does not prove runtime activation or enumerate values loaded indirectly from configuration, process inheritance, MCP environment maps, or dynamic key lookups.

## Literal environment reads

### Central config module

| Variable | Source | Notes |
|---|---|---|
| OPENAI_BASE_URL | strix/config/models.py:635, 802 | Provider/base URL override; both getenv and direct environ access |

### Direct reads outside central config modules

| Variable | Source | Purpose / handling |
|---|---|---|
| STRIX_MCP_CONFIG | strix/interface/cli_args.py:356 | External MCP configuration path/input |
| STRIX_MCP_ONLY | strix/interface/cli_args.py:376 | MCP connection allowlist filter |
| STRIX_MCP_EXCLUDE | strix/interface/cli_args.py:378 | MCP connection exclusion filter |
| TERM | strix/interface/cli_args.py:459 | Terminal capability/context |
| MPPX_STRIPE_PAYMENT_METHOD | strix/interface/cloud/billing.py:158 | Payment method selection |
| MPPX_ACCOUNT | strix/interface/cloud/billing.py:574 | Payment account selector |
| MPPX_STRIPE_SECRET_KEY | strix/interface/cloud/billing.py:574 | Stripe/payment secret; treat as high-sensitivity |
| STRIX_WORKSPACE_ID | strix/interface/cloud/http.py:79 | Workspace binding header |
| STRIX_API_TOKEN | strix/interface/cloud/http.py:82, 109, 124, 209; cloud/session.py:51; cloud/workspaces.py:101 | Strix Cloud Bearer token; secret |
| STRIX_APP_URL | strix/interface/cloud/http.py:106 | Cloud platform origin |
| STRIX_NO_UPDATE_CHECK | strix/interface/update_check.py:49 | Disable update checks |
| STRIX_SANDBOX_MEM_LIMIT | strix/runtime/docker_client.py:101 | Docker sandbox memory cap |
| STRIX_SANDBOX_SHM_SIZE | strix/runtime/docker_client.py:105 | Docker sandbox shared-memory cap |
| STRIX_SANDBOX_CPUS | strix/runtime/docker_client.py:109 | Docker sandbox CPU cap |
| STRIX_SANDBOX_PIDS_LIMIT | strix/runtime/docker_client.py:116 | Docker sandbox process limit |
| STRIX_SANDBOX_LOG_MAX_SIZE | strix/runtime/docker_client.py:132 | Container log rotation size |
| STRIX_SANDBOX_LOG_MAX_FILE | strix/runtime/docker_client.py:135 | Container log rotation count |
| STRIX_RUN_ID | strix/runtime/docker_client.py:143 | Run identity passed into sandbox |
| STRIX_RUN_TYPE | strix/runtime/docker_client.py:150 | Run type passed into sandbox |
| STRIX_DEBUG | strix/telemetry/logging.py:135 | Debug logging toggle |
| STRIX_CAIDO_URL | strix/tools/proxy/caido_api.py:57 | Caido proxy endpoint |

### Go TUI environment reads

| Variable | Source | Purpose |
|---|---|---|
| STRIX_VERSION | strix/interface/tui/cmd/strix-tui/main.go:13 | TUI version |
| STRIX_TUI_FD | strix/interface/tui/internal/app/client.go:68 | POSIX inherited IPC file descriptor |
| STRIX_TUI_ADDR | strix/interface/tui/internal/app/client.go:73 | Windows loopback IPC address |
| STRIX_TUI_TOKEN | strix/interface/tui/internal/app/client.go:74 | Windows loopback IPC authentication token |

The two additional Go references are test code. Do not treat test-only reads as runtime configuration.

### Dynamic environment access sites

| Source | Line | Review requirement |
|---|---:|---|
| strix/config/loader.py | 88–89 | Iterates environment entries to apply dynamic config overrides; map config field names to accepted env names. |
| strix/interface/cli_args.py | 368 | Dynamic CLI environment key lookup; inspect all parser declarations and precedence. |
| strix/interface/update_check.py | 50 | Dynamic update-check environment lookup. |
| strix/runtime/docker_client.py | 60, 75 | Docker runtime host/config environment lookup; map accepted Docker variables and precedence. |
| strix/skills/__init__.py | 73 | Dynamic skill-directory/environment lookup. |
| strix/tools/mcp/loader.py | 41, 70 | MCP configuration environment interpolation; treat referenced values as secrets when configured. |

Dynamic access means the 21 literal names above are not the complete environment-variable surface. The accepted names/precedence for each dynamic lookup must be documented from its caller and configuration schema.

## Tool registry candidates

The AST scan found 47 distinct decorated tool functions and 48 FunctionTool/factory call sites. These are not all registered in every agent. The exact native base tuple contains 44 tools; lifecycle, interactive, registered extras, per-run extras, SDK Filesystem/Shell tools, provider conversion and tool-selection callbacks change the effective set. See [STRIX_AGENT_TOOL_REGISTRY.md](STRIX_AGENT_TOOL_REGISTRY.md) for the 44 base tools, lifecycle additions, wrappers, action approvals, MCP dispatch and preservation requirements.

## TUI and viewer source surface

The static inventory found 10 controller command-handler mappings and 16 viewer API route literals. The command map includes setup.add_target, setup.set_instruction, setup.start, setup.confirm_mount, agent.send_message, approval.decide, agent.stop, viewer.open, app.quit and the internal pending approval query. The viewer route list is mapped in [STRIX_TUI_VIEWER_AUDIT.md](STRIX_TUI_VIEWER_AUDIT.md).

## Security and integration implications

- Keep MPPX_STRIPE_SECRET_KEY and STRIX_API_TOKEN in isolated secret stores; never place them in agent shared memory, prompts, logs or evidence.
- Treat STRIX_MCP_CONFIG and dynamic MCP environment interpolation as secret-bearing configuration; do not dump resolved MCP config to logs.
- Enforce sandbox memory/CPU/PID/log caps as policy-controlled settings and record the effective values per run.
- Preserve STRIX_TUI_FD/ADDR/TOKEN transport behavior; do not turn the local IPC channel into an unauthenticated network API.
- Preserve STRIX_RUN_ID/RUN_TYPE propagation for run correlation and audit.
- Validate STRIX_APP_URL origin binding before attaching STRIX_API_TOKEN.
- Audit every dynamic environment lookup and the complete config precedence chain before claiming that all environment variables have been inventoried.

## Completeness limits

This report covers literal Python/Go environment access sites and several dynamic access sites. It does not enumerate every environment variable consumed by third-party SDKs, subprocesses, Docker daemon configuration, model-provider libraries, optional plugins, external MCP servers or code loaded outside strix/. Those remain in scope for Phase 0.
