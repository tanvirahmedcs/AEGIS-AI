package tenant

import (
	"context"
	"database/sql"
)

type PostgresStore struct{ db *sql.DB }

func NewPostgresStore(db *sql.DB) (*PostgresStore, error) {
	if db == nil {
		return nil, sql.ErrConnDone
	}
	return &PostgresStore{db: db}, nil
}
func (p *PostgresStore) Membership(ctx context.Context, userID, orgID string) (Membership, error) {
	var m Membership
	err := p.db.QueryRowContext(ctx, "SELECT organization_id::text,user_id::text,role,active FROM aegis_memberships WHERE user_id=$1::uuid AND organization_id=$2::uuid", userID, orgID).Scan(&m.OrganizationID, &m.UserID, &m.Role, &m.Active)
	return m, err
}
