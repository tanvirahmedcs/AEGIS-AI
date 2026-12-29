package domain

import (
	"errors"
	"strings"
	"time"
)

var ErrInvalidResource = errors.New("invalid resource")

type ProjectStatus string

const (
	ProjectActive   ProjectStatus = "active"
	ProjectArchived ProjectStatus = "archived"
)

type EngagementStatus string

const (
	EngagementDraft      EngagementStatus = "draft"
	EngagementAuthorized EngagementStatus = "authorized"
	EngagementPaused     EngagementStatus = "paused"
	EngagementClosed     EngagementStatus = "closed"
)

type Project struct {
	ID             string
	OrganizationID string
	Name           string
	Slug           string
	Description    string
	Status         ProjectStatus
	CreatedBy      string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}
type Engagement struct {
	ID                    string
	OrganizationID        string
	ProjectID             string
	Name                  string
	Description           string
	Status                EngagementStatus
	AuthorizationRecordID string
	StartsAt              *time.Time
	EndsAt                *time.Time
	CreatedBy             string
	CreatedAt             time.Time
	UpdatedAt             time.Time
}

func (p Project) Validate() error {
	if strings.TrimSpace(p.OrganizationID) == "" || strings.TrimSpace(p.Name) == "" || strings.TrimSpace(p.Slug) == "" || strings.TrimSpace(p.CreatedBy) == "" {
		return ErrInvalidResource
	}
	if p.Status != "" && p.Status != ProjectActive && p.Status != ProjectArchived {
		return ErrInvalidResource
	}
	return nil
}
func (e Engagement) Validate() error {
	if strings.TrimSpace(e.OrganizationID) == "" || strings.TrimSpace(e.ProjectID) == "" || strings.TrimSpace(e.Name) == "" || strings.TrimSpace(e.CreatedBy) == "" {
		return ErrInvalidResource
	}
	switch e.Status {
	case "", EngagementDraft, EngagementAuthorized, EngagementPaused, EngagementClosed:
	default:
		return ErrInvalidResource
	}
	if e.Status == EngagementAuthorized && strings.TrimSpace(e.AuthorizationRecordID) == "" {
		return errors.New("authorized engagement requires an authorization record")
	}
	if e.StartsAt != nil && e.EndsAt != nil && !e.EndsAt.After(*e.StartsAt) {
		return errors.New("engagement end must be after start")
	}
	return nil
}
