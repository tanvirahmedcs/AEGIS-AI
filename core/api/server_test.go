package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/tanvirahmedcs/AEGIS-AI/core/platform"
)

type infoEngine struct{ info platform.EngineInfo }

func (e infoEngine) Info(context.Context) (platform.EngineInfo, error) { return e.info, nil }

func TestHealthAndReadiness(t *testing.T) {
	h := NewServer(platform.NewRegistry()).Handler()
	for _, path := range []string{"/healthz", "/readyz"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("%s status = %d", path, rec.Code)
		}
		if rec.Header().Get("X-Content-Type-Options") != "nosniff" {
			t.Fatalf("%s missing security header", path)
		}
	}
}

func TestEngineDiscoveryReturnsRegisteredEngines(t *testing.T) {
	r := platform.NewRegistry()
	if err := r.Register(platform.EngineARTEX, infoEngine{platform.EngineInfo{ID: platform.EngineARTEX, Health: platform.HealthHealthy}}); err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	NewServer(r).Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/engines", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var response struct {
		Engines []platform.EngineInfo `json:"engines"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if len(response.Engines) != 1 || response.Engines[0].ID != platform.EngineARTEX {
		t.Fatalf("unexpected response: %#v", response)
	}
}

func TestEngineDiscoveryFailsClosedWithoutRegistry(t *testing.T) {
	rec := httptest.NewRecorder()
	NewServer(nil).Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/engines", nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503", rec.Code)
	}
}
