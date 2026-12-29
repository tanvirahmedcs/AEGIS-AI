package platform

import (
	"context"
	"errors"
	"testing"
)

type testEngine struct {
	info EngineInfo
	err  error
}

func (e testEngine) Info(context.Context) (EngineInfo, error) { return e.info, e.err }

func TestRegistryRegistrationAndIndependentHealth(t *testing.T) {
	r := NewRegistry()
	if err := r.Register(EngineARTEX, testEngine{info: EngineInfo{ID: EngineARTEX, Health: HealthHealthy}}); err != nil {
		t.Fatal(err)
	}
	if err := r.Register(EngineStrix, testEngine{info: EngineInfo{ID: EngineStrix, Health: HealthHealthy}}); err != nil {
		t.Fatal(err)
	}
	if err := r.Register(EngineARTEX, testEngine{}); !errors.Is(err, ErrEngineExists) {
		t.Fatalf("duplicate registration error = %v", err)
	}
	infos := r.List(context.Background())
	if len(infos) != 2 || infos[0].ID != EngineARTEX || infos[1].ID != EngineStrix {
		t.Fatalf("unexpected registry listing: %#v", infos)
	}
}

func TestRegistryDoesNotLetOneEngineFailureHideTheOther(t *testing.T) {
	r := NewRegistry()
	if err := r.Register(EngineARTEX, testEngine{err: errors.New("offline")}); err != nil {
		t.Fatal(err)
	}
	if err := r.Register(EngineStrix, testEngine{info: EngineInfo{ID: EngineStrix, Health: HealthHealthy}}); err != nil {
		t.Fatal(err)
	}
	infos := r.List(context.Background())
	if len(infos) != 2 || infos[0].Health != HealthUnhealthy || infos[1].Health != HealthHealthy {
		t.Fatalf("engine failure was not isolated: %#v", infos)
	}
}

func TestRegistryRejectsIdentityMismatch(t *testing.T) {
	r := NewRegistry()
	if err := r.Register(EngineARTEX, testEngine{info: EngineInfo{ID: EngineStrix}}); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Info(context.Background(), EngineARTEX); !errors.Is(err, ErrInvalidEngine) {
		t.Fatalf("identity mismatch error = %v", err)
	}
}
