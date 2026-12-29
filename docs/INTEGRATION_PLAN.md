# Engine integration plan

## Strategy

Use a **sidecar/service integration first**. Keep ARTEX and Strix in their native repositories/builds and connect them through authenticated, versioned adapters. This preserves their independent release cycles and reduces language/runtime coupling. If a native API is incomplete, the adapter may use a documented CLI or event/export contract, but must not scrape unstable internal files without a compatibility test.

## Adapter contract (v1 target)

Each adapter must implement:
- `health()` and `version()`
- `capabilities()` with feature IDs and config requirements
- `validate_config()`
- `create_assessment()`
- `submit_task()` / `get_task()` / `list_tasks()`
- `stream_events()` or a documented polling fallback
- `cancel_task()`
- `get_assets()`, `get_findings()`, `get_evidence()`, `get_report()`
- `export_native_artifacts()`

Every request carries engagement ID, authorization/scope policy reference, correlation ID, idempotency key, deadline, budget, and audit context. Native engine IDs are returned unchanged.

## ARTEX integration work

1. Inventory all API routes, auth flows, streaming protocols, task lifecycle and config options.
2. Decide whether the upstream HTTP API is sufficient or a narrow companion bridge is needed.
3. Map ARTEX task/company IDs, asset graph, exploration graph, findings, traffic, evidence, approvals, and reports.
4. Preserve native UI/CLI for capabilities not yet represented in AEGIS.
5. Add contract tests against a pinned ARTEX image/commit.
6. Verify cancellation, restart recovery, duplicate dispatch, partial failures and event replay.

## Strix integration work

1. Trace CLI invocation and configuration through scan setup, runner, sessions, and Docker sandbox.
2. Define a stable local service/worker wrapper using supported public entrypoints.
3. Preserve CLI flags, skills, MCP config, approvals, reports, TUI/viewer, and native run directories.
4. Normalize run status, agent events, findings, evidence, SARIF/PDF/Markdown outputs.
5. Add contract tests against a pinned Strix version and test Docker runtime.
6. Verify cancellation, cleanup, resume, timeouts, and failure recovery.

## Compatibility and versioning

- Pin exact upstream commit SHAs and container/package versions in the deployment manifest.
- Record adapter protocol version separately from engine version.
- Reject unknown incompatible major versions rather than guessing.
- Store the raw native payload alongside normalized fields.
- Add a parity test for each matrix row and a release gate for regressions.

## Current status

- [x] Public repositories identified and read access verified.
- [x] Initial repository tree and selected source files inspected.
- [x] Preliminary capability matrix drafted.
- [ ] Exhaustive endpoint/CLI/config/tool/skill inventory.
- [ ] Pin audited upstream commit SHAs.
- [ ] Implement ARTEX adapter.
- [ ] Implement Strix adapter.
- [ ] Run real-engine integration and parity tests.

## Phase 0 audit gate update

Pinned source snapshots and source-level inventories are now recorded in:
- `docs/ARTEX_SOURCE_INVENTORY.md`
- `docs/ARTEX_API_ENDPOINTS.md`
- `docs/STRIX_SOURCE_INVENTORY.md`
- `docs/PHASE0_AUDIT_REPORT.md`

The ARTEX API extraction covers 343 route registration entries, but route-level DTO and side-effect contracts remain open. The Strix inventory records the factory's base toolset and built-in skill paths, but exact container binary inventory, all CLI/cloud flags, provider capabilities, and TUI/viewer event contracts remain open.

**Do not implement an adapter against guessed internal APIs.** The adapter protocol should be finalized only after handler/CLI contract mapping and upstream runtime verification.
