package conversation

import (
	"context"
	"errors"
	"sync"
	"time"

	"mamancompta/internal/entries"
	"mamancompta/internal/assistant"
	"mamancompta/internal/understanding"
)

// ErrInvalidMessage signale un message sans identifiant ou sans commerçante.
var ErrInvalidMessage = errors.New("message invalide")

// Engine traite les messages un par un.
//
// Un seul verrou suffit à la démonstration ; en production, il en faudra un par
// commerçante et l'état devra être en base.
type Engine struct {
	mu       sync.Mutex
	journal  Ledger
	now      func() time.Time
	sessions map[string]*session
	// interpreter est facultatif. Son appel se fait sous le verrou : acceptable en
	// démonstration, à sortir du verrou avant plusieurs commerçantes.
	interpreter understanding.Interpreter
	// assistant est facultatif : sans lui, une question hors comptabilité fait seulement répéter (ADR-008).
	assistant assistant.Assistant
	// help est facultative : les textes d'aide donnés à l'assistant (ADR-008).
	help Helper
	// reviewer est facultatif : sans lui, un message douteux fait seulement répéter.
	reviewer Reviewer
	// profiles est facultatif : sans lui, pas de bilan du soir automatique (FR-032).
	profiles Profiles
	// consents est facultatif : sans lui, l'accord ne survit pas au redémarrage.
	consents Consents
}

// NewEngine assemble le moteur avec son journal et son horloge.
func NewEngine(journal Ledger, now func() time.Time) *Engine {
	return &Engine{journal: journal, now: now, sessions: map[string]*session{}}
}

// Handle retourne la phrase à dire en réponse. Un message déjà traité redonne la même
// réponse sans nouvel effet. Erreurs : ErrInvalidMessage ou stockage.
func (e *Engine) Handle(ctx context.Context, msg Message) (string, error) {
	if msg.ID == "" || msg.MerchantID == "" {
		return "", ErrInvalidMessage
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	s, err := e.session(msg.MerchantID)
	if err != nil {
		return "", err
	}
	if err := e.loadConsent(ctx, s, msg.MerchantID); err != nil {
		return "", err
	}
	if reply, seen := s.replies[msg.ID]; seen {
		return reply, nil
	}
	reply, err := e.dispatch(ctx, s, msg)
	if err != nil {
		return "", err
	}
	s.remember(msg.ID, reply)
	return reply, nil
}

// Journal retourne les écritures en vigueur d'une commerçante.
func (e *Engine) Journal(ctx context.Context, merchantID string) ([]entries.Entry, error) {
	return e.journal.Active(ctx, merchantID)
}

// ConsentOf retourne l'accord enregistré, s'il existe.
func (e *Engine) ConsentOf(merchantID string) (Consent, bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if s := e.sessions[merchantID]; s != nil && s.consent != nil {
		return *s.consent, true
	}
	// Après un redémarrage, aucune session n'existe encore : l'accord est lu dans le stockage.
	if e.consents != nil {
		if found, ok, err := e.consents.Find(context.Background(), merchantID); err == nil && ok {
			return found, true
		}
	}
	return Consent{}, false
}

func (e *Engine) session(merchantID string) (*session, error) {
	if e.sessions[merchantID] == nil {
		if len(e.sessions) >= maxSessions {
			return nil, ErrTooManySessions
		}
		e.sessions[merchantID] = &session{replies: map[string]string{}}
	}
	return e.sessions[merchantID], nil
}
