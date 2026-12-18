package conversation

import (
	"context"
	"errors"
	"time"

	"mamancompta/internal/confirmation"
	"mamancompta/internal/entries"
	"mamancompta/internal/messages"
	"mamancompta/internal/money"
)

// propose relit une opération sans rien écrire (FR-006, FR-007). Le crédit et le jour dits
// sont lus ici, pour que les règles comme le modèle les respectent (FR-033, FR-034).
func (e *Engine) propose(ctx context.Context, s *session, msg Message, said heard) (string, error) {
	s.proposal = nil
	text := normalize(msg.Text)
	day, future := spokenDay(text, e.today())
	if future {
		return messages.OnlyPast, nil
	}
	draft, refusal := draftOf(msg, said, text, day)
	if said.amount > 0 && refusal == "" && !draftNeedsAnswer(draft, said) {
		if said.askEach {
			return e.askEach(s, draft, said), nil
		}
		return e.offer(ctx, s, draft, said.amount)
	}
	switch {
	case refusal != "":
		return refusal, nil
	case draft.Payment == entries.Pending && draft.Counterparty == "" && !said.whoAsked:
		return e.askCreditWho(s, msg, said, draft), nil
	case draft.Label == totalLabel && said.kind == entries.BusinessExpense && !said.natureKnown:
		return e.askNature(s, msg, draft), nil
	}
	return e.withAmount(ctx, s, utterance{draft: draft, text: text, mayAsk: said.askAmount})
}

// draftOf prépare l'écriture d'une phrase : crédit, tiers, jour, estimation ou total de journée.
// Le refus, non vide, dit pourquoi la phrase ne peut pas devenir une écriture (FR-033, FR-034).
func draftOf(msg Message, said heard, text string, day time.Time) (entries.Draft, string) {
	pending, who := creditOf(msg.Text)
	pending = pending || said.credit
	if who == "" && said.named != "" {
		who = said.named
	}
	if said.whoAsked {
		who = said.who
	}
	total := isDayTotal(text, said.label) && !(said.quantity > 1 && !wholeDay.MatchString(text))
	switch {
	case pending && total:
		return entries.Draft{}, messages.TotalNoCredit
	case pending && said.kind != entries.Sale && said.kind != entries.Purchase:
		return entries.Draft{}, messages.CreditNotAllowed
	}
	draft := entries.Draft{
		MerchantID: msg.MerchantID, Author: msg.MerchantID, Kind: said.kind, Label: said.label,
		OccurredOn: day, Counterparty: who, Estimated: total || estimatedWords.MatchString(text),
	}
	if pending {
		draft.Payment = entries.Pending
	}
	if total {
		draft.Label = totalLabel
	}
	return draft, ""
}

// readBack relit une opération avec tout ce qui en change le sens : crédit, tiers et jour.
func (e *Engine) readBack(draft entries.Draft, amount money.Amount) string {
	return messages.ReadBack(messages.Reading{
		Kind: draft.Kind, Amount: amount, Pending: draft.Payment == entries.Pending,
		Who: draft.Counterparty, When: messages.DayPhrase(draft.OccurredOn, e.today()),
		Estimated: draft.Estimated, DayTotal: draft.Label == totalLabel,
	})
}

// withAmount lit le montant d'une phrase et décide de la suite : relire, demander
// l'échelle, demander le montant (si mayAsk) ou faire répéter. Aucune écriture ici.
func (e *Engine) withAmount(ctx context.Context, s *session, u utterance) (string, error) {
	amount, err := money.Parse(u.text)
	switch {
	case errors.Is(err, money.ErrAmbiguous):
		heard, _ := money.Candidate(u.text)
		s.proposal = e.newProposal(u.draft, heard)
		s.proposal.needsScale = true
		return messages.ClarifyAmount(heard), nil
	case errors.Is(err, money.ErrNoAmount) && u.mayAsk:
		s.proposal = e.newProposal(u.draft, 0)
		s.proposal.needsAmount = true
		return messages.AskAmount, nil
	case err != nil:
		return messages.Repeat, nil
	}
	return e.offer(ctx, s, u.draft, amount)
}

// provideAmount reprend une opération comprise dont le montant manquait. Un refus la
// ferme ; une réponse sans montant le redemande, sans jamais rien écrire (FR-007).
func (e *Engine) provideAmount(
	ctx context.Context, s *session, current proposal, text string,
) (string, error) {
	if confirmation.Answer(text) == confirmation.Cancelled {
		s.proposal = nil
		return messages.NotNoted, nil
	}
	return e.withAmount(ctx, s, utterance{draft: current.draft, text: normalize(text), mayAsk: true})
}

// proposeCancel demande confirmation avant d'annuler la dernière écriture (FR-008).
func (e *Engine) proposeCancel(ctx context.Context, s *session, merchantID string) (string, error) {
	books, err := e.Books(ctx, merchantID)
	if err != nil {
		return "", err
	}
	s.proposal = nil
	if reply, ok := e.latestSettlementCancel(s, books); ok {
		return reply, nil
	}
	active := books.Entries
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

// draftNeedsAnswer dit si l'écriture doit d'abord faire poser une question (nom d'un crédit, nature d'une
// dépense) avant que le montant calculé par le code puisse être relu.
func draftNeedsAnswer(draft entries.Draft, said heard) bool {
	askWho := draft.Payment == entries.Pending && draft.Counterparty == "" && !said.whoAsked
	askNature := draft.Label == totalLabel && said.kind == entries.BusinessExpense && !said.natureKnown
	return askWho || askNature
}
