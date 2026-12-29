package tenant

import (
	"context"
	"testing"
)

type fakeStore struct {
	m   Membership
	err error
}

func (f fakeStore) Membership(context.Context, string, string) (Membership, error) { return f.m, f.err }
func TestRolePermissionMatrix(t *testing.T) {
	cases := []struct {
		role       Role
		permission Permission
		want       bool
	}{
		{RoleOwner, MemberManage, true}, {RoleAdmin, AssessmentApprove, true}, {RoleOperator, AssessmentStart, true}, {RoleOperator, AssessmentApprove, false}, {RoleViewer, FindingRead, true}, {RoleViewer, AssessmentStart, false}, {RoleViewer, MemberManage, false}, {Role("unknown"), OrgRead, false},
	}
	for _, c := range cases {
		t.Run(string(c.role)+"/"+string(c.permission), func(t *testing.T) {
			a, _ := NewAuthorizer(fakeStore{m: Membership{OrganizationID: "org-1", UserID: "user-1", Role: c.role, Active: true}})
			err := a.Authorize(context.Background(), "user-1", "org-1", c.permission)
			if (err == nil) != c.want {
				t.Fatalf("allowed=%v want=%v err=%v", err == nil, c.want, err)
			}
		})
	}
}
func TestInactiveOrCrossTenantMembershipDenied(t *testing.T) {
	for _, m := range []Membership{{OrganizationID: "org-1", UserID: "user-1", Role: RoleOwner, Active: false}, {OrganizationID: "org-2", UserID: "user-1", Role: RoleOwner, Active: true}} {
		a, _ := NewAuthorizer(fakeStore{m: m})
		if err := a.Authorize(context.Background(), "user-1", "org-1", OrgRead); err == nil {
			t.Fatal("invalid membership authorized")
		}
	}
}
