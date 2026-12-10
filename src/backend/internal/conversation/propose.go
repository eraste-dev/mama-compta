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
	draft := entries.Draft{
		MerchantID: msg.MerchantID, Author: msg.MerchantID,
		Kind: said.kind, Label: said.label,
	}
	return e.withAmount(s, draft, normalize(msg.Text), said.askAmount)
}

// withAmount lit le montant d'une phrase et décide de la suite : relire, demander
// l'échelle, demander le montant (si mayAsk) ou faire répéter. Aucune écriture ici.
func (e *Engine) withAmount(s *session, draft entries.Draft, text string, mayAsk bool) string {
	amount, err := money.Parse(text)
	switch {
	case errors.Is(err, money.ErrAmbiguous):
		heard, _ := money.Candidate(text)
		s.proposal = e.newProposal(draft, heard)
		s.proposal.needsScale = true
		return messages.ClarifyAmount(heard)
	case errors.Is(err, money.ErrNoAmount) && mayAsk:
		s.proposal = e.newProposal(draft, 0)
		s.proposal.needsAmount = true
		return messages.AskAmount
	case err != nil:
		return messages.Repeat
	}
	s.proposal = e.newProposal(draft, amount)
	return messages.ReadBack(draft.Kind, amount)
}

// provideAmount reprend une opération comprise dont le montant manquait. Un refus la
// ferme ; une réponse sans montant le redemande, sans jamais rien écrire (FR-007).
func (e *Engine) provideAmount(s *session, current proposal, text string) string {
	if confirmation.Answer(text) == confirmation.Cancelled {
		s.proposal = nil
		return messages.NotNoted
	}
	return e.withAmount(s, current.draft, normalize(text), true)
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
