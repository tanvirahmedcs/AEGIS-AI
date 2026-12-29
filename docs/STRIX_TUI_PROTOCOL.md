# Strix TUI Protocol and Command Contract

**Pinned source:** `usestrix/strix@1435efc26a73d0fcf7f8f2e572c610980716d71d`  
**Sources:** `strix/interface/tui/backend/protocol.py`, `controller.py`, `server.py`, `live_view.py`, `internal/protocol/protocol.go`, Go TUI app/update code.  
**Protocol version:** 3.

## Transport and handshake

- TUI sidecar communicates with Python backend over a local connected socket using a 4-byte length-prefixed JSON frame.
- Maximum command/control frame: 64 KiB. Collection frames may be up to 4 MiB.
- Server sends `hello` with protocol version 3 and supported capabilities. Client replies `ready` with protocol version and accepted capabilities. A version mismatch is rejected before normal state sync.
- Initial sync sends `state` and collection bootstrap frames; subsequent state updates and collection deltas carry revisions/cursors.
- Envelope fields: `version`, `type`, optional `request_id`, `payload`.
- Commands use unique request IDs; server keeps a bounded 10,000-entry recent-request cache and rejects duplicate IDs.
- Responses use `command_result` with request ID, success/error information; structured errors carry code, message and retryability.
- Malformed frames without a correlatable request ID are ignored without terminating the reader; malformed correlated commands receive structured errors.
- Collection changes use `upsert`/`delete` deltas; stale/missed cursor state is recovered through `collection.resync`.

Supported capability names:
- `state_revisions`
- `collection_deltas`
- `structured_command_errors`
- `agents_collection`
- `action_approvals`

## Server-to-client message types

| Message type | Purpose |
|---|---|
| `hello` | Protocol version and capability negotiation. |
| `state` | Versioned scan/application snapshot. |
| `collection_bootstrap` | Initial/re-synced collection state, cursor and revision. |
| `collection_delta` | Incremental upsert/delete changes for a collection. |
| `command_result` | Correlated command result or structured error. |

Collections:
- `agents`: agent graph entries (ID, name, model, effort fraction, parent ID, status, timestamps, optional error).
- `events`: event records with stable ID, type, agent ID, timestamp, version and data.
- `vulnerabilities`: report/finding collection; data shape follows the native vulnerability/report model and is not a generic AEGIS schema.

Event types observed in the projection:
- `chat`: user/assistant messages; data includes role, content and metadata source (e.g. `user_instruction`, `tui_user`, `sdk_session`, `sdk_stream`, `agent_error`, `action_approval`). Streaming assistant updates bump event version and timestamp.
- `tool`: tool call/output; includes tool name, arguments, running/completed/failed status, agent ID, call ID, optional MCP connection metadata and normalized result.

The live projection bounds the events collection at 10,000 records and tracks per-event revisions. The protocol server separately supports cursor/bootstrap/delta semantics for all three collections.

## Client-to-server commands

| Command | Payload fields | Behavior / guard |
|---|---|---|
| `setup.add_target` | `target: string` | Adds target during setup; setup must still be mutable. |
| `setup.set_instruction` | `instruction: string` | Updates user instruction before scan start. |
| `setup.start` | `mount_working_dir: bool` (optional/default false) | Starts scan; validates setup, model/configuration and workspace-mount consent. |
| `setup.confirm_mount` | `approved: bool` | Resolves pending workspace mount approval; decline continues without mount. |
| `agent.send_message` | `agent_id: string`, `message: string` | Sends user instruction to a live agent; records user message in transcript. |
| `approval.decide` | `approval_id: string`, `approved: bool` | Resolves pending action approval; stale/unknown approval returns a structured error/result. |
| `agent.stop` | `agent_id: string` | Stops an eligible agent and descendants through controller cancellation. |
| `viewer.open` | none | Opens/starts local viewer and returns URL/status. |
| `app.quit` | none | Requests orderly TUI/backend shutdown. |
| `collection.resync` | `collection: agents|events|vulnerabilities` | Special protocol control command; sends a fresh collection bootstrap. |

Controller also validates state transitions: setup commands are rejected after scan start; agent messaging requires a valid live agent; stopping is constrained by agent status; approval decisions must match a pending approval.

## Snapshot and collection semantics

- Snapshot state includes scan status, targets/instructions, selected model/effort, usage/cost data, active run identifiers, viewer status, approval state and connection/runtime status.
- Agents, events and vulnerabilities are separate revisioned collections, not embedded as unbounded arrays in every snapshot.
- Event updates preserve stable event IDs and increment per-event version when streaming content/tool state changes.
- Collection bootstrap can be chunked; client must respect collection cursor/revision and request resync on gaps.
- Approval objects include approval ID, agent identity/name, tool, summary, risky/category metadata and expiry information.

## TUI user interaction bindings

The Go TUI update loop maps:
- F1: help.
- Ctrl+C / Ctrl+Q: quit.
- Ctrl+O: open/attach viewer.
- Tab / Shift+Tab: focus navigation.
- Esc: back/cancel.
- Up/Down: selection/history navigation.
- Enter/Space: activate.
- PageUp/PageDown, Home/End: scroll/navigation.
- Mouse wheel/click: scrolling and selection.

Overlays and individual widgets have additional local keybindings; the list above is the global update-loop mapping, not every component-level key.

## Integration implications

1. The TUI is a sidecar protocol, not an HTTP API. Preserve protocol v3 envelopes, framing, request IDs, state revisions, collection deltas and resync behavior if integrating it.
2. Do not map TUI commands to an AEGIS REST endpoint without retaining native command validation and controller lifecycle.
3. Do not collapse `chat` and `tool` events into one generic event type; their data shapes and version/update semantics differ.
4. Treat event text and tool outputs as untrusted data; do not allow them to modify AEGIS scope, authorization or approval policy.
5. AEGIS adapters should consume native run/report/evidence contracts rather than depending on TUI presentation state.

**Status:** source-inspected protocol v3 and all 10 controller/protocol command paths mapped. No live TUI process/session interoperability test with AEGIS was executed.
