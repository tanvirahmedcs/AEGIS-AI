CREATE TABLE IF NOT EXISTS aegis_audit_events (
    id BIGSERIAL PRIMARY KEY,
    organization_id TEXT NOT NULL,
    actor_id TEXT NOT NULL,
    action TEXT NOT NULL,
    resource_type TEXT NOT NULL,
    resource_id TEXT NOT NULL,
    occurred_at TIMESTAMPTZ NOT NULL,
    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
    previous_hash TEXT NOT NULL DEFAULT '',
    event_hash TEXT NOT NULL,
    UNIQUE (organization_id, id)
);
CREATE INDEX IF NOT EXISTS aegis_audit_org_time_idx
    ON aegis_audit_events (organization_id, occurred_at DESC);
CREATE OR REPLACE FUNCTION aegis_reject_audit_mutation() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    RAISE EXCEPTION 'aegis audit events are append-only';
END;
$$;
DROP TRIGGER IF EXISTS aegis_audit_no_update ON aegis_audit_events;
CREATE TRIGGER aegis_audit_no_update BEFORE UPDATE OR DELETE ON aegis_audit_events
FOR EACH ROW EXECUTE FUNCTION aegis_reject_audit_mutation();
