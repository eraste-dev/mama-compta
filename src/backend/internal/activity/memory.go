package activity

import (
	"context"
	"slices"
	"sync"
	"time"
)

// maxMemory borne le dépôt en mémoire (sans base, tout se perd à l'arrêt de toute façon).
const maxMemory = 5000

// Memory est un dépôt en mémoire : sans base de données, et pour les tests.
type Memory struct {
	mu     sync.Mutex
	events []Event // du plus ancien au plus récent
}

var _ Repository = (*Memory)(nil)

// NewMemory crée un dépôt vide.
func NewMemory() *Memory { return &Memory{} }

// Append implémente Repository ; au-delà de la borne, les plus anciennes partent.
func (m *Memory) Append(_ context.Context, events []Event) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.events = append(m.events, events...)
	if extra := len(m.events) - maxMemory; extra > 0 {
		m.events = slices.Clone(m.events[extra:])
	}
	return nil
}

// List implémente Repository.
func (m *Memory) List(_ context.Context, filter Filter) ([]Event, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	found := []Event{}
	for _, e := range slices.Backward(m.events) {
		if filter.matches(e) {
			found = append(found, e)
		}
		if filter.Limit > 0 && len(found) >= filter.Limit {
			break
		}
	}
	return found, nil
}

// Purge implémente Repository.
func (m *Memory) Purge(_ context.Context, before time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.events = slices.DeleteFunc(m.events, func(e Event) bool { return e.At.Before(before) })
	return nil
}

// Clear implémente Repository.
func (m *Memory) Clear(context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.events = nil
	return nil
}

// matches dit si la trace passe le filtre.
func (f Filter) matches(e Event) bool {
	return (f.Action == "" || e.Action == f.Action) &&
		(f.Provider == "" || e.Provider == f.Provider) &&
		(f.Result == "" || e.Result == f.Result)
}
