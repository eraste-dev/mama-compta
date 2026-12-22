// Package profile conserve les choix d'une commerçante : bilan du soir actif ou non et son heure (FR-032).
// Il ne contient aucune donnée comptable. Le code d'accès (FR-035) viendra ici, sous forme d'empreinte.
package profile

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
)

// DefaultDigestHour est l'heure d'envoi du bilan du soir, tant que rien n'est choisi.
// Heure UTC, qui est celle d'Abidjan.
const DefaultDigestHour = 19

// ErrInvalid signale un profil sans identifiant ou avec une heure hors de 0 à 23.
var ErrInvalid = errors.New("profil invalide")

// Profile regroupe les choix d'une commerçante.
type Profile struct {
	MerchantID    string
	DigestEnabled bool
	DigestHour    int // 0 à 23
}

// Repository est le stockage des profils.
//
// Pattern : Repository. Implémentation en mémoire ici ; PostgreSQL ensuite (ADR-006).
type Repository interface {
	// Enroll crée le profil par défaut, ou retourne l'existant sans le modifier.
	Enroll(ctx context.Context, merchantID string) (Profile, error)
	Get(ctx context.Context, merchantID string) (Profile, bool, error)
	Save(ctx context.Context, p Profile) error
	List(ctx context.Context) ([]Profile, error)
	// Erase retire le profil (FR-019).
	Erase(ctx context.Context, merchantID string) error
}

// Memory est un Repository en mémoire.
type Memory struct {
	mu       sync.Mutex
	profiles map[string]Profile
}

var _ Repository = (*Memory)(nil)

// NewMemory crée un stockage vide.
func NewMemory() *Memory { return &Memory{profiles: map[string]Profile{}} }

// Enroll voir Repository.
func (m *Memory) Enroll(_ context.Context, merchantID string) (Profile, error) {
	if merchantID == "" {
		return Profile{}, ErrInvalid
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if existing, ok := m.profiles[merchantID]; ok {
		return existing, nil
	}
	created := Profile{MerchantID: merchantID, DigestEnabled: true, DigestHour: DefaultDigestHour}
	m.profiles[merchantID] = created
	return created, nil
}

// Get voir Repository.
func (m *Memory) Get(_ context.Context, merchantID string) (Profile, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	p, ok := m.profiles[merchantID]
	return p, ok, nil
}

// Save voir Repository. Erreur : ErrInvalid.
func (m *Memory) Save(_ context.Context, p Profile) error {
	if p.MerchantID == "" || p.DigestHour < 0 || p.DigestHour > 23 {
		return ErrInvalid
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.profiles[p.MerchantID] = p
	return nil
}

// List voir Repository ; classés par identifiant pour un ordre stable.
func (m *Memory) List(_ context.Context) ([]Profile, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	all := make([]Profile, 0, len(m.profiles))
	for _, p := range m.profiles {
		all = append(all, p)
	}
	slices.SortFunc(all, func(a, b Profile) int { return strings.Compare(a.MerchantID, b.MerchantID) })
	return all, nil
}

// Erase voir Repository.
func (m *Memory) Erase(_ context.Context, merchantID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.profiles, merchantID)
	return nil
}
