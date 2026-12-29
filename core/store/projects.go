package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"github.com/tanvirahmedcs/AEGIS-AI/core/domain"
	"strings"
)

var ErrNotFound = errors.New("resource not found")

type ProjectStore struct{ db *sql.DB }

func NewProjectStore(db *sql.DB) (*ProjectStore, error) {
	if db == nil {
		return nil, errors.New("database is required")
	}
	return &ProjectStore{db: db}, nil
}
func (s *ProjectStore) CreateProject(ctx context.Context, p domain.Project) error {
	if err := p.Validate(); err != nil {
		return err
	}
	status := p.Status
	if status == "" {
		status = domain.ProjectActive
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO aegis_projects(id,organization_id,name,slug,description,status,created_by) VALUES($1::uuid,$2::uuid,$3,$4,$5,$6,$7::uuid)`, p.ID, p.OrganizationID, strings.TrimSpace(p.Name), strings.TrimSpace(p.Slug), p.Description, status, p.CreatedBy)
	if err != nil {
		return fmt.Errorf("create project: %w", err)
	}
	return nil
}
func (s *ProjectStore) GetProject(ctx context.Context, orgID, projectID string) (domain.Project, error) {
	var p domain.Project
	err := s.db.QueryRowContext(ctx, `SELECT id::text,organization_id::text,name,slug,description,status,created_by::text,created_at,updated_at FROM aegis_projects WHERE organization_id=$1::uuid AND id=$2::uuid`, orgID, projectID).Scan(&p.ID, &p.OrganizationID, &p.Name, &p.Slug, &p.Description, &p.Status, &p.CreatedBy, &p.CreatedAt, &p.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Project{}, ErrNotFound
	}
	return p, err
}
func (s *ProjectStore) ListProjects(ctx context.Context, orgID string, limit int) ([]domain.Project, error) {
	if limit < 1 || limit > 200 {
		limit = 50
	}
	rows, err := s.db.QueryContext(ctx, `SELECT id::text,organization_id::text,name,slug,description,status,created_by::text,created_at,updated_at FROM aegis_projects WHERE organization_id=$1::uuid ORDER BY created_at DESC,id LIMIT $2`, orgID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]domain.Project, 0)
	for rows.Next() {
		var p domain.Project
		if err := rows.Scan(&p.ID, &p.OrganizationID, &p.Name, &p.Slug, &p.Description, &p.Status, &p.CreatedBy, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		result = append(result, p)
	}
	return result, rows.Err()
}
func (s *ProjectStore) CreateEngagement(ctx context.Context, e domain.Engagement) error {
	if err := e.Validate(); err != nil {
		return err
	}
	status := e.Status
	if status == "" {
		status = domain.EngagementDraft
	}
	// Composite FK ensures project belongs to the same organization.
	_, err := s.db.ExecContext(ctx, `INSERT INTO aegis_engagements(id,organization_id,project_id,name,description,status,authorization_record_id,starts_at,ends_at,created_by)
VALUES($1::uuid,$2::uuid,$3::uuid,$4,$5,$6,NULLIF($7,'')::uuid,$8,$9,$10::uuid)`, e.ID, e.OrganizationID, e.ProjectID, strings.TrimSpace(e.Name), e.Description, status, e.AuthorizationRecordID, e.StartsAt, e.EndsAt, e.CreatedBy)
	if err != nil {
		return fmt.Errorf("create engagement: %w", err)
	}
	return nil
}
func (s *ProjectStore) GetEngagement(ctx context.Context, orgID, engagementID string) (domain.Engagement, error) {
	var e domain.Engagement
	err := s.db.QueryRowContext(ctx, `SELECT id::text,organization_id::text,project_id::text,name,description,status,COALESCE(authorization_record_id::text,''),starts_at,ends_at,created_by::text,created_at,updated_at FROM aegis_engagements WHERE organization_id=$1::uuid AND id=$2::uuid`, orgID, engagementID).
		Scan(&e.ID, &e.OrganizationID, &e.ProjectID, &e.Name, &e.Description, &e.Status, &e.AuthorizationRecordID, &e.StartsAt, &e.EndsAt, &e.CreatedBy, &e.CreatedAt, &e.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Engagement{}, ErrNotFound
	}
	return e, err
}
