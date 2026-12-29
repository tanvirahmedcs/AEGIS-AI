# Strix Audit — pinned source inventory and open contracts

**Pin:** `usestrix/strix@1435efc26a73d0fcf7f8f2e572c610980716d71d`. Source-inspection status only; not runtime verification.

## Confirmed inventory

| Area | Source locations | Confirmed facts | Status |
|---|---|---|---|
| CLI/cloud | `strix/interface/main.py`, `cli_args.py`, `cli.py`, `platform_cli.py` | Scan CLI includes multiple target types, target files, instructions, skills, external skill dirs, workspace mounts, interactive modes and fail-on severity. | Full parser/cloud command tree open |
| Agents | `strix/agents/factory.py`, `prompt.py`, `core/runner.py`, `core/agents.py`, `core/sessions.py` | Root/child agent factory and native runner/session model. 44 base function-tool names enumerated previously. | Partial; SDK/dynamic tools open |
| MCP | `strix/tools/mcp/{config,loader,client,registry,agent_tools}.py` | Dynamic per-run registry, discovery, sessions and reconnect. | Partial |
| Skills | `strix/skills/`, `skills/*/SKILL.md` | 78 built-in skill docs plus 9 top-level operational packs. | Per-file dependencies and side effects open |
| Docker | `containers/Dockerfile` | Kali rolling base; runtime package declarations; builder tools include httpx, vulnx, gospider, interactsh-client, govulncheck via `@latest`, Katana v1.8.0, Gitleaks v8.30.1. | Declared only; resolved image inventory open |
| TUI | `strix/interface/tui/` | Protocol v3, Go sidecar/Python backend. | Full messages, commands, events and state transitions open |
| Viewer | `strix/interface/viewer/server.py`, `auth.py`, frontend | Capability/session-cookie model; partial POST/GET paths documented in deep dive. | Full route/auth/DTO/stream map open |
| LLM/config | `strix/llm/`, `strix/config/`, `pyproject.toml` | LiteLLM/provider and effort-model settings; approvals, dedupe and context controls. | Complete config/env/provider matrix open |

## Manifest-derived dependency facts

Pinned `pyproject.toml`: package `strix-agent` 1.8.1, Apache-2.0, Python `>=3.12`. Runtime dependency constraints include `openai-agents[litellm]>=0.19.0,<0.20`, `openai>=2.45.0,<3`, `litellm>=1.111.0`, `google-auth>=2.0.0`, `boto3>=1.28.0`, `pydantic>=2.11.3`, `pydantic-settings>=2.13.0`, `docker>=7.1.0`, `requests>=2.32.0`, `cvss>=3.2`, `caido-sdk-client>=0.2.0`, `reportlab>=4.0`, `pypdf>=5.0`, `cryptography>=48.0.1,<49`, `pyyaml>=6.0`, plus other dependencies. Dev requirements include pytest, pytest-asyncio, ruff, mypy, pyright and Bandit. `uv.lock` is the resolved graph; exact versions and transitive licenses require parsing/scanning that lock at the pinned commit.

## Required per-skill evidence

For all 78 built-ins and 9 top-level packs: exact path/name, loader precedence, tools/binaries and versions, install source, env/credentials, network destinations, filesystem reads/writes, artifacts, external side effects, scope/approval requirements, destructive risk, MCP/browser/Caido/cloud dependencies, prompt-only versus executable behavior, and validation tests. Counts are inventory facts, not proof every skill's behavior has been reviewed.

## Docker, binary and SBOM status

Dockerfile declarations are not a resolved binary inventory. Kali rolling and mutable `@latest` references require a real image build, digest capture, package query, executable version probing and provenance collection. No image was built, no SBOM generated, and no advisory scan performed.

## TUI and viewer gaps

TUI protocol v3 message families include message envelope, agent, connection, event, hello, approval, snapshot, state update, collection bootstrap/operation/delta, command error and command result. Need every field, enum, direction, command, event, state transition and overlay binding.

Observed viewer POST dispatch paths: `/api/event`, `/api/auth/otp/start`, `/api/auth/otp/verify`, `/api/auth/forget`, `/api/report/send`, `/api/feedback`, `/api/agents/steer`, `/api/approvals/decide`; GET includes `/api/runs` and `/api/capabilities`. These are partial observations, not a complete route table. Extract method/path, request/response schema, auth guard, side effects, streaming and frontend consumer.

## Runtime status

No Strix tests/builds executed. Docker/Podman absent; outbound DNS unavailable; Python 3.13.5 does not match CI matrix Python 3.12/3.14; Node 22 does not match viewer CI Node 24. No pinned checkout, image, SBOM, resolved package versions or advisory results exist. Environment block, not test failure/pass.


## Upstream CI evidence for exact pin

GitHub Actions evidence for the pinned revision:
- CI run #1302: lint job passed uv lock check, Ruff lint/format, mypy and Bandit.
- Python pytest jobs passed on Python 3.12 and 3.14.
- TUI job passed gofmt, `go vet ./...`, `CGO_ENABLED=0 go build` and `go test -race ./...`.
- Viewer job passed `npm ci`, `npm run build` and committed static bundle consistency.
- Wheel job passed `uv build --wheel`, packaged TUI/viewer checks, clean-environment install/CLI checks and Vertex AI/Bedrock dependency checks.
- Binary run #189 passed `make tui-build`, PyInstaller build, `dist/strix --version` and provider dependency checks.

Links: [Strix CI #1302](https://github.com/usestrix/strix/actions/runs/51636809258), [Binary #189](https://github.com/usestrix/strix/actions/runs/51636809054).

This confirms those workflow jobs passed at the pinned revision. It does not establish Docker image build success, exact installed security binary versions, SBOM, advisory completeness or every skill's operational behavior.


### Locked dependency inventory and test output

The pinned `uv.lock` has **128 package records** (including duplicate package names at different version/marker combinations); exact name/version records and lock blob SHA are in [DEPENDENCY_INVENTORY.md](DEPENDENCY_INVENTORY.md). The lockfile has no `license =` fields, so package licenses require artifact/metadata scanning.

The two upstream pytest jobs each reported **3,077 passed, 3 xfailed, 121 warnings**: Python 3.12.16 in 300.38 seconds and Python 3.14.11 in 322.54 seconds. The warnings include Pydantic TypedDict ReadOnly warnings and LiteLLM/Pydantic deprecated attribute access. The CI job succeeded; xfailed tests were expected failures, not skips. See [run #1302](https://github.com/usestrix/strix/actions/runs/51636809258).


### Strix test output detail

Both pytest jobs passed with 3,077 passed, 3 xfailed and 121 warnings on CPython 3.12.16 and 3.14.11. Warnings included Pydantic TypedDict ReadOnly warnings and LiteLLM/Pydantic deprecated instance-attribute access. The workflow ran on Ubuntu 26.04. See the exact CI run link above.
