package digest

import (
	"context"
	"sync"
	"time"
)

// Outgoing est un message envoyé par le système.
type Outgoing struct {
	At   time.Time
	Text string
}

// Mailbox est l'envoi de la démonstration : les messages restent en mémoire, lisibles par le simulateur.
// Aucun canal réel n'est utilisé avant l'accord du pilote (WhatsApp, FR-013).
//
// Pattern : Adapter du port Sender.
type Mailbox struct {
	mu   sync.Mutex
	now  func() time.Time
	sent map[string][]Outgoing
}

var _ Sender = (*Mailbox)(nil)

// NewMailbox crée une boîte vide.
func NewMailbox(now func() time.Time) *Mailbox {
	return &Mailbox{now: now, sent: map[string][]Outgoing{}}
}

// Send range le message dans la boîte de la commerçante.
func (m *Mailbox) Send(_ context.Context, merchantID, text string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sent[merchantID] = append(m.sent[merchantID], Outgoing{At: m.now().UTC(), Text: text})
	return nil
}

// Messages retourne les messages reçus par une commerçante, du plus ancien au plus récent.
func (m *Mailbox) Messages(merchantID string) []Outgoing {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]Outgoing(nil), m.sent[merchantID]...)
}
