# ARTEX + Strix → AEGIS feature matrix

**Status vocabulary:** `Identified` means verified in upstream docs/source paths; `Planned` means an AEGIS design target; `Pending` means implementation and validation have not happened. No row is marked preserved or complete yet.

| Capability | ARTEX | Strix | AEGIS implementation | Test status |
|---|---|---|---|---|
| Autonomous planning / goal decomposition | Identified: planner/intents | Identified: runner/agent workflow | Planned: central planner plus engine-native planners | Pending |
| Multi-agent execution / delegation | Identified: planner + workers | Identified: agent factory/processes | Planned: agent registry and delegation layer | Pending |
| Agent memory / session history | Identified: transcripts, graph facts, compaction | Identified: sessions, run context, notes | Planned: scoped shared memory with provenance | Pending |
| Tool registry and dynamic tools | Identified: built-ins, skills, MCP augmentation | Identified: tools, skills, MCP registry | Planned: permissioned tool catalog; engine-native registries remain authoritative | Pending |
| Scope / approvals / budgets | Identified: target gates, approvals, budgets, egress | Identified: scope prompts, action approvals, sandbox | Planned: policy envelope + engine-specific enforcement | Pending |
| Asset discovery and inventory | Identified: asset graph and ingest | Identified: reconnaissance/tool workflows | Planned: normalized asset index plus native graph references | Pending |
| Exploration / task graph | Identified: dual asset/exploration graphs | Identified: agent graph/coverage | Planned: graph federation; preserve source semantics | Pending |
| Browser automation | Identified: browser/proxy paths | Identified: browser tool and sandbox | Planned: federated capability; native runtime preserved | Pending |
| HTTP proxy / traffic capture | Identified: recording MITM proxy, traffic package | Identified: Caido/proxy tools | Planned: shared evidence references, not merged proxy implementations | Pending |
| Source-code analysis | Identified: source intelligence paths | Identified: code analysis skills/tools | Planned: source assessment capability mapping | Pending |
| API security testing | Identified: web/API tool workflows to detail | Identified: API security skills/spec support | Planned | Pending |
| Infrastructure / cloud testing | Identified: network, Android, Ghidra, scanner paths | Identified: cloud skills and recon skills | Planned; each tool remains scope-gated | Pending |
| Vulnerability validation / PoC | Identified: finding workflow, clean-room retest | Identified: proof validation workflows | Planned: normalized verification state and evidence provenance | Pending |
| Finding deduplication / correlation | Identified: finding fingerprint/dedup code | Identified: report dedupe | Planned: cross-engine correlation without destructive merging | Pending |
| Evidence collection / provenance | Identified: evidence store, traffic bindings, verification | Identified: output store, reports, run artifacts | Planned: immutable references, hashes, source-engine IDs | Pending |
| Reporting / exports | Identified: report package and finding reports | Identified: Markdown/PDF/SARIF/report viewer | Planned: unified reports plus native exports | Pending |
| Remediation / patching | Identified: retest/repair-related workflows require deeper audit | Identified: apply-patch and fix skills | Planned: approval-gated proposals and patch workflow | Pending |
| LLM provider abstraction | Identified: provider/pool/policy/rotation, local model docs | Identified: LiteLLM/OpenAI SDK and provider config | Planned: model gateway; capability-aware routing | Pending |
| CLI / TUI / operational UX | Identified: Go CLI and commands | Identified: CLI, interactive mode, Go TUI sidecar | Planned: keep native interfaces usable; AEGIS command center | Pending |
| Dashboard / viewer | Identified: embedded Next.js app | Identified: local viewer frontend and live view | Planned: AEGIS console with deep links/aggregation | Pending |
| CI/CD | Identified: GitHub workflows and optional hooks | Identified: GitHub Actions/CI docs | Planned: AEGIS pipelines and source integrations | Pending |
| Docker sandbox / isolation | Identified: worker/runner, egress, Landlock and Docker | Identified: Docker sandbox client/runtime | Planned: isolated engine services and job workspaces | Pending |
| Database / persistence | Identified: PostgreSQL and extensive domain stores | Identified: run/session/output persistence | Planned: AEGIS metadata store; native databases remain separate initially | Pending |
| Integrations / extensions | Identified: MCP, chat bridges, notifications, archive stores | Identified: MCP, skills, CI and provider integrations | Planned: plugin/engine registry | Pending |
| Configuration / secrets | Identified: JSON + env config, encrypted secrets | Identified: Pydantic settings and secret-file handling | Planned: secret manager + adapter-specific config pass-through | Pending |

## Preservation rule

A feature is not preserved merely because an AEGIS menu item, database field, or adapter method exists. Mark a feature **Fully preserved** only after:
1. The original user-visible workflow is mapped.
2. AEGIS can invoke it without losing required configuration or semantics.
3. Native output, evidence, provenance, and cancellation/error states are retained.
4. Automated contract/integration tests pass against pinned upstream versions.
5. Any intentionally excluded or unavailable proprietary capability is documented.

## Next matrix expansion

This is a capability-level matrix, not yet an exhaustive one-row-per-command, API route, configuration key, tool, skill, integration, or deployment profile inventory. Phase 0 remains open until those inventories are attached to source references and tested.
