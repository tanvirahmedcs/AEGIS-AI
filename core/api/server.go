package api

import (
	"context"
	"errors"
	"encoding/json"
	"net/http"
	"time"

	"github.com/tanvirahmedcs/AEGIS-AI/core/platform"
	"github.com/tanvirahmedcs/AEGIS-AI/core/auth"
)

type Server struct {
	registry *platform.Registry
	auth *auth.Service
}

func NewServer(registry *platform.Registry) *Server {
	return &Server{registry: registry}
}

// WithAuthentication enables password login and authenticated session revocation.
func (s *Server) WithAuthentication(service *auth.Service) *Server { s.auth = service; return s }

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.health)
	mux.HandleFunc("GET /readyz", s.ready)
	mux.HandleFunc("GET /v1/engines", s.engines)
	if s.auth != nil {
		mux.HandleFunc("POST /v1/auth/login", s.login)
		mux.Handle("POST /v1/auth/logout", s.auth.Middleware(http.HandlerFunc(s.logout)))
	}
	return securityHeaders(mux)
}

func (s *Server) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) ready(w http.ResponseWriter, _ *http.Request) {
	if s.registry == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "not_ready", "reason": "engine_registry_unavailable"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}

func (s *Server) engines(w http.ResponseWriter, r *http.Request) {
	if s.registry == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "engine_registry_unavailable"})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	writeJSON(w, http.StatusOK, map[string]any{"engines": s.registry.List(ctx)})
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

type loginRequest struct { Email string `json:"email"`; Password string `json:"password"` }

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 16<<10)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	var request loginRequest
	if err := decoder.Decode(&request); err != nil { writeJSON(w, http.StatusBadRequest, map[string]string{"error":"invalid_request"}); return }
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, context.Canceled) && err == nil { writeJSON(w, http.StatusBadRequest, map[string]string{"error":"invalid_request"}); return }
	token, expires, err := s.auth.Login(r.Context(), request.Email, request.Password)
	if err != nil { writeJSON(w, http.StatusUnauthorized, map[string]string{"error":"invalid_credentials"}); return }
	writeJSON(w, http.StatusOK, map[string]any{"access_token":token,"token_type":"Bearer","expires_at":expires})
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	header := r.Header.Get("Authorization")
	token := ""
	if len(header) > 7 { token = header[7:] }
	if err := s.auth.Logout(r.Context(), token); err != nil { writeJSON(w, http.StatusUnauthorized, map[string]string{"error":"invalid_session"}); return }
	w.WriteHeader(http.StatusNoContent)
}
