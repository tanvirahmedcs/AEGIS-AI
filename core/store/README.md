# Durable audit storage

`store.Postgres` provides a PostgreSQL-backed append-only audit log with a per-organization SHA-256 hash chain. Appends use a PostgreSQL transaction-scoped advisory lock per organization to serialize concurrent writers. The migration installs a trigger rejecting updates and deletes.

The chain is tamper-evident, not tamper-proof against a database superuser who can disable triggers and rewrite all hashes. Production deployments should export periodic signed checkpoints to an independently controlled immutable store.

The current API executable does not yet wire this store into request handling. Authentication, authorization, and dispatch events must be connected before this is considered an operational audit system.
