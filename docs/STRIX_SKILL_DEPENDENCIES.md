# Strix Skill-by-Skill Operational Dependency Inventory

**Pinned source:** `usestrix/strix@1435efc26a73d0fcf7f8f2e572c610980716d71d`  
**Extractor run:** [run #52511238226](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52511238226)  
**Machine-readable artifact:** [strix-skill-dependency-inventory.json](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52511238226/artifacts/18139398154)  
**Artifact ZIP SHA-256:** `ec5f673485ef09a3c1825b628df2b86fa367ea9bbe7dbc18e16f3be9deb219a5`

## Coverage

- 78 built-in skill Markdown documents under `strix/skills/`.
- 9 top-level operational skill packs under `skills/*/SKILL.md`.
- 87 documents total.
- 72 documents mention one or more known executable/tool names; 36 distinct binary names were found.
- 27 documents contain environment-variable-like uppercase tokens; 71 distinct tokens were extracted. These are candidates, not all confirmed runtime environment variables (some are protocol names/constants).
- 4 documents contain explicit install command lines (11 lines total).
- 29 documents contain text under headings matching requirements/prerequisites/dependencies/install/setup/tool/environment.
- 6 documents mention MCP.

## Top-level operational skill packs

1. `api-security-testing`
2. `application-security-testing`
3. `ci-security-scanning-with-strix`
4. `find-security-vulnerabilities-in-code`
5. `fix-security-vulnerabilities-with-strix`
6. `managed-pentesting-with-strix`
7. `owasp-top-10-testing`
8. `penetration-testing-with-strix`
9. `web-app-penetration-testing`

## Referenced executable/tool names

The 36 distinct names mentioned across the skill corpus are:

`adb`, `aws`, `az`, `chromium`, `curl`, `dirsearch`, `docker`, `ffuf`, `gcloud`, `git`, `gitleaks`, `go`, `gospider`, `govulncheck`, `hashcat`, `helm`, `httpx`, `interactsh-client`, `john`, `jq`, `katana`, `kubectl`, `naabu`, `nmap`, `node`, `npm`, `nuclei`, `opengrep`, `openssl`, `playwright`, `python`, `python3`, `sqlmap`, `subfinder`, `terraform`, `trivy`.

These are mentions/references in skill documents, not proof every binary is required by every skill or installed in the sandbox. The pinned sandbox Dockerfile installs a subset. Cloud CLIs (`aws`, `az`, `gcloud`), Kubernetes/Terraform tools (`kubectl`, `helm`, `terraform`), Android `adb`, password tools (`hashcat`, `john`) and `dirsearch` are not explicitly installed by the inspected base Dockerfile and may require an external environment or separate approved installation. Verify actual image probes in the corrected container inventory before claiming availability.

## Operational dependency interpretation

- Built-in skills are Markdown instruction packs loaded by the agent; they are not independent executables.
- A skill may describe optional tools, environment variables, credentials, API access or target-side prerequisites.
- A mentioned executable may be bundled in the sandbox, available on the host, provided through an MCP server, or simply an optional instruction. The JSON artifact preserves per-file context so these categories can be reconciled manually.
- Skill documents frequently do not pin tool versions. The Dockerfile and lockfiles determine bundled versions; optional host/MCP tools need separate version and license records.
- Explicit installation commands in skill text are not automatically executed by the agent. AEGIS must not auto-install or execute them without policy and approval.
- No skill was executed against a live target during this audit. This is source inventory only.

## Verification status

**Source inspected:** all 78 built-in skill docs and 9 top-level skill packs were parsed by the pinned-source extractor.  
**Upstream CI verified:** Strix test/lint/package workflows pass as documented separately.  
**Locally reproduced:** no individual skill execution is claimed.  
**Integration tested:** none through AEGIS.  
**Not verified:** every tool/skill execution path, optional credential/API dependency, target-side prerequisite and MCP skill behavior.  
**Blocked:** full runtime validation of optional binaries not bundled in the sandbox without a controlled lab and explicit service credentials.

The machine-readable artifact is the per-skill record; it includes source path, frontmatter, headings, candidate environment tokens, mentioned binaries, install commands, dependency-section text, code lines and MCP mention.
