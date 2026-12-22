package conversation

import (
	"context"

	"mamancompta/internal/confirmation"
	"mamancompta/internal/messages"
)

// askConsent recueille l'accord. Rien d'autre n'est lu ni gardé avant (FR-018).
func (e *Engine) askConsent(s *session, msg Message) string {
	answer := confirmation.Awaiting
	if s.consentAsked {
		answer = confirmation.Answer(msg.Text)
	}
	switch answer {
	case confirmation.Confirmed:
		s.consent = &Consent{At: e.now().UTC(), TextVersion: consentTextVersion, MessageID: msg.ID}
		return messages.ConsentGiven
	case confirmation.Cancelled:
		s.consentAsked = false
		return messages.NotNoted
	}
	s.consentAsked = true
	return messages.AskConsent
}

// UseConsents branche le stockage des accords. Sans lui, l'accord reste en mémoire (FR-018).
func (e *Engine) UseConsents(consents Consents) {
	e.rewire(func(w *wiring) { w.consents = consents })
}

// loadConsent reprend l'accord déjà donné, une seule fois par session : après un redémarrage,
// la commerçante n'a pas à redire « oui, je suis d'accord ».
func (e *Engine) loadConsent(ctx context.Context, s *session, merchantID string) error {
	consents := e.wired().consents
	if consents == nil || s.consentLoaded || s.consent != nil {
		return nil
	}
	found, ok, err := consents.Find(ctx, merchantID)
	if err != nil {
		return err
	}
	s.consentLoaded = true
	if ok {
		s.consent = &found
	}
	return nil
}

// saveConsent garde l'accord donné.
func (e *Engine) saveConsent(ctx context.Context, merchantID string, consent Consent) error {
	consents := e.wired().consents
	if consents == nil {
		return nil
	}
	return consents.Save(ctx, merchantID, consent)
}

// eraseConsent retire l'accord conservé avec les autres données (FR-019).
func (e *Engine) eraseConsent(ctx context.Context, merchantID string) error {
	consents := e.wired().consents
	if consents == nil {
		return nil
	}
	return consents.Erase(ctx, merchantID)
}
