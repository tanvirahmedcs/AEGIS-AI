package platform

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"sync"
)

var (
	ErrInvalidEngine = errors.New("invalid engine registration")
	ErrEngineExists  = errors.New("engine already registered")
	ErrEngineMissing = errors.New("engine not registered")
)

type Registry struct {
	mu      sync.RWMutex
	engines map[EngineID]Engine
}

func NewRegistry() *Registry {
	return &Registry{engines: make(map[EngineID]Engine)}
}

func (r *Registry) Register(id EngineID, engine Engine) error {
	if r == nil || engine == nil || (id != EngineARTEX && id != EngineStrix) {
		return ErrInvalidEngine
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.engines[id]; exists {
		return fmt.Errorf("%w: %s", ErrEngineExists, id)
	}
	r.engines[id] = engine
	return nil
}

func (r *Registry) Info(ctx context.Context, id EngineID) (EngineInfo, error) {
	r.mu.RLock()
	engine, ok := r.engines[id]
	r.mu.RUnlock()
	if !ok {
		return EngineInfo{}, fmt.Errorf("%w: %s", ErrEngineMissing, id)
	}
	info, err := engine.Info(ctx)
	if err != nil {
		return EngineInfo{ID: id, Health: HealthUnhealthy, Reason: "engine_info_unavailable"}, err
	}
	if info.ID != id {
		return EngineInfo{}, fmt.Errorf("%w: adapter reported engine id %q for %q", ErrInvalidEngine, info.ID, id)
	}
	return info, nil
}

func (r *Registry) List(ctx context.Context) []EngineInfo {
	r.mu.RLock()
	ids := make([]EngineID, 0, len(r.engines))
	for id := range r.engines {
		ids = append(ids, id)
	}
	r.mu.RUnlock()
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	result := make([]EngineInfo, 0, len(ids))
	for _, id := range ids {
		info, err := r.Info(ctx, id)
		if err != nil && info.ID == "" {
			info = EngineInfo{ID: id, Health: HealthUnhealthy, Reason: "engine_info_unavailable"}
		}
		result = append(result, info)
	}
	return result
}
