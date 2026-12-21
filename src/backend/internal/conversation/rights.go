package conversation

import (
	"context"

	"mamancompta/internal/confirmation"
	"mamancompta/internal/messages"
)

// proposeErasure demande confirmation avant tout effacement (FR-019).
func (e *Engine) proposeErasure(s *session, merchantID string) string {
	s.proposal = e.newProposal(draftFor(merchantID), 0)
	s.proposal.erase = true
	return messages.AskErase
}

// resolveErasure n'efface que sur un « oui » clair : journal, consentement et réponses.
func (e *Engine) resolveErasure(ctx context.Context, s *session, msg Message) (string, error) {
	// Réponse stricte : un effacement ne se confirme pas par un « ok » ou un « correct » ambigu.
	switch confirmation.AnswerStrict(msg.Text) {
	case confirmation.Confirmed:
		if err := e.journal.Erase(ctx, msg.MerchantID); err != nil {
			return "", err
		}
		if err := e.eraseProfile(ctx, msg.MerchantID); err != nil {
			return "", err
		}
		if err := e.eraseConsent(ctx, msg.MerchantID); err != nil {
			return "", err
		}
		// Remise à neuf sur place : seul l'accusé de ce message sera retenu.
		*s = session{replies: map[string]string{}}
		return messages.Erased, nil
	case confirmation.Cancelled:
		s.proposal = nil
		return messages.DataKept, nil
	}
	return messages.AskErase, nil
}
