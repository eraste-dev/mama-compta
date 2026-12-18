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
	if reply, asked, err := e.answerQuestion(ctx, s, current, msg); asked {
		return reply, err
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
	if current.isFixed() || next.Amount == current.pending.Amount {
		return messages.Repeat, nil
	}
	s.proposal.pending = next
	if current.settle != nil {
		return e.readSettlement(s, next.Amount), nil
	}
	return e.readBack(current.draft, next.Amount), nil
}

// answerQuestion traite la réponse à une question qui n'est pas « oui ou non » : effacement,
// lequel de plusieurs crédits, montant manquant ou échelle d'un montant ambigu.
func (e *Engine) answerQuestion(
	ctx context.Context, s *session, current proposal, msg Message,
) (reply string, asked bool, err error) {
	switch {
	case current.erase:
		reply, err = e.resolveErasure(ctx, s, msg)
	case len(current.choices) > 0:
		reply = e.chooseCredit(s, current, msg.Text)
	case current.needsWho:
		reply, err = e.chooseWho(ctx, s, current, msg)
	case current.needsShape:
		reply, err = e.chooseShape(ctx, s, current, msg)
	case current.needsKind:
		reply, err = e.chooseNature(ctx, s, current, msg)
	case current.needsAmount:
		reply, err = e.provideAmount(ctx, s, current, msg.Text)
	case current.needsScale:
		reply, err = e.clarify(ctx, s, current, msg.Text)
	case current.needsEach:
		reply, err = e.chooseEach(ctx, s, current, msg.Text)
	default:
		return "", false, nil
	}
	return reply, true, err
}

// clarify fixe l'échelle d'un montant ambigu, puis fait confirmer. Un refus ferme
// la question : sans cela, la commerçante resterait piégée jusqu'à l'expiration.
func (e *Engine) clarify(ctx context.Context, s *session, current proposal, text string) (string, error) {
	if confirmation.Answer(text) == confirmation.Cancelled {
		s.proposal = nil
		return messages.NotNoted, nil
	}
	amount, ok := scaled(current.pending.Amount, strings.TrimSpace(normalize(text)))
	if !ok {
		return messages.ClarifyAmount(current.pending.Amount), nil
	}
	return e.offer(ctx, s, current.draft, amount)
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
	if current.settle != nil {
		return e.commitSettlement(ctx, s, msg)
	}
	if current.digest != nil {
		return e.commitDigest(ctx, s, msg)
	}
	if current.cancelSettlement != "" {
		return e.commitSettlementCancel(ctx, s, msg)
	}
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
		switch {
		case draft.Payment == entries.Pending:
			reply = messages.NotedCredit(draft.Kind, draft.Amount)
		case draft.Estimated:
			reply = messages.NotedEstimated(draft.Amount)
		}
	}
	if err != nil {
		return "", err
	}
	s.proposal = nil
	return reply, nil
}
