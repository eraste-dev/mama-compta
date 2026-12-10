package conversation

import (
	"context"
	"strings"

	"mamancompta/internal/confirmation"
	"mamancompta/internal/entries"
	"mamancompta/internal/messages"
	"mamancompta/internal/money"
)

const thousand money.Amount = 1_000

// resolve applique la réponse à la proposition en attente.
func (e *Engine) resolve(ctx context.Context, s *session, msg Message) (string, error) {
	current := *s.proposal
	if e.now().After(current.pending.ExpiresAt) {
		s.proposal = nil
		return messages.Repeat, nil
	}
	if current.erase {
		return e.resolveErasure(ctx, s, msg)
	}
	if current.needsAmount {
		return e.provideAmount(s, current, msg.Text), nil
	}
	if current.needsScale {
		return e.clarify(s, current, msg.Text), nil
	}
	next := current.pending.Reply(msg.Text, e.now())
	switch next.State {
	case confirmation.Confirmed:
		return e.commit(ctx, s, msg)
	case confirmation.Cancelled:
		s.proposal = nil
		return messages.NotNoted, nil
	}
	// Une annulation ne se corrige pas : seul oui ou non la résout.
	if current.cancelID != "" || next.Amount == current.pending.Amount {
		return messages.Repeat, nil
	}
	s.proposal.pending = next
	return messages.ReadBack(current.draft.Kind, next.Amount), nil
}

// clarify fixe l'échelle d'un montant ambigu, puis fait confirmer. Un refus ferme
// la question : sans cela, la commerçante resterait piégée jusqu'à l'expiration.
func (e *Engine) clarify(s *session, current proposal, text string) string {
	if confirmation.Answer(text) == confirmation.Cancelled {
		s.proposal = nil
		return messages.NotNoted
	}
	amount, ok := scaled(current.pending.Amount, strings.TrimSpace(normalize(text)))
	if !ok {
		return messages.ClarifyAmount(current.pending.Amount)
	}
	s.proposal = e.newProposal(current.draft, amount)
	return messages.ReadBack(current.draft.Kind, amount)
}

func scaled(heard money.Amount, answer string) (money.Amount, bool) {
	switch answer {
	case "mille":
		return heard * thousand, true
	case "franc", "francs":
		return heard, true
	}
	amount, err := money.Parse(answer)
	return amount, err == nil
}

// commit écrit après le « oui » ; en cas d'échec la proposition reste en attente.
func (e *Engine) commit(ctx context.Context, s *session, msg Message) (string, error) {
	current := *s.proposal
	reply := messages.Noted
	var err error
	if current.cancelID != "" {
		owner := msg.MerchantID
		change := entries.Change{MerchantID: owner, EntryID: current.cancelID, Author: owner}
		_, err = e.journal.Cancel(ctx, change)
		reply = messages.CancelDone
	} else {
		draft := current.draft
		draft.Amount, draft.SourceID = current.pending.Amount, msg.ID
		_, err = e.journal.Record(ctx, draft)
	}
	if err != nil {
		return "", err
	}
	s.proposal = nil
	return reply, nil
}
