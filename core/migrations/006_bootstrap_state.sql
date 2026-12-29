CREATE TABLE IF NOT EXISTS aegis_bootstrap_state (
    singleton BOOLEAN PRIMARY KEY DEFAULT TRUE CHECK (singleton=TRUE),
    consumed_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    consumed_by UUID NOT NULL REFERENCES aegis_users(id)
);
