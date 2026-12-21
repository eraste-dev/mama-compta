package conversation

import (
	"context"
	"regexp"

	"mamancompta/internal/confirmation"
	"mamancompta/internal/entries"
	"mamancompta/internal/messages"
	"mamancompta/internal/money"
)

// totalLabel marque l'écriture d'un total de journée (FR-033) : même mot au journal et à la relecture.
const totalLabel = "total de la journée"

var (
	estimatedWords = regexp.MustCompile(`environ|à peu près|presque|approximativement`)
	totalWords     = regexp.MustCompile(`en tout|au total|dans la journée|toute la journée|ma journée`)
	spokenWhen     = regexp.MustCompile(`aujourd|hier|ce jour`)
	madeAmount     = regexp.MustCompile(`j'ai fait \d`)
	singleWords    = regexp.MustCompile(`seule|une vente`)
	wholeDay       = regexp.MustCompile(`journée`) // « 3 sacs, 75 000 en tout » : total des sacs ; « en tout dans la journée » : la journée
	wholeDayWords  = regexp.MustCompile(`total|journée`)
	businessWords  = regexp.MustCompile(`commerce|boutique|affaires`)
	stockWords     = regexp.MustCompile(`marchandise|stock`)
)

// isDayTotal dit si la phrase donne le total d'une journée plutôt qu'une seule opération (FR-033).
// Un montant « environ » sans produit mais avec un jour dit est aussi un total.
func isDayTotal(text, label string) bool {
	if totalWords.MatchString(text) {
		return true
	}
	return estimatedWords.MatchString(text) && label == "" && spokenWhen.MatchString(text)
}

// madeAnAmount : « j'ai fait 25 000 », sans dire si c'est une vente ou le total du jour.
func madeAnAmount(text string) bool {
	return madeAmount.MatchString(text) && operationKind(text) == 0
}

// askShape demande si « j'ai fait 25 000 » est une vente ou le total du jour : on ne devine pas (FR-033).
func (e *Engine) askShape(s *session, msg Message) string {
	s.proposal = e.newProposal(entries.Draft{Kind: entries.Sale}, 0)
	s.proposal.needsShape, s.proposal.origin = true, msg
	return messages.AskShape
}

// chooseShape reprend la phrase d'origine selon la réponse : total de journée ou vente seule.
func (e *Engine) chooseShape(ctx context.Context, s *session, current proposal, msg Message) (string, error) {
	origin := current.origin
	switch text := normalize(msg.Text); {
	case confirmation.Answer(text) == confirmation.Cancelled:
		s.proposal = nil
		return messages.NotNoted, nil
	case wholeDayWords.MatchString(text):
		origin.Text += " en tout"
	case !singleWords.MatchString(text):
		return messages.AskShape, nil
	}
	return e.propose(ctx, s, origin, heard{kind: entries.Sale, askAmount: true})
}

// askNature demande la nature d'un total de dépenses : elle change le gain (FR-004, FR-033).
func (e *Engine) askNature(s *session, msg Message, draft entries.Draft) string {
	s.proposal = e.newProposal(draft, 0)
	s.proposal.needsKind, s.proposal.origin = true, msg
	return messages.AskNature
}

// chooseNature reprend la phrase d'origine avec la nature répondue.
func (e *Engine) chooseNature(
	ctx context.Context, s *session, current proposal, msg Message,
) (string, error) {
	text := normalize(msg.Text)
	if confirmation.Answer(text) == confirmation.Cancelled {
		s.proposal = nil
		return messages.NotNoted, nil
	}
	kind, said := natureIn(text)
	if !said {
		return messages.AskNature, nil
	}
	return e.propose(ctx, s, current.origin, heard{kind: kind, askAmount: true, natureKnown: true})
}

// natureIn lit la nature d'une sortie d'argent dite dans la phrase : marchandise, commerce ou dépense personnelle.
// said est faux quand rien n'est dit : on le demande alors (FR-004).
func natureIn(text string) (kind entries.Kind, said bool) {
	switch {
	case stockWords.MatchString(text):
		return entries.Purchase, true
	case businessWords.MatchString(text):
		return entries.BusinessExpense, true
	case personalAnswer.MatchString(text):
		return entries.PersonalExpense, true
	}
	return 0, false
}

// offer relit l'opération ; pour un total de journée, il ne propose que la différence avec
// ce qui est déjà noté (D3), afin de ne jamais compter deux fois.
func (e *Engine) offer(
	ctx context.Context, s *session, draft entries.Draft, amount money.Amount,
) (string, error) {
	if draft.Label != totalLabel {
		s.proposal = e.newProposal(draft, amount)
		return e.readBack(draft, amount), nil
	}
	existing, err := e.alreadyNoted(ctx, draft)
	if err != nil {
		return "", err
	}
	switch {
	case existing == 0:
		s.proposal = e.newProposal(draft, amount)
		return e.readBack(draft, amount), nil
	case amount <= existing:
		s.proposal = nil
		return messages.AlreadyNoted(existing, messages.DayPhrase(draft.OccurredOn, e.today())), nil
	}
	s.proposal = e.newProposal(draft, amount-existing)
	s.proposal.fixed = true
	return messages.AddDifference(existing, amount-existing), nil
}

// alreadyNoted additionne ce qui est noté pour la même nature et le même jour.
func (e *Engine) alreadyNoted(ctx context.Context, draft entries.Draft) (money.Amount, error) {
	active, err := e.journal.Active(ctx, draft.MerchantID)
	if err != nil {
		return 0, err
	}
	var sum money.Amount
	for _, entry := range active {
		if entry.Kind == draft.Kind && entry.Day().Equal(draft.OccurredOn) {
			sum += entry.Amount
		}
	}
	return sum, nil
}
