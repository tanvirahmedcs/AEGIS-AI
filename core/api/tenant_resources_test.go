package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/tanvirahmedcs/AEGIS-AI/core/auth"
	"github.com/tanvirahmedcs/AEGIS-AI/core/domain"
	"github.com/tanvirahmedcs/AEGIS-AI/core/store"
	"github.com/tanvirahmedcs/AEGIS-AI/core/tenant"
)

type apiAuthStore struct {
	user    auth.User
	session auth.Session
	revoked bool
}

func (s *apiAuthStore) UserByEmail(context.Context, string) (auth.User, error) { return s.user, nil }
func (s *apiAuthStore) CreateSession(_ context.Context, v auth.Session) error {
	s.session = v
	return nil
}
func (s *apiAuthStore) SessionUser(_ context.Context, h []byte, now time.Time) (auth.User, auth.Session, error) {
	if s.revoked || !now.Before(s.session.ExpiresAt) || string(h) != string(s.session.TokenHash) {
		return auth.User{}, auth.Session{}, auth.ErrInvalidToken
	}
	return s.user, s.session, nil
}
func (s *apiAuthStore) RevokeSession(_ context.Context, h []byte, _ time.Time) error {
	if string(h) != string(s.session.TokenHash) {
		return auth.ErrInvalidToken
	}
	s.revoked = true
	return nil
}

type apiProjects struct{ values map[string]domain.Project }

func newAPIProjects() *apiProjects { return &apiProjects{values: map[string]domain.Project{}} }
func (p *apiProjects) CreateProject(_ context.Context, v domain.Project) error {
	p.values[v.ID] = v
	return nil
}
func (p *apiProjects) GetProject(_ context.Context, org, id string) (domain.Project, error) {
	v, ok := p.values[id]
	if !ok || v.OrganizationID != org {
		return domain.Project{}, store.ErrNotFound
	}
	return v, nil
}
func (p *apiProjects) ListProjects(_ context.Context, org string, _ int) ([]domain.Project, error) {
	out := []domain.Project{}
	for _, v := range p.values {
		if v.OrganizationID == org {
			out = append(out, v)
		}
	}
	return out, nil
}

type apiAuthorizer struct{ denied bool }

func (a apiAuthorizer) Authorize(context.Context, string, string, tenant.Permission) error {
	if a.denied {
		return tenant.ErrForbidden
	}
	return nil
}

type apiAudit struct{ events []store.AuditEvent }

func (a *apiAudit) Append(_ context.Context, v store.AuditEvent) (store.AuditEvent, error) {
	v.ID = int64(len(a.events) + 1)
	a.events = append(a.events, v)
	return v, nil
}
func (a *apiAudit) VerifyOrganization(context.Context, string) error { return nil }

func newAuthenticatedAPI(t *testing.T, authorizer apiAuthorizer) (http.Handler, string, *apiProjects, *apiAudit) {
	t.Helper()
	hash, err := auth.HashPassword("correct horse battery staple")
	if err != nil {
		t.Fatal(err)
	}
	st := &apiAuthStore{user: auth.User{ID: "00000000-0000-4000-8000-000000000001", Email: "owner@example.test", PasswordHash: hash}}
	service, err := auth.NewService(st, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	token, _, err := service.Login(context.Background(), "owner@example.test", "correct horse battery staple")
	if err != nil {
		t.Fatal(err)
	}
	projects, audit := newAPIProjects(), &apiAudit{}
	handler := NewServer(nil).WithAuthentication(service).WithTenantResources(projects, authorizer, audit).Handler()
	return handler, token, projects, audit
}

func TestProjectCreateRequiresAuthentication(t *testing.T) {
	handler, _, _, _ := newAuthenticatedAPI(t, apiAuthorizer{})
	req := httptest.NewRequest(http.MethodPost, "/v1/orgs/00000000-0000-4000-8000-000000000002/projects", strings.NewReader(`{"name":"Web","slug":"web"}`))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status=%d want %d", rec.Code, http.StatusUnauthorized)
	}
}

func TestProjectCreateChecksRoleAndWritesAuditIntent(t *testing.T) {
	handler, token, projects, audit := newAuthenticatedAPI(t, apiAuthorizer{})
	body := strings.NewReader(`{"name":"Web Platform","slug":"web-platform","description":"authorized project"}`)
	req := httptest.NewRequest(http.MethodPost, "/v1/orgs/00000000-0000-4000-8000-000000000002/projects", body)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	if len(projects.values) != 1 || len(audit.events) != 1 {
		t.Fatalf("projects=%d audit=%d", len(projects.values), len(audit.events))
	}
	if audit.events[0].Action != "project.create.requested" {
		t.Fatalf("audit action=%q", audit.events[0].Action)
	}
	var created domain.Project
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	if created.OrganizationID != "00000000-0000-4000-8000-000000000002" {
		t.Fatalf("wrong organization: %+v", created)
	}
}

func TestProjectCreateDeniesUnauthorizedRole(t *testing.T) {
	handler, token, projects, audit := newAuthenticatedAPI(t, apiAuthorizer{denied: true})
	req := httptest.NewRequest(http.MethodPost, "/v1/orgs/00000000-0000-4000-8000-000000000002/projects", strings.NewReader(`{"name":"Web","slug":"web"}`))
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status=%d want %d", rec.Code, http.StatusForbidden)
	}
	if len(projects.values) != 0 || len(audit.events) != 0 {
		t.Fatal("denied request mutated project or audit state")
	}
}

func TestProjectCreateRejectsMalformedJSON(t *testing.T) {
	handler, token, _, _ := newAuthenticatedAPI(t, apiAuthorizer{})
	req := httptest.NewRequest(http.MethodPost, "/v1/orgs/00000000-0000-4000-8000-000000000002/projects", strings.NewReader(`{"name":"Web","slug":"web"} {"extra":true}`))
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status=%d want %d", rec.Code, http.StatusBadRequest)
	}
}
