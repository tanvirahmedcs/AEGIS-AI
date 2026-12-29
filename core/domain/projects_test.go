package domain

import (
	"testing"
	"time"
)

func TestProjectValidation(t *testing.T) {
	p := Project{OrganizationID: "org", Name: "Web Platform", Slug: "web-platform", CreatedBy: "user"}
	if err := p.Validate(); err != nil {
		t.Fatal(err)
	}
	p.Slug = ""
	if p.Validate() == nil {
		t.Fatal("empty slug accepted")
	}
}
func TestAuthorizedEngagementRequiresAuthorization(t *testing.T) {
	e := Engagement{OrganizationID: "org", ProjectID: "project", Name: "External VAPT", Status: EngagementAuthorized, CreatedBy: "user"}
	if e.Validate() == nil {
		t.Fatal("authorized engagement without record accepted")
	}
	e.AuthorizationRecordID = "authorization-1"
	if err := e.Validate(); err != nil {
		t.Fatal(err)
	}
}
func TestEngagementRejectsInvalidWindow(t *testing.T) {
	start := time.Now()
	end := start.Add(-time.Minute)
	e := Engagement{OrganizationID: "org", ProjectID: "project", Name: "Test", Status: EngagementDraft, CreatedBy: "user", StartsAt: &start, EndsAt: &end}
	if e.Validate() == nil {
		t.Fatal("invalid time window accepted")
	}
}
