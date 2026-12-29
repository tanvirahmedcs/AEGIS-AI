# Pinned Dependency Inventory — ARTEX and Strix

**Snapshot:** 2026-12-29  
**ARTEX:** `80e73dab1ab3dfe7ca3b6fc9d2d9f9592e768091`  
**Strix:** `1435efc26a73d0fcf7f8f2e572c610980716d71d`

This is a manifest/lockfile extraction, not a generated SBOM and not a security clearance. Versions below are source-declared or lock-resolved only. No package installation or container image resolution was performed in this environment.

## ARTEX Go dependency metadata

- Manifest: pinned `go.mod` (blob `8665a8c4b7f513664b3d91ca4f0d06614bd55933`).
- Go toolchain directive: `go 1.26.12`.
- Requirement entries: 87 (direct and indirect as marked in source).
- Checksum entries in `go.sum`: 238; unique module path names represented: 117.
- Checksum file blob: `ff8a50d99ac4c137e974f06c8e4d3ccd79d8fe28`.
- `go.sum` pins module content/go.mod checksums but does not provide license metadata.
- Upstream ARTEX CI `govulncheck ./...` reported **“No vulnerabilities found.”** This is a Go vulnerability scan result from that workflow, not a complete license/SBOM or container scan.

### Exact go.mod requirements

```text
github.com/Autumn-27/norma v0.4.11
github.com/andybalholm/brotli v1.3.0
github.com/aws/aws-sdk-go-v2 v1.51.2
github.com/aws/aws-sdk-go-v2/aws/protocol/eventstream v1.7.30
github.com/aws/aws-sdk-go-v2/config v1.34.3
github.com/aws/aws-sdk-go-v2/credentials v1.22.3
github.com/aws/aws-sdk-go-v2/feature/s3/transfermanager v0.6.6
github.com/aws/aws-sdk-go-v2/service/s3 v1.118.1
github.com/golang-jwt/jwt/v5 v5.4.0
github.com/google/uuid v1.6.0
github.com/gorilla/websocket v1.5.4-0.20240701034025-d67f41855da4
github.com/jackc/pgx/v5 v5.13.0
github.com/klauspost/compress v1.21.0
github.com/lqqyt2423/go-mitmproxy v1.9.6
github.com/miekg/dns v1.1.74
github.com/projectdiscovery/dnsx v1.3.1
github.com/yuin/goldmark v1.8.8
go.opentelemetry.io/otel v1.48.0
go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp v1.48.0
go.opentelemetry.io/otel/sdk v1.48.0
go.opentelemetry.io/otel/trace v1.48.0
go.opentelemetry.io/proto/otlp v1.12.0
golang.org/x/crypto v0.62.0
golang.org/x/net v0.65.0
golang.org/x/text v0.45.0
google.golang.org/protobuf v1.36.12
modernc.org/sqlite v1.64.0
mvdan.cc/sh/v3 v3.15.0
github.com/cenkalti/backoff/v7 v7.0.3 // indirect
github.com/cespare/xxhash/v2 v2.3.0 // indirect
github.com/go-logr/logr v1.4.4 // indirect
github.com/go-logr/stdr v1.2.2 // indirect
github.com/grpc-ecosystem/grpc-gateway/v2 v2.34.0 // indirect
go.opentelemetry.io/auto/sdk v1.2.2 // indirect
go.opentelemetry.io/otel/exporters/otlp/otlptrace v1.48.0 // indirect
go.opentelemetry.io/otel/log v1.48.0 // indirect
go.opentelemetry.io/otel/metric v1.48.0 // indirect
google.golang.org/genproto/googleapis/api v0.0.0-20261208174415-ec42e8b014cb // indirect
google.golang.org/genproto/googleapis/rpc v0.0.0-20261208174415-ec42e8b014cb // indirect
google.golang.org/grpc v1.85.0 // indirect
github.com/asaskevich/govalidator v0.0.0-20230301143203-a9d515a09cc2 // indirect
github.com/aws/aws-sdk-go-v2/feature/ec2/imds v1.20.17 // indirect
github.com/aws/aws-sdk-go-v2/internal/configsources v1.5.20 // indirect
github.com/aws/aws-sdk-go-v2/internal/endpoints/v2 v2.8.20 // indirect
github.com/aws/aws-sdk-go-v2/internal/v4a v1.5.20 // indirect
github.com/aws/aws-sdk-go-v2/service/internal/accept-encoding v1.13.32 // indirect
github.com/aws/aws-sdk-go-v2/service/internal/checksum v1.11.17 // indirect
github.com/aws/aws-sdk-go-v2/service/internal/presigned-url v1.14.20 // indirect
github.com/aws/aws-sdk-go-v2/service/internal/s3shared v1.20.16 // indirect
github.com/aws/aws-sdk-go-v2/service/signin v1.16.3 // indirect
github.com/aws/aws-sdk-go-v2/service/sso v1.41.3 // indirect
github.com/aws/aws-sdk-go-v2/service/ssooidc v1.46.3 // indirect
github.com/aws/aws-sdk-go-v2/service/sts v1.57.3 // indirect
github.com/aws/smithy-go v1.32.0 // indirect
github.com/aymerick/douceur v0.2.0 // indirect
github.com/creack/pty v1.1.24 // indirect
github.com/dustin/go-humanize v1.1.0 // indirect
github.com/gaissmai/bart v0.29.0 // indirect
github.com/golang/groupcache v0.0.0-20210331224755-41bb18bfe9da // indirect
github.com/gorilla/css v1.0.1 // indirect
github.com/hinshun/vt10x v0.0.0-20220301184237-5011da428d02 // indirect
github.com/jackc/pgpassfile v1.0.0 // indirect
github.com/jackc/pgservicefile v0.0.0-20240606120523-5a60cdf6a761 // indirect
github.com/jackc/puddle/v2 v2.2.3 // indirect
github.com/mattn/go-isatty v0.0.24 // indirect
github.com/microcosm-cc/bluemonday v1.0.27 // indirect
github.com/ncruces/go-strftime v1.1.0 // indirect
github.com/pkg/errors v0.9.1 // indirect
github.com/projectdiscovery/blackrock v0.0.2 // indirect
github.com/projectdiscovery/cdncheck v1.2.50 // indirect
github.com/projectdiscovery/retryabledns v1.0.116 // indirect
github.com/projectdiscovery/utils v0.11.2 // indirect
github.com/remyoudompheng/bigfft v0.0.0-20230129092748-24d4a6f8daec // indirect
github.com/saintfish/chardet v0.0.0-20230101081208-5e3ef4b5456d // indirect
github.com/sirupsen/logrus v1.9.4
github.com/tidwall/gjson v1.18.0 // indirect
github.com/tidwall/match v1.2.0 // indirect
github.com/tidwall/pretty v1.2.1 // indirect
github.com/weppos/publicsuffix-go v0.50.3-0.20260104170930-90713dec78f2 // indirect
go.uber.org/multierr v1.11.0 // indirect
golang.org/x/exp v0.0.0-20261113113407-e3970619a1a4 // indirect
golang.org/x/sync v0.25.0 // indirect
golang.org/x/sys v0.51.0
gopkg.in/yaml.v3 v3.0.1
modernc.org/libc v1.80.1 // indirect
modernc.org/mathutil v1.7.1 // indirect
modernc.org/memory v1.12.1 // indirect
```

## Strix Python dependency lock

- Manifest: pinned `pyproject.toml`, package `strix-agent` 1.8.1, Apache-2.0, Python `>=3.12`.
- Lockfile: `uv.lock` (blob `c731332305ea7180e7e393702ccf7b3238d14c87`).
- Lock records: 128. Duplicate package names at different versions are retained as separate lock records because platform/Python markers may select different artifacts.
- All package records in this lockfile use the PyPI registry except the local editable `strix-agent==1.8.1` project record.
- The parsed lock contains no `license =` metadata fields. License attribution must be resolved from package metadata/artifacts or a scanner; do not infer licenses from package names.
- Direct dependency version ranges are in `pyproject.toml`; exact locked versions are listed below.

### Locked package records

```text
aiohappyeyeballs==2.6.2
aiohttp==3.14.5
aiosignal==1.4.0
altgraph==0.17.5
annotated-doc==0.0.4
annotated-types==0.7.0
anyio==4.14.1
ast-serialize==0.5.0
attrs==26.1.0
backoff==2.2.1
bandit==1.9.4
boto3==1.44.19
botocore==1.44.19
caido-sdk-client==0.2.0
caido-server-auth==0.1.2
certifi==2026.11.20
cffi==2.0.0
cfgv==3.5.0
charset-normalizer==3.4.7
click==8.4.2
colorama==0.4.6
cryptography==48.0.1
cvss==3.6
distlib==0.4.3
distro==1.9.0
docker==7.1.0
fastuuid==0.14.0
filelock==3.29.4
frozenlist==1.8.0
fsspec==2026.6.0
google-auth==2.55.1
gql==4.0.0
graphql-core==3.2.13
griffelib==2.1.0
h11==0.16.0
h2==4.4.1
hf-xet==1.5.1
hpack==4.2.0
httpcore==1.0.9
httpx==0.28.1
httpx-sse==0.4.3
huggingface-hub==1.21.0
hyperframe==6.1.0
identify==2.6.19
idna==3.18
importlib-metadata==8.9.0
iniconfig==2.3.0
jinja2==3.1.6
jiter==0.16.0
jmespath==1.1.0
jsonschema==4.26.0
jsonschema-specifications==2025.9.1
librt==0.11.0
litellm==1.112.2
macholib==1.16.4
markdown-it-py==4.2.0
markupsafe==3.0.3
mcp==1.28.1
mdurl==0.1.2
multidict==6.7.1
mypy==2.1.0
mypy-extensions==1.1.0
nodeenv==1.10.0
openai==2.53.0
openai-agents==0.19.0
packaging==26.2
pathspec==1.1.1
pefile==2024.8.26
pillow==12.3.0
platformdirs==4.10.0
pluggy==1.6.0
pre-commit==4.6.0
propcache==0.5.2
pyasn1==0.6.4
pyasn1-modules==0.4.2
pycparser==3.0
pydantic==2.13.4
pydantic==2.14.4
pydantic-core==2.46.4
pydantic-core==2.50.5
pydantic-settings==2.14.2
pygments==2.20.0
pyinstaller==6.21.0
pyinstaller-hooks-contrib==2026.6
pyjwt==2.13.0
pypdf==6.14.2
pyright==1.1.411
pytest==9.1.1
pytest-asyncio==1.4.0
python-dateutil==2.9.0.post0
python-discovery==1.4.2
python-dotenv==1.2.2
python-multipart==0.0.32
pywin32==312
pywin32-ctypes==0.2.3
pyyaml==6.0.3
referencing==0.37.0
regex==2026.6.28
reportlab==5.0.0
requests==2.34.2
rich==13.9.4
rpds-py==2026.5.1
ruff==0.15.20
s3transfer==0.19.0
setuptools==83.0.0
shellingham==1.5.4
six==1.17.0
sniffio==1.3.1
sse-starlette==3.4.5
starlette==1.3.1
stevedore==5.8.0
strix-agent==1.8.1
tiktoken==0.13.0
tiktoken==0.14.0
tokenizers==0.23.1
tqdm==4.68.3
typer==0.25.1
types-requests==2.33.0.20260712
typing-extensions==4.15.0
typing-extensions==4.16.0
typing-inspection==0.4.2
typing-inspection==0.4.5
urllib3==2.7.0
uvicorn==0.49.0
virtualenv==21.5.1
websockets==15.0.1
yarl==1.25.1
zipp==4.1.0
```

## License and advisory status

| Engine | License evidence | Advisory evidence | Remaining limitation |
|---|---|---|---|
| ARTEX | Project license declared AGPL-3.0 in repository licensing inventory. Go module manifests/checksums do not provide complete transitive license metadata. | Exact-pin CI govulncheck job passed and printed “No vulnerabilities found.” | No full dependency SBOM, license scan, Docker image scan or advisory database/version report captured. |
| Strix | Project manifest declares Apache-2.0. `uv.lock` has 128 package records but no license fields. | CI Bandit static analysis passed; this is not a dependency CVE scan. | No complete package license scan, OS image scan, SBOM or dependency advisory report. |

## External binaries and unpinned sources

Strix Dockerfile declares Kali rolling and builder installs using mutable `@latest` references for httpx, vulnx, gospider, interactsh-client and govulncheck; Katana tag v1.8.0 and Gitleaks v8.30.1 are explicit. Exact installed versions require image build and post-build probing. ARTEX external binaries and embedded helper tools require per-entrypoint provenance review.

## SBOM disposition

No SPDX or CycloneDX SBOM was generated. No SBOM content is fabricated here. Required follow-up: generate Go module SBOM from the pinned source/build, Python SBOM from the frozen lock/wheel, and container SBOM from the exact Strix image digest; attach tool versions, source hashes, timestamps and scan database metadata.

## CI execution details and lockfile interpretation

### ARTEX

The exact-pin CI govulncheck job ran on GitHub-hosted Ubuntu 26.04. The action log shows Go **1.27.5** because `go-version: stable` and `go-version-file: go.mod` were both supplied; the action warns that `go-version` takes precedence. It checked out the exact commit SHA and ran `govulncheck -C . -format text ./...`, output **“No vulnerabilities found.”** This is a source-level Go vulnerability check result, not an SBOM or license result.

### Strix

The exact-pin Python jobs used CPython **3.12.16** and **3.14.11**. Both pytest logs reported **3,077 passed, 3 xfailed, 121 warnings**. The 121 warnings include Pydantic TypedDict `ReadOnly` warnings and LiteLLM/Pydantic deprecated instance attribute access warnings. The xfailed count is expected-failure accounting; it is not a skipped-test count.

### Lockfile caveats

The 128 Strix `uv.lock` records include duplicate package names with distinct versions for marker/platform resolution; retain both records rather than deduplicating by name. The lockfile contains no explicit license fields. ARTEX `go.sum` has 238 checksum lines, 117 unique module path names; checksums are not license metadata.


## Reproducibility caveat

The dependency versions above are manifest/lockfile-derived at the pinned source revisions. They are not proof that packages were installed in this session. No Docker image was built; the Strix configured image tag `ghcr.io/usestrix/strix-sandbox:1.4.2` is a tag only until resolved to an image digest. Dockerfile references to rolling distributions and `@latest` tools remain floating inputs. Full package licenses and CVE results require generated SBOMs and scanner output; only ARTEX govulncheck's exact-pin CI result is currently recorded.


Runtime and integration verification gates are tracked in [UPSTREAM_CI_TEST_REPORT.md](UPSTREAM_CI_TEST_REPORT.md) and [INTEGRATION_ACCEPTANCE_TESTS.md](INTEGRATION_ACCEPTANCE_TESTS.md).


## Automated SBOM and advisory scan pipeline (pending execution)

The pinned audit workflow now includes:
- ARTEX source CycloneDX and SPDX SBOM generation from the exact checkout using Syft 1.20.0.
- ARTEX source Trivy filesystem scan using Trivy 0.76.1.
- Strix source CycloneDX and SPDX SBOM generation.
- Strix source Trivy filesystem scan.
- Strix Docker image CycloneDX SBOM.
- Strix image Trivy vulnerability/misconfiguration scan.
- Container package inventory from `dpkg-query` plus version probes for installed external tools.

These are workflow definitions, not completed scans. The first run failed before the Docker image was built due to an incorrect AEGIS Docker build context and did not produce SBOMs. The corrected workflow is queued; add resolved versions, license fields, vulnerability IDs/severities, database timestamps and artifact digests only after the jobs complete and their artifacts are inspected.


## ARTEX container/build dependency provenance (pinned Dockerfiles)

Pinned ARTEX `Dockerfile`, `Dockerfile.runner`, `Dockerfile.worker`, `Dockerfile.egress-proxy`, `Dockerfile.mcp-rea`, `Dockerfile.jepa`, `egress-guard/Dockerfile` and `docker-compose.yml` were inspected.

### Base image digests and explicit tool versions

| Component | Source declaration | Pin/provenance |
|---|---|---|
| ARTEX web build | `node:22-bookworm-slim` | SHA-256 digest pinned |
| ARTEX Go build | `golang:1.26.12-bookworm` | SHA-256 digest pinned |
| ARTEX tools stage | `debian:bookworm-slim` | SHA-256 digest pinned |
| ARTEX Python runtime | `python:3.12-slim-bookworm` | SHA-256 digest pinned |
| Postgres compose service | `postgres:16-alpine` | SHA-256 digest pinned |
| Runner/worker/egress-proxy build | `golang:1.26.12-bookworm` | SHA-256 digest pinned |
| Runner/worker/egress-proxy runtime | `debian:bookworm-slim` | SHA-256 digest pinned |
| Worker Android platform tools | `37.0.3` | Explicit SHA-256 checksum |
| Worker Frida | `17.23.2` | Version argument; asset checksum(s) pinned for Frida NAPI |
| Worker Frida tools | `14.11.0` | Explicit version |
| Nuclei | `v3.11.1` | Version + per-architecture SHA-256 |
| ProjectDiscovery httpx | `v1.12.0` | Version + per-architecture SHA-256 |
| Subfinder | `v2.17.0` | Version + per-architecture SHA-256 |
| Katana | `v1.8.0` | Version + per-architecture SHA-256 |
| ffuf | `v2.3.0` | Version + per-architecture SHA-256 |
| Dalfox | `v3.2.4` | Version + per-architecture SHA-256 |
| sqlmap | `1.9.9` | Explicit upstream commit `cceda39208b5aad478de2c3f731df4239d9881f6` |
| Nuclei templates | `v10.5.1` | Explicit tag + commit `79fb682760ab3d5b0e22afbb44709353cbebf023` |
| Node in ARTEX runtime | `22.23.4` | Version + per-architecture SHA-256 |
| BBOT | `3.1.0` | Version + hashed requirements lock files |
| Playwright MCP | `0.0.86` | Explicit package version |
| Playwright CLI | `0.1.25` | Explicit package version |
| Playwright | `1.65.1` | Explicit package version |
| JADX headless MCP | `0.7.1` | Versioned GitHub release asset |
| Java REA image | `eclipse-temurin:21-jdk-jammy` | SHA-256 digest pinned |
| REA Node image | `node:24.22.1-bookworm-slim` | SHA-256 digest pinned |
| JEPA Python image | `python:3.12-slim-bookworm` | SHA-256 digest pinned |
| Egress guard | `alpine:3.25` | SHA-256 digest pinned |

### Remaining mutable inputs in ARTEX containers

- Debian Bookworm apt package indexes and package versions are resolved during build; `apt-get update && apt-get install` is not snapshot-pinned.
- Some GitHub release downloads use versioned assets with SHA-256, while others (e.g. JADX headless) are versioned but not shown with a checked-in checksum.
- The main image includes separate Python system packages/requirements lock files; their hashes pin Python artifacts but the underlying Debian packages still follow apt repositories.
- `egress-guard` pins Alpine base digest but `apk add` packages resolve from the repository at build time.
- Docker Compose local image tags such as `artex:local`, `artex-runner:local`, `artex-worker:local` are build outputs, not registry digest pins.

The ARTEX Dockerfiles are more strongly pinned than the Strix Kali-rolling image for base layers and many security tools. However, resolved apt/apk package versions, final image digests, full SBOMs and scanner advisories still require actual image builds and scans. The pinned Go/source CI result does not establish these image-level facts.


### ARTEX image-level verification workflow

A parallel audit workflow now attempts the exact pinned ARTEX main, runner, worker and egress-proxy Dockerfiles. For each successful build it records image inspect metadata, installed Debian package versions, a Syft CycloneDX image SBOM and a Trivy 0.76.1 vulnerability/misconfiguration report. Build failures are retained as per-image logs and do not prevent the other image builds from being attempted. This workflow definition is committed; results remain pending until artifacts are fetched and inspected.


## Strix actual image SBOM and advisory results (2026-12-29)

The original Strix image built successfully at the pinned source SHA. Docker image ID: `sha256:fece4220a825faa666233461122b9925c5941f71ba4d86fa90ea9745e7e14f80`; Kali Rolling 2026.4; linux/amd64; 4,068,868,538 bytes.

Syft 1.20.0 generated an image CycloneDX SBOM with 5,697 package PURL entries: 1,799 npm, 1,636 Go, 1,064 Cargo, 932 Debian/Kali and 266 PyPI. There were 4,434 unique PURLs. License metadata was present for 2,062 entries and absent for 3,635; extracted identifiers were predominantly MIT, ISC, BSD-3-Clause, Apache-2.0, BSD-2-Clause and BlueOak-1.0.0. This is incomplete license coverage, not legal approval.

Trivy 0.76.1 scanned the image with its vulnerability DB downloaded at approximately 2026-12-29 10:52:59Z. Image findings: 233 total (0 Critical, 110 High, 103 Medium, 13 Low, 7 Unknown), 108 unique vulnerability IDs across 29 package names. Source/lockfile findings: 150 total (7 Critical, 62 High, 54 Medium, 27 Low). Critical source packages were AnyIO 4.14.1, Pillow 12.3.0 and PyJWT 2.13.0. These source-lock findings are not assumed to exist in the image; a locked Python environment SBOM/scan is being generated separately.

Full evidence and misconfiguration target context: [STRIX_IMAGE_SCAN_REPORT.md](STRIX_IMAGE_SCAN_REPORT.md). Artifact ZIP: [Strix image supply-chain evidence](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52504086132/artifacts/18136729116).

Caveats: first dpkg-query text output was malformed due shell interpolation, and the default-user nmap probe failed with `Operation not permitted`. The Syft SBOM provides the resolved package graph for this build; corrected package/version probes are included in a subsequent run. The image is not production-cleared.


## Strix locked Python application environment — generated SBOM

The separate Python environment workflow [run](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52505876568) produced [CycloneDX/SPDX artifacts](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52505876568/artifacts/18137333682) from the installed `uv.lock` environment on CPython 3.12.16. Syft found 138 package PURLs (130 PyPI, 6 NuGet, 1 LuaRocks, 1 Gem), with license metadata on 120 and missing on 18. `uv pip list` reported 118 packages.

The installed environment confirms AnyIO 4.14.1, Pillow 12.3.0 and PyJWT 2.13.0 are present. Trivy's source/lockfile scan reports seven Critical advisories for these installed versions (CVE IDs and fixed versions in STRIX_IMAGE_SCAN_REPORT.md). Trivy's scan of the mounted venv directory returned an empty result despite those packages; this is a scanner coverage gap and must not be treated as a clean result. The lockfile scan is the advisory source until scanner coverage is corrected.


## ARTEX source SBOM and scan (2026-12-29)

Syft 1.20.0 source SBOM at the exact ARTEX pin contains 786 package PURLs (593 npm, 170 Go, 23 GitHub) and 796 total components. License metadata is present on 589 package components and missing on 197. Trivy 0.76.1 source scan reported zero dependency vulnerabilities and 10 Dockerfile misconfigurations (3 High, 7 Low): High root-user findings in main, runner and egress-guard Dockerfiles; Low missing-HEALTHCHECK findings across seven images.

Artifact: [ARTEX source SBOMs and scan](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52505058892/artifacts/18139000205), SHA-256 `5555f112a21eec53bfc04c228f7a7c511f748b1253f0d80184827fb5939899d7`. This does not replace container-image SBOMs, which are being built/scanned separately.

## Generated SBOM and advisory evidence — 2026-12-29

These results are from exact-pin AEGIS audit workflows and inspected artifacts. They supersede earlier statements that no SBOMs or image scans had been generated.

### ARTEX source

- Syft 1.20.0 CycloneDX: 796 components, 786 package PURLs (593 npm, 170 Go, 23 GitHub).
- License metadata: 589/786 package components; 197 have no extracted license metadata.
- Trivy 0.76.1 source scan: zero dependency vulnerability findings reported; 10 Dockerfile misconfigurations (3 High root-user findings, 7 Low missing-HEALTHCHECK findings).
- Artifact: [ARTEX source SBOMs](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52505058892/artifacts/18139000205).

This does not establish a clean ARTEX image or complete advisory coverage. ARTEX main, runner, worker and egress-proxy image build/scan remains separate and pending in [parallel run #7](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52505716864).

### Strix image

- Original pinned image built: Kali Rolling 2026.4, linux/amd64; local ID `sha256:fece4220a825faa666233461122b9925c5941f71ba4d86fa90ea9745e7e14f80`; size 4,068,868,538 bytes.
- Syft image CycloneDX: 5,697 package PURLs; 4,434 unique PURLs; 2,062 package components with license metadata and 3,635 without.
- Trivy 0.76.1 image findings: 233 total (0 Critical, 110 High, 103 Medium, 13 Low, 7 Unknown), 108 unique vulnerability IDs across 29 package names.
- Artifact: [strix-image-supply-chain](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52504086132/artifacts/18136729116).

### Strix source and locked Python environment

- Trivy source/lockfile scan: 150 findings (7 Critical, 62 High, 54 Medium, 27 Low), 150 unique vulnerability IDs.
- Seven Critical findings affect AnyIO 4.14.1, Pillow 12.3.0 and PyJWT 2.13.0; fixed versions are AnyIO 4.14.2, Pillow 13.0.0 and PyJWT 2.14.0. CVE IDs and dependency paths are in [STRIX_IMAGE_SCAN_REPORT.md](STRIX_IMAGE_SCAN_REPORT.md).
- Separate CPython 3.12.16 installed-environment SBOM: 138 package PURLs, 120 with license metadata, 18 without; `uv pip list` reported 118 installed package records. Artifact: [Strix Python SBOM](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52505876568/artifacts/18137333682).
- Trivy's mounted-venv directory scan returned no findings despite vulnerable versions being installed. This is a scanner coverage gap; do not report the environment as clean.

### License and scanner caveats

SBOM license fields are extraction results, not legal conclusions. 197 ARTEX source components and 3,635 Strix image components lack extracted license metadata. Trivy results are tied to version 0.76.1 and its downloaded database snapshot from 2026-12-29. Findings can duplicate across multiple versions or embedded binaries; prioritize package reachability, runtime use and fixed-version availability. No scan proves absence of all vulnerabilities.


## ARTEX image-level SBOM and vulnerability scan

All four pinned ARTEX images (main, runner, worker, egress-proxy) built successfully. Syft image SBOMs cover 3,090 per-image package PURLs; 1,478 have extracted license metadata and 1,612 do not. Trivy 0.76.1 reported 7,890 findings across images: 64 Critical, 1,521 High, 3,362 Medium, 2,442 Low, 501 Unknown; 2,875 unique vulnerability IDs. Main image: 55 Critical/1,230 High; runner: 1 Critical/90 High; worker: 7 Critical/190 High; egress proxy: 1 Critical/11 High. See [ARTEX_IMAGE_SCAN_REPORT.md](ARTEX_IMAGE_SCAN_REPORT.md) and [artifact ZIP](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52505058892/artifacts/18137044774).

Main and runner Docker image configs run as root; worker and egress proxy use UID/GID 10001. This is a least-privilege issue to resolve or explicitly justify. The package inventory text file was malformed by a shell-format bug; Syft SBOMs are the authoritative package inventory for this run. Corrected package listing is pending. No production clearance is implied.

## ARTEX image-level SBOM and Trivy scan results

All four pinned ARTEX images built successfully in [parallel run #7](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52505716864). Artifact: [image SBOMs and Trivy reports](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52505716864/artifacts/18139321524), SHA-256 `c88e10bd827f96fec4b9b23bb14c69a53e6ff95f89c9a5d46e105f05d1c12c3e`. Per-image package/license counts and IDs are in [ARTEX_IMAGE_SCAN_REPORT.md](ARTEX_IMAGE_SCAN_REPORT.md).

| Image | Critical | High | Medium | Low | Unknown | Total |
|---|---:|---:|---:|---:|---:|---:|
| ARTEX main | 55 | 1,230 | 2,692 | 1,835 | 418 | 6,230 |
| ARTEX runner | 1 | 90 | 173 | 178 | 12 | 454 |
| ARTEX worker | 7 | 190 | 389 | 330 | 59 | 975 |
| ARTEX egress proxy | 1 | 11 | 108 | 99 | 12 | 231 |

These are per-image findings and repeat across bundled binaries/packages; do not sum them as unique CVEs. Main has 34 distinct Critical CVE IDs. ARTEX source-tree Trivy scan reported zero dependency CVEs, but image scans expose material findings in resolved OS packages and bundled binaries. Many Debian package results have no `FixedVersion` field and require vendor backport verification. Image SBOM license metadata: main 1,088/2,636; runner 106/112; worker 193/234; egress proxy 91/97. The dpkg text export was corrected and validated in [run #11](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52509000703), capturing 537/106/178/91 package rows. Syft CycloneDX and direct Debian package inventories are both available for the latest image snapshot.


## Direct versus transitive dependency counts

At the pinned revisions:
- **ARTEX Go:** `go.mod` declares 87 module requirements: 31 direct and 56 marked indirect. `go.sum` contains 238 checksum lines across 117 unique module paths. `github.com/Autumn-27/norma v0.4.11` is replaced by `github.com/BaaRai/Norma v0.4.15`; record the replacement as the effective module source/version.
- **Strix Python:** `pyproject.toml` declares 17 direct project dependencies. `uv.lock` contains 128 package records (including marker/platform/optional variants). The CPython 3.12.16 frozen environment installed 118 package records; the remainder of the lock records are not necessarily installed in that environment. The installed-environment SBOM has 138 PURLs due to scanner package components and ecosystem metadata; use the lock and `uv pip list` as the source for dependency resolution, not the raw SBOM component count alone.


### Corrected Strix resolved OS package inventory

The corrected Strix image probe captured 932 Debian/Kali package/version/architecture rows from the built image, matching the 932 Debian PURLs in Syft's image SBOM. Exact package list and representative runtime tool versions are recorded in [STRIX_IMAGE_SCAN_REPORT.md](STRIX_IMAGE_SCAN_REPORT.md). Nmap is present as a package but execution remains blocked by Operation not permitted; adb is not found. This is a runtime availability gap despite package inventory/SBOM presence.
