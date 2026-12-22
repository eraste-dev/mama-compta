package entries

import (
	"context"
	"slices"
	"sync"
)

// MemoryRepository garde le journal en mémoire pour la démonstration et les tests.
// Tout est perdu à l'arrêt : le stockage SQLite le remplacera.
type MemoryRepository struct {
	mu          sync.RWMutex
	entries     []Entry
	settlements []Settlement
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

// AppendSettlement implémente Repository.
func (r *MemoryRepository) AppendSettlement(_ context.Context, settlement Settlement) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.settlements = append(r.settlements, settlement)
	return nil
}

// ListSettlements implémente Repository ; la copie retournée protège le journal.
func (r *MemoryRepository) ListSettlements(_ context.Context, merchantID string) ([]Settlement, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	own := slices.Clone(r.settlements)
	return slices.DeleteFunc(own, func(s Settlement) bool { return s.MerchantID != merchantID }), nil
}

// Erase implémente Repository : écritures et règlements.
func (r *MemoryRepository) Erase(_ context.Context, merchantID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.entries = slices.DeleteFunc(r.entries, func(e Entry) bool { return e.MerchantID == merchantID })
	r.settlements = slices.DeleteFunc(r.settlements, func(s Settlement) bool {
		return s.MerchantID == merchantID
	})
	return nil
}
