package engineadapter

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/tanvirahmedcs/AEGIS-AI/core/platform"
)

const AdapterVersion = "0.1.0"

type ARTEX struct {
	baseURL string
	client  *http.Client
}

func NewARTEX(baseURL string, client *http.Client) (*ARTEX, error) {
	parsed, err := url.Parse(strings.TrimSpace(baseURL))
	if err != nil || parsed == nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" || parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" {
		return nil, errors.New("ARTEX base URL must be an absolute HTTP(S) URL without credentials, query or fragment")
	}
	if parsed.Path != "" && parsed.Path != "/" {
		return nil, errors.New("ARTEX base URL must not include a path")
	}
	if client == nil {
		client = &http.Client{Timeout: 3 * time.Second, CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		}}
	}
	return &ARTEX{baseURL: strings.TrimRight(strings.TrimSpace(baseURL), "/"), client: client}, nil
}

func (a *ARTEX) Info(ctx context.Context) (platform.EngineInfo, error) {
	info := platform.EngineInfo{
		ID: platform.EngineARTEX, DisplayName: "ARTEX",
		NativeRuntime: "Go", AdapterVersion: AdapterVersion,
		Capabilities: []platform.Capability{
			{ID: "native-agent-runtime", Version: "native", Description: "ARTEX native agent and exploration runtime"},
			{ID: "traffic-evidence", Version: "native", Description: "Native traffic recording and evidence facilities"},
			{ID: "mcp", Version: "native", Description: "Native MCP interfaces"},
		},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, a.baseURL+"/api/health", nil)
	if err != nil {
		return info, err
	}
	resp, err := a.client.Do(req)
	if err != nil {
		info.Health, info.Reason = platform.HealthUnhealthy, "artex_health_unreachable"
		return info, fmt.Errorf("ARTEX health request: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		info.Health, info.Reason = platform.HealthUnhealthy, "artex_health_http_error"
		return info, fmt.Errorf("ARTEX health endpoint returned HTTP %d", resp.StatusCode)
	}
	var health struct {
		OK      bool   `json:"ok"`
		Service string `json:"service"`
		Version string `json:"version"`
	}
	decoder := json.NewDecoder(io.LimitReader(resp.Body, 16<<10))
	if err := decoder.Decode(&health); err != nil {
		info.Health, info.Reason = platform.HealthUnhealthy, "artex_health_invalid_response"
		return info, fmt.Errorf("decode ARTEX health response: %w", err)
	}
	if !health.OK || health.Service != "artex" || strings.TrimSpace(health.Version) == "" {
		info.Health, info.Reason = platform.HealthUnhealthy, "artex_identity_mismatch"
		return info, errors.New("ARTEX health response did not identify a healthy ARTEX service")
	}
	info.NativeVersion, info.Health, info.LastChecked = health.Version, platform.HealthHealthy, time.Now().UTC()
	return info, nil
}
