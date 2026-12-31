CREATE TABLE IF NOT EXISTS aegis_assessment_tasks (
 id UUID PRIMARY KEY,
 organization_id UUID NOT NULL REFERENCES aegis_organizations(id) ON DELETE CASCADE,
 project_id UUID NOT NULL,
 engagement_id UUID NOT NULL,
 authorization_id UUID NOT NULL,
 engine_id TEXT NOT NULL CHECK (engine_id IN ('artex','strix')),
 idempotency_key TEXT NOT NULL CHECK (length(trim(idempotency_key)) BETWEEN 1 AND 200),
 request JSONB NOT NULL CHECK (jsonb_typeof(request) = 'object'),
 status TEXT NOT NULL DEFAULT 'queued' CHECK (status IN ('queued','running','succeeded','failed','cancelled')),
 attempt INTEGER NOT NULL DEFAULT 0 CHECK (attempt >= 0),
 max_attempts INTEGER NOT NULL DEFAULT 3 CHECK (max_attempts BETWEEN 1 AND 10),
 available_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 lease_owner TEXT,
 lease_expires_at TIMESTAMPTZ,
 cancel_requested_at TIMESTAMPTZ,
 result JSONB,
 error_code TEXT,
 created_by UUID NOT NULL REFERENCES aegis_users(id),
 created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 started_at TIMESTAMPTZ,
 finished_at TIMESTAMPTZ,
 UNIQUE (organization_id, id),
 UNIQUE (organization_id, idempotency_key),
 FOREIGN KEY (organization_id, project_id) REFERENCES aegis_projects(organization_id,id) ON DELETE CASCADE,
 FOREIGN KEY (organization_id, engagement_id) REFERENCES aegis_engagements(organization_id,id) ON DELETE CASCADE,
 FOREIGN KEY (organization_id, authorization_id) REFERENCES aegis_authorizations(organization_id,id),
 CHECK ((status = 'running') = (lease_owner IS NOT NULL AND lease_expires_at IS NOT NULL)),
 CHECK (status NOT IN ('succeeded','failed','cancelled') OR finished_at IS NOT NULL),
 CHECK (result IS NULL OR jsonb_typeof(result) = 'object')
);
CREATE INDEX IF NOT EXISTS aegis_tasks_claim_idx
 ON aegis_assessment_tasks(available_at, created_at)
 WHERE status = 'queued';
CREATE INDEX IF NOT EXISTS aegis_tasks_org_created_idx
 ON aegis_assessment_tasks(organization_id, created_at DESC);
CREATE INDEX IF NOT EXISTS aegis_tasks_expired_lease_idx
 ON aegis_assessment_tasks(lease_expires_at)
 WHERE status = 'running';
