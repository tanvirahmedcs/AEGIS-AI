package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/tanvirahmedcs/AEGIS-AI/core/policy"
	"time"
)

type AuthorizationStore struct{ db *sql.DB }

func NewAuthorizationStore(db *sql.DB) (*AuthorizationStore, error) {
	if db == nil {
		return nil, errors.New("database is required")
	}
	return &AuthorizationStore{db: db}, nil
}
func (s *AuthorizationStore) Create(ctx context.Context, a policy.Authorization) error {
	if err := a.Validate(); err != nil {
		return err
	}
	scope, err := json.Marshal(a.Scope)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO aegis_authorizations(id,organization_id,project_id,assessment_id,approved_by,approval_evidence,valid_from,expires_at,scope)
VALUES($1::uuid,$2::uuid,$3::uuid,$4::uuid,$5::uuid,$6,$7,$8,$9::jsonb)`, a.ID, a.OrganizationID, a.ProjectID, a.AssessmentID, a.ApprovedBy, a.ApprovalEvidence, a.ValidFrom, a.ExpiresAt, scope)
	if err != nil {
		return fmt.Errorf("create authorization record: %w", err)
	}
	return nil
}
func (s *AuthorizationStore) Get(ctx context.Context, orgID, id string) (policy.Authorization, error) {
	var a policy.Authorization
	var raw []byte
	err := s.db.QueryRowContext(ctx, `SELECT id::text,organization_id::text,project_id::text,assessment_id::text,approved_by::text,approval_evidence,valid_from,expires_at,scope FROM aegis_authorizations WHERE organization_id=$1::uuid AND id=$2::uuid`, orgID, id).
		Scan(&a.ID, &a.OrganizationID, &a.ProjectID, &a.AssessmentID, &a.ApprovedBy, &a.ApprovalEvidence, &a.ValidFrom, &a.ExpiresAt, &raw)
	if errors.Is(err, sql.ErrNoRows) {
		return policy.Authorization{}, ErrNotFound
	}
	if err != nil {
		return policy.Authorization{}, err
	}
	if err := json.Unmarshal(raw, &a.Scope); err != nil {
		return policy.Authorization{}, fmt.Errorf("decode authorization scope: %w", err)
	}
	return a, nil
}
func (s *AuthorizationStore) Evaluate(ctx context.Context, orgID, id, target string, at time.Time) (policy.Decision, error) {
	a, err := s.Get(ctx, orgID, id)
	if err != nil {
		return policy.Decision{Allowed: false, Reason: "authorization_not_found"}, err
	}
	return a.Evaluate(target, at), nil
}
