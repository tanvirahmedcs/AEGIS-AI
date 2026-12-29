# Authorization and scope policy

The policy package validates authorization records and evaluates HTTP(S) URL scheme, hostname/IP/CIDR and effective port against explicit include/exclude scope and validity windows. Records are persisted with organization/project/assessment identifiers, approver, evidence reference, validity and JSON scope.

**Critical limitation:** URL evaluation alone is not sufficient to authorize network execution. Workers must independently resolve and validate every A/AAAA result, re-check redirects and DNS rebinding, enforce excluded/reserved IP ranges, validate every connection destination at the egress boundary, and apply scope to all protocols/tools. No assessment dispatch is enabled by this package. Approval identity and role checks must be performed before creating a record; the repository does not itself prove the approver had permission.
