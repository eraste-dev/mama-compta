// Package accounttest fournit un dépôt de comptes en mémoire et le contrat que tout dépôt doit respecter.
package accounttest

import (
	"context"
	"sync"
	"time"

	"mamancompta/internal/account"
)

// Memory est un dépôt en mémoire, pour les tests du service.
//
// Pattern : Repository (adaptateur de test).
type Memory struct {
	mu       sync.Mutex
	records  []account.Record
	attempts map[string][]time.Time
}

var _ account.Repository = (*Memory)(nil)

// NewMemory crée un dépôt vide.
func NewMemory() *Memory { return &Memory{attempts: map[string][]time.Time{}} }

// Create voir account.Repository.
func (m *Memory) Create(_ context.Context, record account.Record) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, existing := range m.records {
		switch {
		case existing.MerchantID == record.MerchantID:
			return account.ErrHasAccount
		case existing.PhoneHash == record.PhoneHash:
			return account.ErrTaken
		}
	}
	m.records = append(m.records, record)
	return nil
}

// ByPhone voir account.Repository.
func (m *Memory) ByPhone(_ context.Context, phoneHash string) (account.Record, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, record := range m.records {
		if record.PhoneHash == phoneHash {
			return record, nil
		}
	}
	return account.Record{}, account.ErrNotFound
}

// List voir account.Repository.
func (m *Memory) List(context.Context) ([]account.Record, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]account.Record(nil), m.records...), nil
}

// SetBlocked voir account.Repository.
func (m *Memory) SetBlocked(_ context.Context, merchantID string, blocked bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.records {
		if m.records[i].MerchantID == merchantID {
			m.records[i].Blocked = blocked
			return nil
		}
	}
	return account.ErrNotFound
}

// AddAttempt voir account.Repository.
func (m *Memory) AddAttempt(_ context.Context, key string, at time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.attempts[key] = append(m.attempts[key], at)
	return nil
}

// CountAttempts voir account.Repository.
func (m *Memory) CountAttempts(_ context.Context, key string, since time.Time) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	count := 0
	for _, at := range m.attempts[key] {
		if !at.Before(since) {
			count++
		}
	}
	return count, nil
}
