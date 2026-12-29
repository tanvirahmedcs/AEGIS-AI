# Upstream Compatibility Policy

**Applies to:** ARTEX and Strix. Current pins: ARTEX `80e73dab1ab3dfe7ca3b6fc9d2d9f9592e768091`; Strix `1435efc26a73d0fcf7f8f2e572c610980716d71d`.

Upstream updates are candidates, never automatic upgrades. Keep the last known-good pin until a compatibility review is approved.

## Mandatory upgrade workflow

1. Detect upstream releases, tags and default-branch changes; record source URL, date, release notes and provenance.
2. Pin candidate full commit SHA, lockfiles, image base digest and toolchain versions.
3. Diff API registrations/DTOs/permissions/effects, CLI flags, environment/config keys, agent constructors, tool schemas, providers, skills, migrations, Docker packages/binaries, TUI/viewer protocols and deployment files.
4. Classify added/removed/renamed/changed capabilities in `FEATURE_MATRIX.md` and `ENGINE_COMPATIBILITY_REPORT.md`.
5. Resolve dependency graphs; generate SPDX or CycloneDX SBOMs for source/build/package/container artifacts where possible; capture licenses, hashes, provenance, unpinned inputs, advisory results, scanner/database versions and scan timestamp.
6. Run upstream CI-equivalent build/tests and AEGIS adapter contract/regression tests in isolated, versioned environments. Record exact commands, environment, exit codes, logs, failures and skips.
7. Test authorization, scope, approvals, evidence/provenance, cancellation, idempotency, sandbox/egress, reporting, TUI/viewer and independent standalone operation.
8. Require engineering approval, security approval for policy/sandbox changes, and license review for distribution/dependency changes.
9. Stage approved pins with rollback to prior image/commit and database backup. Never auto-upgrade production engines.
10. Update audit reports, feature matrix, compatibility report, SBOM, dependency/advisory evidence, test results and release decision.

## Upgrade gates

No unreviewed contract/schema changes; no lost native capabilities; no weakened auth/scope/approval/sandbox/egress; no unresolved critical/high advisory without documented mitigation and risk acceptance; required tests pass or have approved exceptions; SBOM/license review is complete; rollback is tested.

Automation may prepare candidate reports and pull requests. It must not approve, merge or deploy an engine pin without human approval. If compatibility cannot be verified, retain the previous pin and mark the candidate blocked/unverified.
