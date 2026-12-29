# Strix Container and Dependency Scan Report

**Scan date:** 2026-12-29  
**Engine source:** `usestrix/strix@1435efc26a73d0fcf7f8f2e572c610980716d71d`  
**Workflow:** [Parallel exact-pin run #2](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52504086132)  
**Artifact:** [strix-image-supply-chain](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52504086132/artifacts/18136729116)  
**Artifact ZIP SHA-256:** `4ef185f5038a861199de4c8d257b05b1939822031602495252fcad5c0ae0b88a`

## Image build result

**Build result: passed.**

- Original `containers/Dockerfile` built successfully without modifying upstream source.
- Image tag: `strix-audit:1435efc`.
- Local image ID: `sha256:fece4220a825faa666233461122b9925c5941f71ba4d86fa90ea9745e7e14f80`.
- OS: Kali GNU/Linux Rolling, release `2026.4`.
- Architecture: `linux/amd64`.
- Image size reported by Docker inspect: 4,068,868,538 bytes.
- Created: `2026-12-29T10:50:36Z`.
- This is a local runner image ID, not a registry digest.

## Resolved image package inventory

Syft 1.20.0 image SBOM timestamp: `2026-12-29T10:52:52Z`.

| Package ecosystem | Package entries |
|---|---:|
| npm | 1,799 |
| Go modules/binaries | 1,636 |
| Cargo/Rust | 1,064 |
| Debian/Kali packages | 932 |
| PyPI | 266 |
| **Total package entries with PURLs** | **5,697** |

There are 4,434 distinct PURLs. The CycloneDX SBOM also contains 71,055 file components and one OS component.

License metadata was present on 2,062 of the 5,697 package components; 3,635 had no extracted license metadata. Most common extracted identifiers were MIT (1,630), ISC (147), BSD-3-Clause (75), Apache-2.0 (56), BSD-2-Clause (28) and BlueOak-1.0.0 (24). These counts are package-component license records, not a complete legal clearance. Several packages contain full-text or non-normalized license expressions.

### Runtime version probes captured

- Go: `go1.27.5 linux/amd64`
- Python: `3.14.11`
- Node.js: `v24.24.0`
- npm: `12.2.3`
- uv: `0.14.0`
- Nuclei: `v3.11.1`
- Subfinder: `v2.17.0`
- Naabu: `v2.7.0`
- ffuf: `2.3.0`
- Gitleaks: `8.30.1`
- Trivy: `0.76.1`
- Opengrep: `1.31.0`
- Caido CLI: `0.56.0`
- agent-browser: `0.26.0`

The `nmap --version` probe as the image's default `pentester` user failed with `/usr/lib/nmap/nmap: Operation not permitted`. This is an observed runtime limitation and must not be hidden. A root-user nmap probe and corrected dpkg package listing have been added to the next audit run.

The first package-inventory command had a shell-escaping defect in the dpkg-query format string, so the text file contains blank package fields. The Syft image SBOM is the authoritative package inventory for this run. Do not use the defective dpkg text output as a package list.

## Trivy vulnerability results

Scanner: Trivy 0.76.1. The scanner downloaded the vulnerability DB (`mirror.gcr.io/aquasec/trivy-db:2`, 149.44 MiB) at approximately `2026-12-29T10:52:59Z`, and the checks bundle at approximately `10:53:37Z`. Trivy warned that 0.77.0 was available. Findings below are therefore tied to this scanner/database snapshot, not a timeless statement.

### Built image

| Severity | Findings |
|---|---:|
| Critical | 0 |
| High | 110 |
| Medium | 103 |
| Low | 13 |
| Unknown | 7 |
| **Total** | **233** |

The 233 findings represent 108 unique vulnerability IDs across 29 package names; repeated findings can arise from multiple versions/binaries in the image. Notable affected components include `golang.org/x/crypto`, `golang.org/x/net`, `golang.org/x/sys`, `cryptography`, `setuptools`, `minimatch`, `lodash`, `domutils`, `pyo3`, `rustls`, `quinn-proto`, `mcp`, `filelock` and `github.com/jackc/pgx/v5`. Several records include fixed versions; remediation requires confirming which binary/package copy is reachable and updating the owning lockfile/tool.

### Source tree and lockfiles

| Severity | Findings |
|---|---:|
| Critical | 7 |
| High | 62 |
| Medium | 54 |
| Low | 27 |
| **Total** | **150** |

The source scan reported 150 unique vulnerability IDs across 12 package names. The seven Critical findings were:
- `CVE-2026-63374` — AnyIO 4.14.1; fixed in 4.14.2.
- `CVE-2026-112393`, `CVE-2026-112398`, `CVE-2026-112403`, `CVE-2026-112900`, `CVE-2026-96639` — Pillow 12.3.0; fixed in 13.0.0.
- `CVE-2026-102268` — PyJWT 2.13.0; fixed in 2.14.0.

These source findings are not present at the same versions in the separate Kali sandbox image, but they are present in Strix's installed application Python environment. The separately generated Python environment SBOM confirms AnyIO 4.14.1, Pillow 12.3.0 and PyJWT 2.13.0 are installed in the locked venv. AnyIO is transitive across Caido/LiteLLM/OpenAI/MCP dependencies; PyJWT is transitive through openai-agents → MCP; Pillow is transitive through ReportLab. These are therefore application-runtime dependency findings, not merely unused lockfile entries.

### Misconfiguration results

- Built image scan: 14 findings (4 High, 4 Medium, 6 Low). Targets include embedded Dockerfiles under `home/pentester/tools/jwt_tool` and Go toolchain source directories; they are not all findings against the top-level Strix runtime image configuration.
- Source scan: 7 findings (2 High, 3 Medium, 2 Low). The top-level `containers/Dockerfile` findings include Kali rolling/latest base references, missing `--no-install-recommends` on two apt installs, `RUN cd` patterns, mixed curl/wget usage and no HEALTHCHECK. These are actionable Dockerfile hardening findings.

## Supply-chain limitations

1. The source Syft SBOM detected npm, Go and GitHub components but did not capture the Python `uv.lock` dependency graph (174 PURL components total). Trivy did scan `uv.lock`; a separate SBOM of the installed Strix Python environment is still required.
2. The image SBOM includes 5,697 package entries but 3,635 lack license metadata. Normalize license expressions and review the high-risk/unknown licenses before redistribution.
3. Kali rolling and apt package versions are floating inputs. The image's resolved OS/package versions are a snapshot of this build only.
4. Some Go/npm tools are installed using `@latest` in the Dockerfile; JWT tooling is cloned without an immutable commit pin; Nuclei templates are updated during image build. These remain upstream reproducibility gaps.
5. The nmap execution permission failure and dpkg inventory formatting defect require a corrected repeat run.
6. Trivy findings need package reachability, exploitability and remediation review. A zero Critical image count does not negate the 110 High findings or seven Critical source-lock findings.

**Conclusion:** Strix's original sandbox image builds, and actual image/source SBOMs plus Trivy reports have been generated and inspected. The image is not yet security-cleared for production; the scan exposes material High/Medium findings and seven Critical source dependency findings. The Python lockfile SBOM, complete license review and corrected external-binary probes remain outstanding.


## Strix application Python environment SBOM (separate artifact)

[Python environment SBOM workflow run](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52505876568) generated [strix-python-environment-sbom.zip](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52505876568/artifacts/18137333682), SHA-256 `fc3e5cb7882eaa63a1dc1be2498ce5785c3720da2fe302ef5c923a760bc55d8c`.

- Environment: CPython 3.12.16, locked with `uv sync --frozen`.
- `uv pip list`: 118 installed package records.
- Syft 1.20.0: 478 total components, 138 package PURLs (130 PyPI, 6 NuGet, 1 LuaRocks, 1 Ruby/Gem).
- License metadata: 120/138 package components; 18 missing/unknown.
- Dependency tree confirms `anyio 4.14.1`, `pillow 12.3.0`, `pyjwt 2.13.0` are installed. AnyIO is used through Caido SDK, LiteLLM, OpenAI and MCP; PyJWT is brought by MCP through `openai-agents[litellm]`; Pillow is a ReportLab dependency.
- The Trivy scan of the mounted virtualenv directory returned an empty filesystem result, despite the installed vulnerable versions. Do **not** interpret that as a clean scan: Trivy's scan of the repository lockfiles detects 150 vulnerabilities, including the seven Critical findings listed above. The lockfile scan is the applicable advisory evidence until the installed-environment scanner coverage is corrected.

## Latest Strix image rebuild and package inventory — 2026-12-29

A second exact-pin build/scan completed in [parallel audit run #7](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52505716864). Artifact: [strix-image-supply-chain](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52505716864/artifacts/18139316032), ZIP SHA-256 `ebb557fef6c0cdea4b9642e07d4e87f51fc806e95ed156f5188ed28dd41f1ace`.

- Latest local image ID: `sha256:727aee539559ee350c1da53505a7390d7b4468e1b9b48e73eaaf70ccb8d4d259`.
- Latest image size: 4,172,811,947 bytes; Kali Rolling 2026.4, linux/amd64.
- The corrected `dpkg-query` export contains **932 Debian/Kali package rows**, replacing the earlier malformed text inventory. Syft image SBOM remains 5,697 package PURLs (4,434 unique PURLs), with 2,062 license records and 3,635 missing.
- Trivy 0.76.1 results remain 233 image findings (0 Critical, 110 High, 103 Medium, 13 Low, 7 Unknown) and 150 source/lockfile findings (7 Critical, 62 High, 54 Medium, 27 Low).
- The root-user nmap probe still returns `/usr/lib/nmap/nmap: Operation not permitted`. Nmap is installed in the package inventory; this is an observed container runtime/capability limitation, not evidence that nmap is absent. The image tool-version probe captured Go, Python, Node, npm, uv, Nuclei, Subfinder, ffuf, Gitleaks, Trivy, Opengrep, Caido CLI, agent-browser, sqlmap and other installed tool versions.

Because Kali Rolling and several Dockerfile tool installs are mutable, the latest image ID and package inventory are a build-time snapshot, not a reproducible registry digest. The image remains not production-cleared.


## Corrected resolved-package and binary inventory

The subsequent corrected probe in [parallel run #7](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52509000703), artifact [strix-image-supply-chain](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52509000703/artifacts/18140093859), fixed the dpkg-query shell quoting. It captured **932 resolved Debian/Kali package rows**, matching the 932 Debian package PURLs in the image SBOM. The package list includes, among others:
- Kali 2026.4; Nmap package `7.993+dfsg-1kali1`.
- Chromium `156.0.8078.149-1`.
- Node.js `24.24.0+dfsg+~cs24.19.4-2`; npm `12.2.3+ds1-1`.
- Go package `2:1.27~1`; runtime version reported by govulncheck is `go1.27.5`.
- Python 3.14.11 runtime; Kali `python3` package version `3.14.8-1`.
- ffuf `2.3.0-1`; Nuclei `3.11.1-0kali1`; Subfinder `2.17.0-0kali1`; Naabu `2.7.0-0kali1`.
- sqlmap `1.10.12-1`; jq `1.8.2-1`; curl `8.24.0~rc2-1`; Git `2.53.0-1`; CA certificates `20261130`.

The runtime probes also captured Gospider `v1.1.6`, Gitleaks `8.30.1`, Trivy `0.76.1`, Opengrep `1.31.0`, Caido CLI `0.56.0`, agent-browser `0.26.0`, and Ncat `7.993`. The `adb` command was not found.

**Nmap remains a blocker:** `nmap --version` failed with `/usr/lib/nmap/nmap: Operation not permitted` both as the default `pentester` user and as root without added capabilities. The follow-up probe with explicit `NET_RAW`/ `NET_ADMIN` capabilities is still pending. The image contains Nmap package files, but successful execution in the sandbox runtime is not yet demonstrated.

The first version-probe script used `go --version` and `ffuf --version`, which are not the correct flags; the corrected probe workflow now uses `go version` and `ffuf -V`. Do not rely on the first probe's missing version output.
