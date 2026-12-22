package digest

import (
	"context"
	"sync"
	"time"
)

// Réglages des reprises après un échec d'envoi (FR-010).
const (
	// MaxAttempts : au-delà, le bilan du jour est abandonné.
	MaxAttempts = 3
	// RetryDelay sépare deux essais.
	RetryDelay = 10 * time.Minute
)

// Status est l'état du bilan d'un jour.
type Status string

// États d'un bilan.
const (
	Sending Status = "sending"
	Sent    Status = "sent"
	Failed  Status = "failed"
)

// Markers est le marqueur « un bilan par commerçante et par jour » (table daily_digests).
//
// Pattern : Repository.
type Markers interface {
	// Begin réserve le jour. ok est faux si le bilan est parti, en cours, trop récemment échoué ou
	// abandonné. attempt est le numéro de cet essai, à partir de 1.
	Begin(ctx context.Context, merchantID string, day, now time.Time) (attempt int, ok bool, err error)
	Finish(ctx context.Context, merchantID string, day time.Time, status Status) error
}

type markerKey struct {
	merchantID string
	day        time.Time
}

type marker struct {
	status    Status
	attempts  int
	updatedAt time.Time
}

// MemoryMarkers est un Markers en mémoire.
type MemoryMarkers struct {
	mu      sync.Mutex
	markers map[markerKey]marker
}

var _ Markers = (*MemoryMarkers)(nil)

// NewMemoryMarkers crée un marqueur vide.
func NewMemoryMarkers() *MemoryMarkers { return &MemoryMarkers{markers: map[markerKey]marker{}} }

// Begin voir Markers.
func (m *MemoryMarkers) Begin(_ context.Context, merchantID string, day, now time.Time) (int, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	key := markerKey{merchantID, day}
	current, seen := m.markers[key]
	if seen && (current.status != Failed || current.attempts >= MaxAttempts ||
		now.Sub(current.updatedAt) < RetryDelay) {
		return 0, false, nil
	}
	current.status, current.attempts, current.updatedAt = Sending, current.attempts+1, now
	m.markers[key] = current
	return current.attempts, true, nil
}

// Finish voir Markers.
func (m *MemoryMarkers) Finish(_ context.Context, merchantID string, day time.Time, status Status) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	key := markerKey{merchantID, day}
	current := m.markers[key]
	current.status = status
	m.markers[key] = current
	return nil
}
