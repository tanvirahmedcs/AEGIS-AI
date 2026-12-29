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

## Latest exact-pin rebuild and image-scan reconciliation — 2026-12-29

This newer repeat build/scan supersedes the earlier image IDs and artifact reference above. All four pinned images built successfully at the exact ARTEX source SHA. Workflow: [parallel run #7](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52505716864). Artifact: [artex-container-images-sbom-trivy](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52505716864/artifacts/18139321524), SHA-256 `c88e10bd827f96fec4b9b23bb14c69a53e6ff95f89c9a5d46e105f05d1c12c3e`.

| Image | Debian release | Image ID | Size bytes | Package PURLs | License metadata | Missing |
|---|---|---|---:|---:|---:|---:|
| Main | 12.15 | `sha256:e8325ae53eee86e5ebd8283f35782fdbdf9bb4cbc3405cdfc79f9bc5378ddf67` | 5,144,573,891 | 2,636 | 1,088 | 1,548 |
| Runner | 12.15 | `sha256:237aa773dae296024d117df3cec765375e01a07dfa5b13db832531badab2c3dd` | 96,687,292 | 112 | 106 | 6 |
| Worker | 12.15 | `sha256:5af635daacec358733223fccef3b5917d617680aea05cde5f554714d551b9a32` | 500,517,774 | 234 | 193 | 41 |
| Egress proxy | 12.15 | `sha256:758add11fc09f5821dfbc795683ccfdea0d46ab130c4880ad21f8a6dfea4f5ef` | 90,534,972 | 97 | 91 | 6 |

### Latest Trivy counts

| Image | Critical | High | Medium | Low | Unknown | Total | Unique IDs |
|---|---:|---:|---:|---:|---:|---:|---:|
| Main | 55 | 1,230 | 2,692 | 1,835 | 418 | 6,230 | 2,862 |
| Runner | 1 | 90 | 173 | 178 | 12 | 454 | 216 |
| Worker | 7 | 190 | 389 | 330 | 59 | 975 | 494 |
| Egress proxy | 1 | 11 | 108 | 99 | 12 | 231 | 132 |

Main has 34 distinct Critical CVE IDs. Runner and egress proxy each report zlib `CVE-2023-45853`; worker Criticals include three LMDB CVEs, SQLite `CVE-2025-7458`, libxml2 `CVE-2026-6653`, OpenSSH `CVE-2026-60002` and zlib `CVE-2023-45853`. Main Criticals include old Go standard libraries, pgx, gRPC, cross-spawn, tar, hashcat, FreeRDP/WinPR, FFmpeg, SQLite, LMDB, OpenSSH, libxml2 and zlib. Many Debian package findings have no `FixedVersion` field; verify Debian backports and exact binary reachability before disposition.

Main image misconfiguration scan: three findings in an embedded BBOT Ansible Dockerfile template (one Critical, one Medium, one Low); no misconfiguration findings were returned for runner, worker or egress proxy.

### Package-listing limitation

The image CycloneDX SBOMs contain the resolved package versions used above. The accompanying `dpkg-query` text exports contain only the OS-release preamble and no package rows due a shell-escaping defect. Syft SBOMs are the package-component inventory for this run. A corrected workflow now escapes the format variables and asserts a minimum package-row count; that rerun is pending.

## Corrected resolved-package inventory and latest repeat scan — 2026-12-29

The corrected dpkg-query export has now passed its package-row checks in [parallel run #11](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52509000703). This supersedes the previous note that direct dpkg text inventory was pending. Artifact: [artex-container-images-sbom-trivy](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52509000703/artifacts/18140234112), ZIP SHA-256 `d9d6cca2a4e0a596d80b0eccc4797a7f4241fe498e9efaf136358103a52b41bc`.

| Image | Latest image ID | Size bytes | Resolved dpkg package rows |
|---|---|---:|---:|
| Main | `sha256:0dd1e21a202f7e4116f9801db23b7011806346a369e00ca142016dd83ec2af8a` | 5,144,618,623 | 537 |
| Runner | `sha256:fbeeb6c06a4c98a1819a80c9b7d068ea4995a6b732e0504db9a809d0e867fa77` | 96,687,292 | 106 |
| Worker | `sha256:1fa5a746432f38a6cf35ce8bf33387daba4b537f83ab8c88c5c372993b7861c7` | 500,517,774 | 178 |
| Egress proxy | `sha256:8579ec1a28c239679fdd49937faaa5a5411eade18255fa410d686889406484bc` | 90,534,972 | 91 |

The repeat scan returned the same severity totals and unique-ID counts as the prior run: main 6,230 findings/2,862 IDs (55 Critical); runner 454/216 (1 Critical); worker 975/494 (7 Critical); egress proxy 231/132 (1 Critical). SBOM package/license counts are unchanged. The dpkg text inventory is now valid and reports the exact Debian package counts used by Trivy: 537, 106, 178 and 91 respectively.

**Package inventory status: complete for the four Debian-based images at this build snapshot.** Vulnerability triage, license review and rebuild after remediation remain open. The image IDs are build-local IDs, not registry digests.
