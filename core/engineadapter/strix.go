package engineadapter

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/tanvirahmedcs/AEGIS-AI/core/platform"
)

type Strix struct {
	binary string
}

func NewStrix(binary string) (*Strix, error) {
	binary = strings.TrimSpace(binary)
	if binary == "" {
		return nil, errors.New("Strix executable path is required")
	}
	return &Strix{binary: binary}, nil
}

func (s *Strix) Info(ctx context.Context) (platform.EngineInfo, error) {
	info := platform.EngineInfo{
		ID: platform.EngineStrix, DisplayName: "Strix",
		NativeRuntime: "Python/Docker", AdapterVersion: AdapterVersion,
		Capabilities: []platform.Capability{
			{ID: "multi-agent-runtime", Version: "native", Description: "Strix native multi-agent assessment runtime"},
			{ID: "docker-sandbox", Version: "native", Description: "Strix native Docker sandbox backend"},
			{ID: "mcp", Version: "native", Description: "Strix native MCP tool integration"},
			{ID: "reporting", Version: "native", Description: "Strix native vulnerability and dependency reporting"},
		},
	}
	probeCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	output, err := exec.CommandContext(probeCtx, s.binary, "--version").Output()
	if err != nil {
		info.Health, info.Reason = platform.HealthUnhealthy, "strix_cli_unavailable"
		return info, fmt.Errorf("Strix version probe failed: %w", err)
	}
	version := strings.TrimSpace(string(output))
	if !strings.HasPrefix(strings.ToLower(version), "strix ") || len(version) > 128 {
		info.Health, info.Reason = platform.HealthUnhealthy, "strix_version_invalid"
		return info, errors.New("Strix CLI returned an unexpected version response")
	}
	info.NativeVersion, info.Health, info.LastChecked = version, platform.HealthHealthy, time.Now().UTC()
	return info, nil
}
