CREATE TABLE IF NOT EXISTS aegis_projects(
 id UUID PRIMARY KEY,
 organization_id UUID NOT NULL REFERENCES aegis_organizations(id) ON DELETE CASCADE,
 name TEXT NOT NULL CHECK(length(trim(name))>0),
 slug TEXT NOT NULL CHECK(length(trim(slug))>0),
 description TEXT NOT NULL DEFAULT '',
 status TEXT NOT NULL DEFAULT 'active' CHECK(status IN('active','archived')),
 created_by UUID NOT NULL REFERENCES aegis_users(id),
 created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 UNIQUE(organization_id,id),
 UNIQUE(organization_id,slug)
);
CREATE INDEX IF NOT EXISTS aegis_projects_org_created_idx ON aegis_projects(organization_id,created_at DESC);
CREATE TABLE IF NOT EXISTS aegis_engagements(
 id UUID PRIMARY KEY,
 organization_id UUID NOT NULL REFERENCES aegis_organizations(id) ON DELETE CASCADE,
 project_id UUID NOT NULL,
 name TEXT NOT NULL CHECK(length(trim(name))>0),
 description TEXT NOT NULL DEFAULT '',
 status TEXT NOT NULL DEFAULT 'draft' CHECK(status IN('draft','authorized','paused','closed')),
 authorization_record_id UUID,
 starts_at TIMESTAMPTZ,
 ends_at TIMESTAMPTZ,
 created_by UUID NOT NULL REFERENCES aegis_users(id),
 created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 UNIQUE(organization_id,id),
 FOREIGN KEY(organization_id,project_id) REFERENCES aegis_projects(organization_id,id) ON DELETE CASCADE,
 CHECK(ends_at IS NULL OR starts_at IS NULL OR ends_at>starts_at),
 CHECK(status<>'authorized' OR authorization_record_id IS NOT NULL)
);
CREATE INDEX IF NOT EXISTS aegis_engagements_org_project_idx ON aegis_engagements(organization_id,project_id,created_at DESC);
