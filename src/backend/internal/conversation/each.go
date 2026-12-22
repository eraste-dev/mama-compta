package conversation

import (
	"context"
	"regexp"

	"mamancompta/internal/confirmation"
	"mamancompta/internal/entries"
	"mamancompta/internal/messages"
	"mamancompta/internal/money"
)

// Quand une quantité est dite avec un seul montant (« 3 sacs de 20 000 »), on ne sait pas si c'est le total ou le
// prix de chaque sac. On pose la question plutôt que de deviner, puis le code fait la multiplication (NFR-003).
var (
	perUnitAnswer = regexp.MustCompile(`\bchacune?\b|\bchaque\b|\bpièce\b|\bl'une?\b|\bpar\b|\bunité\b|\bsac\b`)
	inAllWords    = regexp.MustCompile(`\ben tout\b|\bau total\b|\btotal\b|\bensemble\b|\bpour le tout\b|\btout\b`)
)

// askEach garde l'écriture comprise et demande « en tout » ou « chacun ». Aucune écriture ici (FR-007).
func (e *Engine) askEach(s *session, draft entries.Draft, said heard) string {
	s.proposal = e.newProposal(draft, said.amount)
	s.proposal.needsEach, s.proposal.said = true, said
	return messages.AskEach(said.amount)
}

// chooseEach reprend l'écriture selon la réponse : « chacun » multiplie par la quantité, « en tout » garde le
// montant dit, « non » abandonne. Toute autre réponse redemande, sans rien écrire.
func (e *Engine) chooseEach(ctx context.Context, s *session, current proposal, text string) (string, error) {
	answer := normalize(text)
	said := current.said
	switch {
	case confirmation.Answer(answer) == confirmation.Cancelled:
		s.proposal = nil
		return messages.NotNoted, nil
	case inAllWords.MatchString(answer) && !perUnitAnswer.MatchString(answer):
		return e.offer(ctx, s, current.draft, said.amount)
	case perUnitAnswer.MatchString(answer) && !inAllWords.MatchString(answer):
		total, ok := timesQuantity(said.amount, said.quantity)
		if !ok {
			s.proposal = nil
			return messages.Repeat, nil
		}
		return e.offer(ctx, s, current.draft, total)
	}
	return messages.AskEach(said.amount), nil
}

// timesQuantity multiplie un prix par une quantité, avec les limites d'un montant plausible.
func timesQuantity(price money.Amount, quantity int) (money.Amount, bool) {
	if quantity < 1 || quantity > maxQuantity || price > money.Max/money.Amount(quantity) {
		return 0, false
	}
	return price * money.Amount(quantity), true
}
