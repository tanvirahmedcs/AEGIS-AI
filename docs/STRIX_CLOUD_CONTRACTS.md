# Strix Cloud Command and API Request Contract Inventory

**Pinned source:** `usestrix/strix@1435efc26a73d0fcf7f8f2e572c610980716d71d`  
**Extractor run:** [run #52508396530](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52508396530)  
**Machine-readable artifact:** [strix-cloud-contracts.json](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52508396530/artifacts/18138203233)  
**Artifact ZIP SHA-256:** `3ec73357f8e27370065e3e9f51489a0b6f6a6564f724d8357484c78af0a0d737`

## Extracted command surface

The extractor imported the pinned `strix/interface/cloud/spec.py` directly, bypassing package-level dependencies, and serialized every `Cmd` declaration.

- 23 top-level command groups.
- 139 command definitions.
- HTTP methods: 65 GET, 43 POST, 15 DELETE, 13 PATCH, 3 PUT.
- 120 query parameter declarations and 166 body parameter declarations.
- 2 required query parameters and 39 required body parameters.
- 5 binary response commands.
- 3 commands with a wait/poll path.
- 1 command using wait-self behavior.
- 4 commands marked idempotent.
- Each command record includes group, command key, help text, HTTP method/path, query/body field names, types, required flags, CLI flags/help, binary output flag, wait path/self, response-link key and idempotency metadata.

## Command group counts

| Group | Commands |
|---|---:|
| analytics | 3 |
| audit | 1 |
| billing | 6 |
| chat | 16 |
| connectors | 5 |
| costs | 2 |
| domains | 15 |
| integrations | 5 |
| knowledge | 10 |
| license | 1 |
| llm-settings | 2 |
| org | 8 |
| pr-reviews | 6 |
| repos | 10 |
| scans | 16 |
| schedules | 7 |
| settings | 2 |
| supply-chain | 1 |
| tokens | 3 |
| uploads | 3 |
| vulns | 9 |
| webhooks | 6 |
| workspaces | 2 |
| **Total** | **139** |

## Integration interpretation

This completes the static **cloud CLI command key and request-shape inventory** at the pinned revision. AEGIS can use the JSON artifact as the source map for a cloud-command adapter, but must not invent missing response schemas.

Remaining work:
- The declarative spec does not define complete response JSON schemas or every API error payload.
- Inspect `strix/interface/cloud/runner.py` and related transport/auth code for pagination, retry, polling, binary download, token refresh and HTTP error semantics.
- Verify cloud operations against a dedicated test tenant or mocked HTTP server; do not use a production account or trigger billing/destructive commands.
- The local scan CLI is separate from the managed-cloud command surface. The `login/status/logout` device authorization flow is documented separately in STRIX_AUDIT.md.
- No live cloud API operation was executed by this extractor.

**Status:** source inspected and machine-extracted; not live integration tested.
