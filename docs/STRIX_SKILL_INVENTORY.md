# Strix Skill and Operational-Pack Inventory

**Source pin:** usestrix/strix@1435efc26a73d0fcf7f8f2e572c610980716d71d  
**Extraction workflow:** [skill inventory run #1](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52509876672)  
**Full per-file artifact:** [strix-skill-inventory](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52509876672/artifacts/18138749153)

## Coverage totals

- 78 built-in Markdown skill documents under strix/skills.
- 9 top-level operational skill packs under skills/, each with one SKILL.md.
- 87 Markdown records total.
- All 78 built-in documents have YAML frontmatter with name and description; five also declare a template field.
- All 9 operational packs have frontmatter with name, description, license and metadata.
- 283 fenced code blocks across the 87 documents.
- 20 distinct command tokens detected in fenced code; 201 distinct URL-like references were detected by the lexical extractor.
- 13 documents contain candidate environment-variable names.
- The static extractor emits SHA-256, byte/line counts, frontmatter, headings, command tokens, URLs, environment-variable candidates, path references and lexical risk indicators for each document.

### Built-in skill tree

| Category | Count |
|---|---:|
| analysis | 4 |
| cloud | 4 |
| coordination | 2 |
| custom | 4 |
| frameworks | 5 |
| protocols | 2 |
| reconnaissance | 3 |
| scan_modes | 4 |
| technologies | 7 |
| tooling | 13 |
| vulnerabilities | 30 |
| **Total** | **78** |

### Built-in skill documents

**analysis**
- strix/skills/analysis/counterevidence.md
- strix/skills/analysis/fix_verification.md
- strix/skills/analysis/severity_calibration.md
- strix/skills/analysis/source_aware_discovery.md

**cloud**
- strix/skills/cloud/aws.md
- strix/skills/cloud/azure.md
- strix/skills/cloud/gcp.md
- strix/skills/cloud/kubernetes.md

**coordination**
- strix/skills/coordination/root_agent.md
- strix/skills/coordination/source_aware_whitebox.md

**custom**
- strix/skills/custom/api_spec_testing.md
- strix/skills/custom/dependency_cve_scanning.md
- strix/skills/custom/npx_confusion.md
- strix/skills/custom/source_aware_sast.md

**frameworks**
- strix/skills/frameworks/django.md
- strix/skills/frameworks/fastapi.md
- strix/skills/frameworks/nestjs.md
- strix/skills/frameworks/nextjs.md
- strix/skills/frameworks/springboot.md

**protocols**
- strix/skills/protocols/graphql.md
- strix/skills/protocols/oauth.md

**reconnaissance**
- strix/skills/reconnaissance/asset_discovery.md
- strix/skills/reconnaissance/infrastructure_lifecycle.md
- strix/skills/reconnaissance/internal_network.md

**scan_modes**
- strix/skills/scan_modes/deep.md
- strix/skills/scan_modes/diff.md
- strix/skills/scan_modes/quick.md
- strix/skills/scan_modes/standard.md

**technologies**
- strix/skills/technologies/active_directory.md
- strix/skills/technologies/auth0.md
- strix/skills/technologies/electron_desktop_apps.md
- strix/skills/technologies/firebase.md
- strix/skills/technologies/grafana_prometheus.md
- strix/skills/technologies/llm_applications.md
- strix/skills/technologies/supabase.md

**tooling**
- strix/skills/tooling/agent_browser.md
- strix/skills/tooling/ffuf.md
- strix/skills/tooling/httpx.md
- strix/skills/tooling/hurl.md
- strix/skills/tooling/hypothesis.md
- strix/skills/tooling/katana.md
- strix/skills/tooling/naabu.md
- strix/skills/tooling/nmap.md
- strix/skills/tooling/nuclei.md
- strix/skills/tooling/opengrep.md
- strix/skills/tooling/python.md
- strix/skills/tooling/sqlmap.md
- strix/skills/tooling/subfinder.md

**vulnerabilities**
- strix/skills/vulnerabilities/agentic_system_security.md
- strix/skills/vulnerabilities/argument_injection.md
- strix/skills/vulnerabilities/authentication_jwt.md
- strix/skills/vulnerabilities/broken_function_level_authorization.md
- strix/skills/vulnerabilities/browser_security.md
- strix/skills/vulnerabilities/business_logic.md
- strix/skills/vulnerabilities/csrf.md
- strix/skills/vulnerabilities/header_injection.md
- strix/skills/vulnerabilities/http_request_smuggling.md
- strix/skills/vulnerabilities/idor.md
- strix/skills/vulnerabilities/information_disclosure.md
- strix/skills/vulnerabilities/insecure_deserialization.md
- strix/skills/vulnerabilities/insecure_file_uploads.md
- strix/skills/vulnerabilities/llm_prompt_injection.md
- strix/skills/vulnerabilities/mass_assignment.md
- strix/skills/vulnerabilities/nosql_injection.md
- strix/skills/vulnerabilities/open_redirect.md
- strix/skills/vulnerabilities/path_traversal_lfi_rfi.md
- strix/skills/vulnerabilities/prototype_pollution.md
- strix/skills/vulnerabilities/query_language_injection.md
- strix/skills/vulnerabilities/race_conditions.md
- strix/skills/vulnerabilities/rce.md
- strix/skills/vulnerabilities/semantic_confusion.md
- strix/skills/vulnerabilities/sql_injection.md
- strix/skills/vulnerabilities/ssrf.md
- strix/skills/vulnerabilities/ssti.md
- strix/skills/vulnerabilities/subdomain_takeover.md
- strix/skills/vulnerabilities/weak_password_detection.md
- strix/skills/vulnerabilities/xss.md
- strix/skills/vulnerabilities/xxe.md

## Operational skill packs

The nine top-level packs are:

1. skills/api-security-testing/SKILL.md
2. skills/application-security-testing/SKILL.md
3. skills/ci-security-scanning-with-strix/SKILL.md
4. skills/find-security-vulnerabilities-in-code/SKILL.md
5. skills/fix-security-vulnerabilities-with-strix/SKILL.md
6. skills/managed-pentesting-with-strix/SKILL.md
7. skills/owasp-top-10-testing/SKILL.md
8. skills/penetration-testing-with-strix/SKILL.md
9. skills/web-app-penetration-testing/SKILL.md

## Runtime tool-availability cross-check

The pinned Strix Dockerfile and the latest built-image package inventory were compared with command references in skill documents:

| Skill/tool reference | Image evidence | Disposition |
|---|---|---|
| kubectl in cloud/kubernetes.md | Not installed by containers/Dockerfile; no kubectl package in the 932-row Debian/Kali inventory | Confirmed documentation/runtime gap in stock sandbox |
| nmap in tooling/nmap.md and internal-network/AD skills | Package nmap 7.993+dfsg-1kali1 is installed; root-user version probe fails at /usr/lib/nmap/nmap with Operation not permitted | Installed but execution is not verified; capability/wrapper behavior must be fixed or explicitly documented |
| nuclei | Installed, version 3.11.1 | Version probe succeeds |
| subfinder | Installed, version 2.17.0 | Version probe succeeds |
| naabu | Installed, version 2.7.0-0kali1 | Package present; version output should be captured by a more robust probe |
| ffuf | Installed, version 2.3.0-1 | Version probe succeeds |
| sqlmap | Installed, version 1.10.12 | Version probe succeeds |
| httpx, katana, gospider, interactsh-client | Installed as Go binaries in the image | Tool probes are present; some banner-only probes do not expose a semantic version |
| opengrep | Installed, version 1.31.0 | Version probe succeeds |
| gitleaks | Installed, version 8.30.1 | Version probe succeeds |
| agent-browser | Installed, version 0.26.0 | Version probe succeeds |
| node/npm | Node 24.24.0, npm 12.2.3 | Version probes succeed |
| Python/uv | Python 3.14.11, uv 0.14.0 | Version probes succeed |
| Go | Go is installed; the probe used an invalid -version flag, while govulncheck reports Go 1.27.5 | Correct the Go version probe before asserting the exact toolchain version |

The Kubernetes gap is confirmed from the pinned Dockerfile itself: it does not install kubectl. The Nmap failure is an execution problem despite package presence; the Dockerfile's setcap target is $(which nmap), while the runtime error names /usr/lib/nmap/nmap. Inspect the wrapper and actual binary capabilities before changing the image.

## Lexical review flags

The extractor marked documents containing network references, filesystem/process language, credential terminology, MCP/remote-tool references and state-change terminology. These are deliberately broad lexical flags. They are not counts of executable actions, actual credentials, network calls or destructive behavior. The full artifact contains per-file details and hashes.

## Interpretation and remaining work

This completes the Markdown file inventory at the pinned source revision. It does **not** complete runtime behavior analysis for each skill. For every skill, AEGIS still needs to map referenced tools to actual registry functions, check whether the tool exists in the selected runtime, inspect the Python implementation and sandbox permissions, identify credentials and environment variables, determine network destinations and file-system side effects, and test scope/approval behavior. The missing kubectl and nonfunctional Nmap probe must be addressed before claiming full Kubernetes/internal-network skill parity.

## Per-skill dependency extraction and stock-image gap analysis

A second extractor parsed all 87 Markdown documents and records dependency sections, code lines, environment-variable references, install commands and mentioned binaries. Evidence: [skill dependency workflow run #4](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52511238226), [JSON artifact](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52511238226/artifacts/18139398154).

| Metric | Result |
|---|---:|
| Documents with code blocks/lines | 52 |
| Extracted code lines | 1,241 |
| Documents with dependency sections | 29 |
| Dependency-section lines | 360 |
| Documents with environment-variable references | 27 |
| Environment-variable references | 78 |
| Unique environment-variable names | 71 |
| Documents with install commands | 4 |
| Install command references | 12 |
| Documents mentioning binaries | 72 |
| Binary references | 208 |
| Unique binary names | 36 |
| Documents mentioning MCP | 6 |

### Missing binaries referenced by skills

Cross-checking the 36 mentioned binary names against the exact pinned Dockerfile and the latest 932-row package inventory identifies ten missing commands:

| Missing binary | Skills that reference it |
|---|---|
| adb | vulnerabilities/authentication_jwt |
| aws | cloud/aws; cloud/kubernetes; reconnaissance/asset_discovery; technologies/grafana_prometheus; tooling/httpx; vulnerabilities/http_request_smuggling; vulnerabilities/ssrf; vulnerabilities/weak_password_detection |
| az | cloud/azure |
| docker | cloud/kubernetes; reconnaissance/internal_network; vulnerabilities/agentic_system_security; vulnerabilities/information_disclosure; vulnerabilities/rce; vulnerabilities/ssrf; vulnerabilities/xxe; multiple top-level operational packs |
| gcloud | cloud/gcp |
| hashcat | technologies/active_directory |
| helm | cloud/kubernetes |
| john | technologies/active_directory |
| kubectl | cloud/gcp; cloud/kubernetes |
| terraform | cloud/gcp; tooling/opengrep; vulnerabilities/subdomain_takeover |

These are documented command references, not proof that every scan requires every binary. However, the pinned image does not install these tools, and several skill documents assume they are available. The AWS skill explicitly states that awscli is present in the sandbox, but the Dockerfile does not install AWS CLI and the package inventory contains no awscli package. Azure CLI, Google Cloud SDK, Terraform, Helm, Docker CLI, hashcat, John the Ripper and Android adb are also absent from the image build instructions/package inventory.

### Additional install-on-demand references

Twelve install command references appear in four documents:
- aws: pip requirements and cloudsplaining; notably, no AWS CLI installation command despite the claim that awscli is already present.
- npx-confusion: npm exec invocation for the test package.
- active_directory: kerbrute, BloodHound CE collector, bloodyAD, Certipy, Coercer, Impacket, ldapdomaindump and NetExec.
- hurl: brew install hurl, which is not a native Kali/Debian package-manager instruction.

The image includes dirsearch, Chromium/Playwright support, Nmap, Nuclei, Subfinder, Naabu, ffuf, sqlmap, HTTPX, Katana, Gospider, Interactsh, Go, Python, Node/npm, Gitleaks, Trivy and Opengrep. Nmap remains installed-but-not-executable under the root probe. The exact tool versions and package inventory are in the Strix image scan report.

**Disposition:** the Markdown inventory is complete, but the default image does not provide full skill parity. AEGIS must either add and pin the missing tools (then rebuild and rescan), or mark the affected skills unavailable unless their dependency is provisioned. Do not silently substitute another tool or claim a skill is fully operational when a required binary is absent.
