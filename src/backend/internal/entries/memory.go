package entries

import (
	"context"
	"slices"
	"sync"
)

// MemoryRepository garde le journal en mémoire pour la démonstration et les tests.
// Tout est perdu à l'arrêt : le stockage SQLite le remplacera.
type MemoryRepository struct {
	mu      sync.RWMutex
	entries []Entry
}

// NewMemoryRepository crée un journal vide.
func NewMemoryRepository() *MemoryRepository { return &MemoryRepository{} }

// Append implémente Repository.
func (r *MemoryRepository) Append(_ context.Context, entry Entry) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.entries = append(r.entries, entry)
	return nil
}

// List implémente Repository ; la copie retournée protège le journal.
func (r *MemoryRepository) List(_ context.Context, merchantID string) ([]Entry, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	own := slices.Clone(r.entries)
	return slices.DeleteFunc(own, func(e Entry) bool { return e.MerchantID != merchantID }), nil
}

// Erase implémente Repository.
func (r *MemoryRepository) Erase(_ context.Context, merchantID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.entries = slices.DeleteFunc(r.entries, func(e Entry) bool { return e.MerchantID == merchantID })
	return nil
}
