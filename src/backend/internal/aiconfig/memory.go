package aiconfig

import (
	"context"
	"slices"
	"sync"
	"time"
)

// Memory est un dépôt en mémoire : sert aux tests et au démarrage sans base (les changements sont alors perdus à l'arrêt).
//
// Pattern : Repository.
type Memory struct {
	mu        sync.Mutex
	providers []Provider
	models    []Model
	chains    map[Action][]string
	types     []ProviderType
}

var _ Repository = (*Memory)(nil)

// NewMemory crée un dépôt vide.
func NewMemory() *Memory { return &Memory{chains: map[Action][]string{}} }

// Providers voir Repository.
func (m *Memory) Providers(context.Context) ([]Provider, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return slices.Clone(m.providers), nil
}

// SaveProvider voir Repository.
func (m *Memory) SaveProvider(_ context.Context, p Provider) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if i := slices.IndexFunc(m.providers, func(x Provider) bool { return x.ID == p.ID }); i >= 0 {
		p.KeySealed = m.providers[i].KeySealed // jamais écrasée par une modification
		m.providers[i] = p
		return nil
	}
	m.providers = append(m.providers, p)
	return nil
}

// SetProviderKey voir Repository.
func (m *Memory) SetProviderKey(_ context.Context, providerID, sealed string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	i := slices.IndexFunc(m.providers, func(x Provider) bool { return x.ID == providerID })
	if i < 0 {
		return ErrUnknownProvider
	}
	m.providers[i].KeySealed = sealed
	return nil
}

// DeleteProvider voir Repository.
func (m *Memory) DeleteProvider(_ context.Context, id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.providers = slices.DeleteFunc(m.providers, func(p Provider) bool { return p.ID == id })
	m.models = slices.DeleteFunc(m.models, func(x Model) bool { return x.ProviderID == id })
	return nil
}

// Models voir Repository.
func (m *Memory) Models(context.Context) ([]Model, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return slices.Clone(m.models), nil
}

// SaveModel voir Repository.
func (m *Memory) SaveModel(_ context.Context, model Model) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if i := slices.IndexFunc(m.models, func(x Model) bool { return x.ID == model.ID }); i >= 0 {
		m.models[i] = model
		return nil
	}
	m.models = append(m.models, model)
	return nil
}

// DeleteModel voir Repository.
func (m *Memory) DeleteModel(_ context.Context, id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.models = slices.DeleteFunc(m.models, func(x Model) bool { return x.ID == id })
	return nil
}

// MarkTested voir Repository.
func (m *Memory) MarkTested(_ context.Context, id string, at time.Time, latencyMs int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.models {
		if m.models[i].ID == id {
			m.models[i].TestedAt = at
			m.models[i].LatencyMs = latencyMs
		}
	}
	return nil
}

// ResetTests voir Repository.
func (m *Memory) ResetTests(_ context.Context, providerID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.models {
		if providerID == "" || m.models[i].ProviderID == providerID {
			m.models[i].TestedAt = time.Time{}
		}
	}
	return nil
}

// ProviderTypes voir Repository.
func (m *Memory) ProviderTypes(context.Context) ([]ProviderType, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := slices.Clone(m.types)
	slices.SortStableFunc(out, func(a, b ProviderType) int { return a.Position - b.Position })
	return out, nil
}

// AddMissingProviderTypes voir Repository.
func (m *Memory) AddMissingProviderTypes(_ context.Context, types []ProviderType) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, t := range types {
		if !slices.ContainsFunc(m.types, func(x ProviderType) bool { return x.ID == t.ID }) {
			m.types = append(m.types, t)
		}
	}
	return nil
}

// Chain voir Repository.
func (m *Memory) Chain(_ context.Context, action Action) ([]string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return slices.Clone(m.chains[action]), nil
}

// SetChain voir Repository.
func (m *Memory) SetChain(_ context.Context, action Action, ids []string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.chains[action] = slices.Clone(ids)
	return nil
}
