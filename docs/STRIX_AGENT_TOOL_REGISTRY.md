# Strix Agent Tool Registry and Execution Semantics

**Source pin:** usestrix/strix@1435efc26a73d0fcf7f8f2e572c610980716d71d  
**Primary source:** strix/agents/factory.py  
**Related source:** strix/core/action_approvals.py, strix/tools/mcp/*, strix/tools/agents_graph/*, strix/tools/proxy/*, strix/tools/reporting/*, strix/tools/coverage/*, strix/tools/wait_for_user/*

## Native base tool set

The pinned factory declares **44 base tools** in _BASE_TOOLS. They are not the complete runtime tool universe.

| Family | Native tools |
|---|---|
| Reasoning and skill loading | think, load_skill |
| TODO management | create_todo, list_todos, update_todo, mark_todo_done, mark_todo_pending, delete_todo |
| Notes | create_note, list_notes, get_note, update_note, delete_note |
| Test objects and coverage | register_test_object, record_coverage, update_coverage, list_coverage |
| Threat model | get_threat_model, save_threat_model, amend_threat_model |
| Web research | web_search, web_get_contents |
| Vulnerability/dependency reporting | create_vulnerability_report, create_dependency_report, update_vulnerability_report, delete_vulnerability_report, list_reports, get_report |
| Caido proxy and sitemap | list_requests, view_request, repeat_request, list_sitemap, view_sitemap_entry, scope_rules |
| MCP management/dispatch | list_mcps, search_mcp_tools, get_mcp_tool_schema, describe_mcp, call_mcp |
| Agent graph and delegation | view_agent_graph, send_message_to_agent, wait_for_agents, create_agent, stop_agent |

The native base tuple is configured with both code-owned and runtime-selected capabilities. It must not be replaced by a flattened list of names.

## Additional lifecycle and interactive tools

- Root agent receives the configured finish tool (normally finish_scan).
- Child agents receive agent_finish.
- Interactive runs additionally receive wait_for_user, which parks the agent until user input.
- Extra tools can be registered globally with register_agent_tools; registered tools are added to root and child agents built afterwards.
- A per-build extra_tools list adds run-specific tools.
- A select_tools callback can filter or replace the assembled set.
- report_tool can replace create_vulnerability_report; finish_tool can replace finish_scan.
- coverage_tools=false removes the coverage tool family and edits the finish-scan instructions.
- proxy_tools=false removes the Caido proxy/sitemap family.
- effort_levels changes the create_agent effort schema.
- supports_images=false disables the SDK view_image capability.

The SDK Filesystem and Shell capabilities also configure native tools dynamically. These capabilities are not represented by the 44-entry _BASE_TOOLS tuple. Filesystem custom tools include apply_patch; shell tools include exec_command and write_stdin, with SDK-specific session/PTY behavior.

## Tool wrappers and execution controls

The factory applies several wrappers at build time:

1. **Result bounding:** string results and tool errors are bounded using configured maximum lines/bytes; overflow can be stored separately rather than passed unbounded into model history.
2. **Argument coercion:** tool JSON schemas are inspected; stringified arrays/objects are decoded where required. Nullish coercion is limited to query-style tools (list/search/view/get prefixes), not write tools.
3. **Schema strictness:** strict JSON schema can be disabled for provider routes that do not support it; copies are used so shared tool singletons retain declared settings.
4. **Error-as-result:** tool exceptions are caught, bounded and returned to the model as error text. Validation and manifest-path errors have specialized messages.
5. **Patch approval:** apply_patch calls check_action before the underlying tool.
6. **Shell approval:** exec_command calls check_action before execution; write_stdin calls it when sending non-empty input to a running process.
7. **Shell output controls:** max_output_tokens is clamped to configured limits; PTY yield time is capped at 10 seconds. Non-TTY processes that outlive the initial yield cannot be polled later and may lose subsequent output; the system instructs agents to background long jobs with output redirected or use a TTY session.
8. **Command attribution:** exec_command tags shell commands with agent identity and login context for process attribution/audit.

Custom tools expose runtime_needs_approval; the factory converts this into the FunctionTool needs_approval callback when the selected provider path requires it. The approval decision is not merely a prompt instruction: check_action and SDK approval hooks gate the underlying invocation.

## MCP is dynamically resolved

The base tool tuple contains generic MCP discovery and dispatch tools. Remote MCP tools are not flattened into a static list at agent construction:

- list_mcps enumerates configured connections.
- search_mcp_tools searches the remote tool catalog.
- get_mcp_tool_schema retrieves the exact schema before invocation.
- describe_mcp exposes connection details with compatibility fallback.
- call_mcp dispatches a selected remote tool through the per-run registry.

AEGIS must preserve dynamic catalog lookup, exact remote schema retrieval, per-run connection state, tool error mapping and cleanup. A one-time static export of MCP tool names would lose native behavior.

## Tool registry and provider integration requirements

1. Build a native Strix adapter that invokes the original agent factory or a lossless wrapper around it; do not reconstruct the agent from a simplified 44-name array.
2. Preserve root/child distinctions, lifecycle tools, interactive wait_for_user, run-specific extras and global registered tools.
3. Preserve coverage/proxy toggles, report/finish tool substitution, effort-level schema and image capability flags.
4. Preserve dynamic Filesystem/Shell capabilities and provider-specific CustomTool conversion.
5. Preserve approval callbacks and action identity for shell, stdin, patch and custom tools.
6. Preserve output caps, error-as-result behavior, schema coercion, strict-schema negotiation and process attribution.
7. Preserve MCP discovery/schema/call/cleanup as a dynamic per-run subsystem.
8. Record the effective tool set for every agent instance in the audit log without logging credentials or raw secret-bearing tool inputs.

## Completeness limits

This report maps the factory-level tool assembly and execution wrappers at the pinned source. It is not a full per-tool semantic contract for all 44 functions, every SDK capability, every optional backend tool or every external MCP server. Each tool still needs input/output schema, authorization, side-effect, timeout, cancellation, error and test coverage review before AEGIS can claim functional parity.
