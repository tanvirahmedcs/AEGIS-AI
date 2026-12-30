package engineadapter

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/tanvirahmedcs/AEGIS-AI/core/platform"
)

func TestARTEXInfo(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/health" {
			t.Fatalf("unexpected path %q", r.URL.Path)
		}
		_, _ = w.Write([]byte(`{"ok":true,"service":"artex","version":"test-build"}`))
	}))
	defer server.Close()
	adapter, err := NewARTEX(server.URL, server.Client())
	if err != nil { t.Fatal(err) }
	info, err := adapter.Info(context.Background())
	if err != nil { t.Fatal(err) }
	if info.ID != platform.EngineARTEX || info.Health != platform.HealthHealthy || info.NativeVersion != "test-build" {
		t.Fatalf("unexpected ARTEX info: %#v", info)
	}
}

func TestARTEXRejectsIdentityMismatch(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"ok":true,"service":"other","version":"1"}`))
	}))
	defer server.Close()
	adapter, err := NewARTEX(server.URL, server.Client())
	if err != nil { t.Fatal(err) }
	if _, err := adapter.Info(context.Background()); err == nil {
		t.Fatal("expected service identity mismatch")
	}
}

func TestARTEXRejectsUnsafeBaseURL(t *testing.T) {
	for _, value := range []string{"file:///tmp/artex", "http://user:pass@localhost:8787", "http://localhost:8787/path"} {
		if _, err := NewARTEX(value, nil); err == nil {
			t.Errorf("expected %q to be rejected", value)
		}
	}
}

func TestStrixInfo(t *testing.T) {
	adapter, err := NewStrix("/bin/echo")
	if err != nil { t.Fatal(err) }
	adapter.binary = "/bin/echo"
	// echo prints its argument, matching the documented CLI version shape.
	info, err := adapter.Info(context.Background())
	if err != nil { t.Fatal(err) }
	if info.ID != platform.EngineStrix || info.Health != platform.HealthHealthy || info.NativeVersion != "strix --version" {
		t.Fatalf("unexpected Strix info: %#v", info)
	}
}

func TestStrixRejectsUnexpectedVersion(t *testing.T) {
	adapter, err := NewStrix("/bin/echo")
	if err != nil { t.Fatal(err) }
	adapter.binary = "/usr/bin/printf"
	// printf interprets --version as its own option and returns a non-Strix version.
	if _, err := adapter.Info(context.Background()); err == nil {
		t.Fatal("expected unexpected version response")
	}
}
