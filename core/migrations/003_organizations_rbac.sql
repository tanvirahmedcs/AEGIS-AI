CREATE TABLE IF NOT EXISTS aegis_organizations(
 id UUID PRIMARY KEY,
 name TEXT NOT NULL CHECK(length(trim(name))>0),
 slug TEXT NOT NULL UNIQUE CHECK(length(trim(slug))>0),
 created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE TABLE IF NOT EXISTS aegis_memberships(
 organization_id UUID NOT NULL REFERENCES aegis_organizations(id) ON DELETE CASCADE,
 user_id UUID NOT NULL REFERENCES aegis_users(id) ON DELETE CASCADE,
 role TEXT NOT NULL CHECK(role IN('owner','admin','operator','viewer')),
 active BOOLEAN NOT NULL DEFAULT TRUE,
 created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 PRIMARY KEY(organization_id,user_id)
);
CREATE INDEX IF NOT EXISTS aegis_memberships_user_active_idx ON aegis_memberships(user_id,organization_id) WHERE active=TRUE;
