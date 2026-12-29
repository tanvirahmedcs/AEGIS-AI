package platform

import (
	"context"
	"time"
)

type EngineID string

const (
	EngineARTEX EngineID = "artex"
	EngineStrix EngineID = "strix"
)

type Health string

const (
	HealthHealthy   Health = "healthy"
	HealthDegraded  Health = "degraded"
	HealthUnhealthy Health = "unhealthy"
	HealthUnknown   Health = "unknown"
)

type Capability struct {
	ID          string   `json:"id"`
	Version     string   `json:"version"`
	Description string   `json:"description"`
	Requires    []string `json:"requires,omitempty"`
}

type EngineInfo struct {
	ID             EngineID     `json:"id"`
	DisplayName    string       `json:"display_name"`
	NativeRuntime  string       `json:"native_runtime"`
	NativeVersion  string       `json:"native_version,omitempty"`
	AdapterVersion string       `json:"adapter_version"`
	Health         Health       `json:"health"`
	Capabilities   []Capability `json:"capabilities"`
	LastChecked    time.Time    `json:"last_checked,omitempty"`
	Reason         string       `json:"reason,omitempty"`
}

// Engine is the versioned boundary around an independently operated native engine.
// Implementations must preserve native IDs and payloads. Assessment execution is
// deliberately not exposed until authorization, scope and approval middleware exist.
type Engine interface {
	Info(context.Context) (EngineInfo, error)
}
