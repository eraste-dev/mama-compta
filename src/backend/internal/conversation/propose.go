package conversation

import (
	"context"
	"errors"

	"mamancompta/internal/confirmation"
	"mamancompta/internal/entries"
	"mamancompta/internal/messages"
	"mamancompta/internal/money"
)

// propose relit une opération sans rien écrire (FR-006, FR-007).
func (e *Engine) propose(s *session, msg Message, said heard) string {
	s.proposal = nil
	text := normalize(msg.Text)
	draft := entries.Draft{
		MerchantID: msg.MerchantID, Author: msg.MerchantID,
		Kind: said.kind, Label: said.label,
	}
	amount, err := money.Parse(text)
	if errors.Is(err, money.ErrAmbiguous) {
		heard, _ := money.Candidate(text)
		s.proposal = e.newProposal(draft, heard)
		s.proposal.needsScale = true
		return messages.ClarifyAmount(heard)
	}
	if err != nil {
		return messages.Repeat
	}
	s.proposal = e.newProposal(draft, amount)
	return messages.ReadBack(draft.Kind, amount)
}

// proposeCancel demande confirmation avant d'annuler la dernière écriture (FR-008).
func (e *Engine) proposeCancel(ctx context.Context, s *session, merchantID string) (string, error) {
	active, err := e.journal.Active(ctx, merchantID)
	if err != nil {
		return "", err
	}
	s.proposal = nil
	if len(active) == 0 {
		return messages.NothingToCancel, nil
	}
	last := active[len(active)-1]
	s.proposal = e.newProposal(last.Draft, last.Amount)
	s.proposal.cancelID = last.ID
	return messages.ConfirmCancel(last.Kind, last.Amount), nil
}

// draftFor prépare une écriture au nom de la commerçante elle-même.
func draftFor(merchantID string) entries.Draft {
	return entries.Draft{MerchantID: merchantID, Author: merchantID}
}

func (e *Engine) newProposal(draft entries.Draft, amount money.Amount) *proposal {
	return &proposal{draft: draft, pending: confirmation.New(amount, e.now().Add(confirmationDelay))}
}
