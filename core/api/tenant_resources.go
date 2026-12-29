package api

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"

	"github.com/tanvirahmedcs/AEGIS-AI/core/auth"
	"github.com/tanvirahmedcs/AEGIS-AI/core/domain"
	"github.com/tanvirahmedcs/AEGIS-AI/core/store"
	"github.com/tanvirahmedcs/AEGIS-AI/core/tenant"
)

var uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[1-8][0-9a-fA-F]{3}-[89aAbB][0-9a-fA-F]{3}-[0-9a-fA-F]{12}$`)

type createProjectRequest struct {
	Name        string `json:"name"`
	Slug        string `json:"slug"`
	Description string `json:"description"`
}

func (s *Server) listProjects(w http.ResponseWriter, r *http.Request) {
	orgID := r.PathValue("orgID")
	user, ok := auth.UserFromContext(r.Context())
	if !ok || !uuidPattern.MatchString(orgID) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_organization"})
		return
	}
	if err := s.authorizer.Authorize(r.Context(), user.ID, orgID, tenant.OrgRead); err != nil {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "forbidden"})
		return
	}
	projects, err := s.projects.ListProjects(r.Context(), orgID, 100)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "project_query_failed"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"projects": projects})
}

func (s *Server) getProject(w http.ResponseWriter, r *http.Request) {
	orgID, projectID := r.PathValue("orgID"), r.PathValue("projectID")
	user, ok := auth.UserFromContext(r.Context())
	if !ok || !uuidPattern.MatchString(orgID) || !uuidPattern.MatchString(projectID) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_resource_id"})
		return
	}
	if err := s.authorizer.Authorize(r.Context(), user.ID, orgID, tenant.OrgRead); err != nil {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "forbidden"})
		return
	}
	project, err := s.projects.GetProject(r.Context(), orgID, projectID)
	if errors.Is(err, store.ErrNotFound) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "not_found"})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "project_query_failed"})
		return
	}
	writeJSON(w, http.StatusOK, project)
}

func (s *Server) createProject(w http.ResponseWriter, r *http.Request) {
	orgID := r.PathValue("orgID")
	user, ok := auth.UserFromContext(r.Context())
	if !ok || !uuidPattern.MatchString(orgID) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_organization"})
		return
	}
	if err := s.authorizer.Authorize(r.Context(), user.ID, orgID, tenant.ProjectCreate); err != nil {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "forbidden"})
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 32<<10)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	var request createProjectRequest
	if err := decoder.Decode(&request); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_request"})
		return
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_request"})
		return
	}
	if strings.TrimSpace(request.Name) == "" || strings.TrimSpace(request.Slug) == "" || len(request.Name) > 160 || len(request.Slug) > 80 || len(request.Description) > 4000 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_project"})
		return
	}
	id, err := newUUID()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "id_generation_failed"})
		return
	}
	project := domain.Project{ID: id, OrganizationID: orgID, Name: strings.TrimSpace(request.Name), Slug: strings.TrimSpace(request.Slug), Description: request.Description, Status: domain.ProjectActive, CreatedBy: user.ID}
	if err := project.Validate(); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_project"})
		return
	}
	if _, err := s.audit.Append(r.Context(), store.AuditEvent{OrganizationID: orgID, ActorID: user.ID, Action: "project.create.requested", ResourceType: "project", ResourceID: id}); err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "audit_unavailable"})
		return
	}
	if err := s.projects.CreateProject(r.Context(), project); err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": "project_create_failed"})
		return
	}
	writeJSON(w, http.StatusCreated, project)
}

func newUUID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]), nil
}
