package conversation

import (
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
