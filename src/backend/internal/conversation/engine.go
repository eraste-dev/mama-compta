package conversation

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"time"

	"mamancompta/internal/entries"
)

// ErrInvalidMessage signale un message sans identifiant ou sans commerçante.
var ErrInvalidMessage = errors.New("message invalide")

// Engine traite les messages d'une même commerçante un par un, et ceux de commerçantes différentes
// en parallèle : chaque session a son verrou, si bien qu'un appel lent au modèle n'en fait attendre aucune autre.
// L'état devra passer en base pour tenir plusieurs instances.
type Engine struct {
	mu       sync.Mutex // protège seulement la table des sessions, jamais un traitement
	journal  Ledger
	now      func() time.Time
	sessions map[string]*session
	// wiring : les services facultatifs, remplaçables à chaud (voir wiring.go).
	wiring atomic.Pointer[wiring]
	// wiringMu sérialise les remplacements de services.
	wiringMu sync.Mutex
}

// NewEngine assemble le moteur avec son journal et son horloge.
func NewEngine(journal Ledger, now func() time.Time) *Engine {
	e := &Engine{journal: journal, now: now, sessions: map[string]*session{}}
	e.wiring.Store(&wiring{})
	return e
}

// Handle retourne la phrase à dire en réponse. Un message déjà traité redonne la même
// réponse sans nouvel effet. Erreurs : ErrInvalidMessage ou stockage.
func (e *Engine) Handle(ctx context.Context, msg Message) (string, error) {
	if msg.ID == "" || msg.MerchantID == "" {
		return "", ErrInvalidMessage
	}
	s, err := e.session(msg.MerchantID)
	if err != nil {
		return "", err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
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
	if s := e.existing(merchantID); s != nil {
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.consent != nil {
			return *s.consent, true
		}
	}
	// Après un redémarrage, aucune session n'existe encore : l'accord est lu dans le stockage.
	if consents := e.wired().consents; consents != nil {
		if found, ok, err := consents.Find(context.Background(), merchantID); err == nil && ok {
			return found, true
		}
	}
	return Consent{}, false
}

// session retourne la session d'une commerçante, créée au besoin. Le verrou de la table n'est tenu que le
// temps de la chercher : l'appelant prend ensuite le verrou de la session.
func (e *Engine) session(merchantID string) (*session, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.sessions[merchantID] == nil {
		if len(e.sessions) >= maxSessions {
			return nil, ErrTooManySessions
		}
		e.sessions[merchantID] = &session{replies: map[string]string{}}
	}
	return e.sessions[merchantID], nil
}

// existing retourne la session si elle existe déjà, sans jamais en créer (lecture seule).
func (e *Engine) existing(merchantID string) *session {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.sessions[merchantID]
}
