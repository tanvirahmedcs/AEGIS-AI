# AEGIS AI development roadmap

Milestones are gated by evidence and tests. Dates are intentionally omitted until effort and integration constraints are measured.

| Phase | Target | Exit criteria | Status |
|---|---|---|---|
| 0 | Full ARTEX + Strix audit | API/CLI/config/tool/skill/deployment inventories, pinned commits, feature matrix with source evidence, license review | Audit baseline substantially documented; remaining handler/CLI/config/tool contract gaps continue as parallel verification, not a blocker for unrelated AEGIS foundation work |
| 1 | AEGIS foundation | Auth/RBAC, PostgreSQL migrations, project/engagement model, audit log, queue, config, local Compose, API tests | In progress: auth/session, RBAC, project/engagement and authorization persistence, audit chain, native discovery, and durable task queue primitives exist; worker lifecycle, full authorization enforcement, deployment and broader tests remain |
| 2 | ARTEX integration | Adapter, capability discovery, task lifecycle, native data/evidence mapping, cancellation and contract tests | Discovery only; native assessment execution and data/evidence mapping not started |
| 3 | Strix integration | Adapter/worker wrapper, config and skills preservation, run lifecycle, artifact mapping, contract tests | Discovery only; native assessment execution and artifact mapping not started |
| 4 | Unified AI intelligence | Planner, agent registry, task DAG, tool registry/permissions, memory namespaces, model gateway and routing | Not started |
| 5 | Unified security intelligence | Asset graph projections, finding correlation/dedup, evidence provenance, risk and history comparisons | Not started |
| 6 | Complete dashboard | Functional views backed by real API data, live activity, engine deep links, reporting and administration | Not started |
| 7 | Integrations | GitHub/GitLab, Jira, Slack, webhooks, CI/CD, notifications, monitoring | Not started |
| 8 | Quality/security/release | Unit, integration, E2E, parity, security, performance, backup/restore and deployment verification | Not started |

## Work sequencing

- Close remaining Phase 0 source-contract gaps in parallel with foundation and integration work; do not let documentation-only audit tasks block independently verifiable implementation.
- Build authentication, authorization, database migrations, audit events, durable task lifecycle and policy enforcement before exposing dispatch endpoints.
- Implement ARTEX and Strix adapters independently; do not require both to be available for the control plane to boot.
- Introduce the model gateway only after the provider capabilities and secrets boundary are designed.
- Build dashboard screens against stable API contracts; no fake metrics or mock data in production views.
- Keep original engine interfaces available until every relevant workflow has an AEGIS equivalent and parity tests pass.

## Definition of done

A capability is complete only when it builds, has meaningful tests, is documented, is exposed in the product, preserves source provenance, and passes its integration/parity checks. A green UI or mocked adapter is not evidence of engine integration.
