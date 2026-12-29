# ARTEX Container Image SBOM and Vulnerability Scan Report

**Scan date:** 2026-12-29  
**Source:** `BaaRai/ARTEX@80e73dab1ab3dfe7ca3b6fc9d2d9f9592e768091`  
**Workflow:** [AEGIS parallel run #6](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52505058892)  
**Artifact:** [artex-container-images-sbom-trivy](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52505058892/artifacts/18137044774)  
**Artifact ZIP SHA-256:** `8b9a7e52135131fe2b428e82d50915046417af19eb2274d57414cb36b1162484`

## Build results

All four original pinned ARTEX images built successfully without modifying upstream source:

| Image | OS / arch | Docker image ID | Size (bytes) | Config user |
|---|---|---|---:|---|
| main | Debian 12 / amd64 | `sha256:42b2665c90ed0cfaf19e2db5434005020be5e4eef992488a68c99157e64087e6` | 5,144,572,235 | empty (root) |
| runner | Debian 12 / amd64 | `sha256:3de3d21aca5dd8f2375178be904879e5f93e027ae6a97988bdbc2b41ef93fae4` | 96,687,292 | empty (root) |
| worker | Debian 12 / amd64 | `sha256:1439e7b6bac5b64c7d2ca5e51785780309d9e236b8f94d411bb7275e80879ea0` | 500,517,774 | `10001:10001` |
| egress-proxy | Debian 12 / amd64 | `sha256:ba29dafdbbb118eafdf58980f71f8c5fe25d4c12867779546cc755613d5200a6` | 90,534,972 | `10001:10001` |

The exact image IDs are recorded in the artifact's `*-image-inspect.json` files; use those files as the authoritative value. The main and runner images run as root (empty Docker `Config.User`); worker and egress-proxy use UID/GID 10001. This is a least-privilege concern for main/runner that requires explicit design review, not an assumption that the Dockerfile source scan alone fully captured runtime configuration.

## Resolved image SBOMs

Syft 1.20.0 generated CycloneDX image SBOMs. Package PURL and license extraction:

| Image | Package PURLs | License metadata present | Missing license metadata |
|---|---:|---:|---:|
| main | 2,641 | 1,088 | 1,553 |
| runner | 114 | 106 | 8 |
| worker | 236 | 193 | 43 |
| egress-proxy | 99 | 91 | 8 |
| **Total (per-image entries)** | **3,090** | **1,478** | **1,612** |

These are per-image package entries; the same package can appear in multiple images. The license fields are incomplete and do not constitute legal clearance.

## Trivy 0.76.1 image vulnerability results

Trivy refreshed its vulnerability database from `mirror.gcr.io/aquasec/trivy-db:2` during the scan job. The scanner warned that 0.77.0 was available. Findings below are a point-in-time database snapshot; the scanner also warned that some severities are selected from other vendor advisories.

| Image | Total findings | Critical | High | Medium | Low | Unknown | Unique vulnerability IDs |
|---|---:|---:|---:|---:|---:|---:|---:|
| main | 6,230 | 55 | 1,230 | 2,692 | 1,835 | 418 | 2,862 |
| runner | 454 | 1 | 90 | 173 | 178 | 12 | 216 |
| worker | 975 | 7 | 190 | 389 | 330 | 59 | 494 |
| egress-proxy | 231 | 1 | 11 | 108 | 99 | 12 | 132 |
| **Total findings** | **7,890** | **64** | **1,521** | **3,362** | **2,442** | **501** | **2,875 unique IDs across all images** |

The large main-image finding count includes multiple packages, embedded Go binaries and language ecosystems; it is not 6,230 distinct CVEs. Trivy reported 2,875 distinct vulnerability IDs across all four image reports.

### Examples of critical/high package families

- Main: FreeRDP/WinPR, Hashcat, zlib, LMDB, SQLite, libxml2, OpenSSH, Python cryptography, FFmpeg/AOM, Go modules and other security-tool dependencies.
- Runner: Debian zlib and Go binary dependencies.
- Worker: LMDB, SQLite, libxml2, OpenSSH and zlib.
- Egress proxy: Debian zlib and Go dependencies.

Many Debian findings have no `FixedVersion` in the Trivy JSON. This may reflect an unfixed upstream advisory or Debian backport/version mapping. Triage each against the Debian security tracker and package changelog before deciding exploitability or remediation. Do not interpret a Trivy finding count as a proof of exploitability, but do not suppress the Critical/High results.

## Misconfiguration findings

The image scan found three misconfiguration findings in the main image:
- Critical: `DS-0002` in an embedded Ansible `Dockerfile.j2` under the BBOT Python package.
- Medium: `DS-0004` in the same embedded template.
- Low: `DS-0026` in the same embedded template.

These are vendored Dockerfile templates inside the main image, not the top-level ARTEX image Dockerfile. The source scan separately found High root-user findings in the main, runner and egress-guard Dockerfiles, plus Low missing-HEALTHCHECK findings across service Dockerfiles.

## Inventory limitations and follow-up

- The first `dpkg-query` text inventory had a shell-escaping defect, producing blank package fields. The Syft SBOMs are the authoritative resolved package inventories for this run.
- A corrected dpkg inventory and external binary probe were added to the next workflow run.
- The egress-guard, MCP/REA and JEPA images were not built in this pass; the four images above were selected as main runtime components.
- These are image build and static scan results. No image was deployed to a production-like network, and no ARTEX API/task runtime smoke test was performed.
- The source SBOM had 786 package PURLs and Trivy source scan reported zero dependency CVEs, while the built images contain 64 Critical findings across 2,875 unique IDs. Source-level dependency scans do not replace image-level scanning.

**Conclusion:** all four selected ARTEX images build successfully, but the container supply chain is **not production-cleared**. The 64 Critical and 1,521 High image findings, root execution of main/runner, incomplete license metadata and unresolved package-version triage are material blockers. Preserve the exact artifacts and resolve these findings before production deployment.
