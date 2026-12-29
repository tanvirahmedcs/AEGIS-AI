CREATE TABLE IF NOT EXISTS aegis_authorizations(
 id UUID PRIMARY KEY,
 organization_id UUID NOT NULL REFERENCES aegis_organizations(id) ON DELETE CASCADE,
 project_id UUID NOT NULL,
 assessment_id UUID NOT NULL,
 approved_by UUID NOT NULL REFERENCES aegis_users(id),
 approval_evidence TEXT NOT NULL CHECK(length(trim(approval_evidence))>0),
 valid_from TIMESTAMPTZ NOT NULL,
 expires_at TIMESTAMPTZ NOT NULL,
 scope JSONB NOT NULL,
 created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 CONSTRAINT aegis_authorizations_validity CHECK(valid_from<expires_at),
 CONSTRAINT aegis_authorizations_scope_object CHECK(jsonb_typeof(scope)='object'),
 UNIQUE(organization_id,id),
 UNIQUE(organization_id,project_id,assessment_id),
 FOREIGN KEY(organization_id,project_id) REFERENCES aegis_projects(organization_id,id) ON DELETE CASCADE
);
CREATE INDEX IF NOT EXISTS aegis_authorizations_active_idx ON aegis_authorizations(organization_id,expires_at DESC);
ALTER TABLE aegis_engagements ADD CONSTRAINT aegis_engagement_authorization_fk
 FOREIGN KEY(organization_id,authorization_record_id) REFERENCES aegis_authorizations(organization_id,id);
