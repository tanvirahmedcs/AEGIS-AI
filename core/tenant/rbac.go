package tenant

import (
	"context"
	"errors"
	"strings"
)

var (
	ErrForbidden = errors.New("organization permission denied")
	ErrNotMember = errors.New("user is not an active organization member")
)

type Role string

const (
	RoleOwner    Role = "owner"
	RoleAdmin    Role = "admin"
	RoleOperator Role = "operator"
	RoleViewer   Role = "viewer"
)

type Permission string

const (
	OrgRead           Permission = "organization.read"
	MemberManage      Permission = "organization.members.manage"
	ProjectCreate     Permission = "project.create"
	EngagementManage  Permission = "engagement.manage"
	AssessmentStart   Permission = "assessment.start"
	AssessmentApprove Permission = "assessment.approve"
	FindingRead       Permission = "finding.read"
	ReportExport      Permission = "report.export"
)

type Membership struct {
	OrganizationID string
	UserID         string
	Role           Role
	Active         bool
}
type Store interface {
	Membership(context.Context, string, string) (Membership, error)
}
type Authorizer struct{ store Store }

func NewAuthorizer(store Store) (*Authorizer, error) {
	if store == nil {
		return nil, errors.New("membership store is required")
	}
	return &Authorizer{store: store}, nil
}
func (a *Authorizer) Authorize(ctx context.Context, userID, organizationID string, permission Permission) error {
	if strings.TrimSpace(userID) == "" || strings.TrimSpace(organizationID) == "" {
		return ErrForbidden
	}
	m, err := a.store.Membership(ctx, userID, organizationID)
	if err != nil || !m.Active || m.UserID != userID || m.OrganizationID != organizationID {
		return ErrNotMember
	}
	if !allowed(m.Role, permission) {
		return ErrForbidden
	}
	return nil
}
func allowed(role Role, p Permission) bool {
	switch role {
	case RoleOwner, RoleAdmin:
		return p == OrgRead || p == MemberManage || p == ProjectCreate || p == EngagementManage || p == AssessmentStart || p == AssessmentApprove || p == FindingRead || p == ReportExport
	case RoleOperator:
		return p == OrgRead || p == ProjectCreate || p == EngagementManage || p == AssessmentStart || p == FindingRead || p == ReportExport
	case RoleViewer:
		return p == OrgRead || p == FindingRead || p == ReportExport
	default:
		return false
	}
}
