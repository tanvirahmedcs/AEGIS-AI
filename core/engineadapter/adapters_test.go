package engineadapter

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/tanvirahmedcs/AEGIS-AI/core/platform"
)

func init() {
	if os.Getenv("AEGIS_TEST_STRIX_HELPER") == "1" {
		_, _ = os.Stdout.WriteString("strix 1.2.3\n")
		os.Exit(0)
	}
}

func TestARTEXInfo(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/health" {
			t.Errorf("unexpected path %q", r.URL.Path)
		}
		_, _ = w.Write([]byte(`{"ok":true,"service":"artex","version":"test-build"}`))
	}))
	defer server.Close()

	adapter, err := NewARTEX(server.URL, server.Client())
	if err != nil {
		t.Fatal(err)
	}
	info, err := adapter.Info(context.Background())
	if err != nil {
		t.Fatal(err)
	}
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
	if err != nil {
		t.Fatal(err)
	}
	if _, err := adapter.Info(context.Background()); err == nil {
		t.Fatal("expected service identity mismatch")
	}
}

func TestARTEXRejectsUnsafeBaseURL(t *testing.T) {
	for _, value := range []string{
		"file:///tmp/artex",
		"http://user:pass@localhost:8787",
		"http://localhost:8787/path",
	} {
		if _, err := NewARTEX(value, nil); err == nil {
			t.Errorf("expected %q to be rejected", value)
		}
	}
}

func TestARTEXTrimsBaseURLWhitespace(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"ok":true,"service":"artex","version":"test-build"}`))
	}))
	defer server.Close()

	adapter, err := NewARTEX("  "+server.URL+"  ", server.Client())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := adapter.Info(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestStrixInfo(t *testing.T) {
	if err := os.Setenv("AEGIS_TEST_STRIX_HELPER", "1"); err != nil {
		t.Fatal(err)
	}
	defer os.Unsetenv("AEGIS_TEST_STRIX_HELPER")

	adapter, err := NewStrix(os.Args[0])
	if err != nil {
		t.Fatal(err)
	}
	info, err := adapter.Info(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if info.ID != platform.EngineStrix || info.Health != platform.HealthHealthy || info.NativeVersion != "strix 1.2.3" {
		t.Fatalf("unexpected Strix info: %#v", info)
	}
}

func TestStrixRejectsUnexpectedVersion(t *testing.T) {
	adapter, err := NewStrix("/bin/echo")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := adapter.Info(context.Background()); err == nil {
		t.Fatal("expected unexpected version response")
	}
}
