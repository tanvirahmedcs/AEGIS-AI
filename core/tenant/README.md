# Organization authorization foundation

The tenant package evaluates a user's active organization membership against a small explicit role/permission matrix. Owners and admins can manage memberships and approve assessments; operators can initiate assessments but cannot approve them; viewers are read-only.

The membership store is PostgreSQL-backed and the schema is in migration 003. This package is not yet wired into API resource handlers. Every future project, engagement, job, finding, evidence and report query must include organization scoping in SQL, not merely check a role in application code. Role checks alone do not provide tenant isolation.

The role matrix is intentionally conservative. MFA, invitation/activation workflow, ownership transfer, custom roles, audit integration and complete project/engagement permissions remain outstanding.
