# AEGIS AI architecture

## Product boundary

AEGIS is a unified control plane and security-intelligence layer. ARTEX and Strix remain independently deployable execution engines, retaining their own runtimes, dependencies, storage, tools, interfaces, and operational workflows.

```text
                         AEGIS AI
        Unified Security Intelligence Platform
                           |
   +-----------------------+-----------------------+
   |                       |                       |
Intelligence Core     Unified Data Layer      Unified Dashboard/API
Planner               Assets                  Users / Projects
Agent registry        Findings                Assessments
Task delegation       Evidence                Reports
Shared memory         Risk / provenance       Integrations / Admin
Model routing         Knowledge graph         Audit / Activity
Tool permissions      Correlation
   |                       |
   +-----------+-----------+
               |
      Versioned Engine Gateway
          /             \
      ARTEX             Strix
   Go service         Python runtime
   native planner     native agent runtime
   asset/explore      skills/tools/MCP
   graph + proxy      Docker sandbox
   native UI/CLI      CLI/TUI/viewer
   PostgreSQL         native run state
```

## Service boundaries

- **AEGIS API:** identity, organizations/projects, engagements, policy, orchestration, unified read models.
- **Intelligence core:** plans, agent registry, task DAG, memory namespaces, model routing, event coordination.
- **Engine gateway:** versioned adapter contracts, capability discovery, health, job lifecycle, cancellation, output retrieval.
- **ARTEX service:** deployed and operated using its upstream Go/PostgreSQL/Next.js/Docker architecture.
- **Strix service:** deployed and operated using its upstream Python/Docker/CLI/TUI/viewer architecture.
- **Unified intelligence:** canonical asset/finding/evidence projections that preserve source IDs and source-native detail.
- **Dashboard:** AEGIS workflows and aggregated views; native engine interfaces remain accessible for workflows not yet surfaced.

## Data ownership and consistency

Native engine databases remain the source of truth for engine-specific state. AEGIS stores its own organizations, users, authorization records, plans, dispatch jobs, normalized projections, cross-engine links, and audit events. Synchronization is event- or poll-driven and idempotent. Every normalized object retains `source_engine`, `source_object_id`, `source_version`, `observed_at`, and provenance/evidence references.

Do not attempt an early shared database schema. Do not collapse ARTEX's asset graph and exploration graph into one generic graph. Keep original graph node/edge types and identifiers available in the projection layer.

## Orchestration lifecycle

1. Create engagement and attach authorization evidence.
2. Validate explicit target allowlist, exclusions, time window, engine and tool permissions.
3. Planner creates a task DAG with bounded resource/time budgets.
4. Human approval is required for sensitive/intrusive actions.
5. Engine gateway dispatches a job to the chosen engine using a versioned adapter.
6. Events/status are collected; cancellation and timeouts propagate to the native engine.
7. Assets, findings, evidence, logs and reports are normalized without discarding original payloads.
8. Cross-engine correlation proposes relationships; it never silently overwrites source findings.
9. Human reviews findings and remediation recommendations.

## AI model gateway

Provider adapters expose common operations but declare capability metadata. Routing considers agent role, context size, tool/function calling, structured output, streaming, region/privacy, cost ceilings, latency, and availability. Fallback is permitted only when the replacement provider supports the requested operation and policy allows it. Secrets remain server-side.

## Security boundaries

- AEGIS API never receives a privileged engine Docker socket.
- Each engine runs in a separate trust domain with its own least-privilege service identity.
- Per-engagement workspaces and credentials are isolated.
- Default-deny egress; target allowlists and exclusions are enforced at the control plane and again inside each engine.
- Prompt and tool output are untrusted; model output cannot mutate policy or expand scope.
- Approval records are bound to a specific action, target, parameters, and expiry.
- All dispatches, approvals, cancellations, config changes, and exports are audited.

## Deployment profiles

- **Local developer:** API, PostgreSQL, queue/cache optional; engines enabled individually.
- **Single Linux host:** isolated Compose projects/networks for AEGIS, ARTEX, and Strix; reverse proxy/TLS; dedicated volumes and secrets.
- **Multi-host:** API/control plane separated from execution workers; private service-to-service transport; dedicated worker nodes and egress controls.

## Non-goals for initial milestones

- Rewriting ARTEX in Python or Strix in Go.
- Merging their internal databases.
- Replacing their CLIs, TUI, or viewers before feature parity.
- Automatically applying remediation to production.
- Treating LLM-generated claims as confirmed vulnerabilities.
