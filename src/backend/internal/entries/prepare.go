package entries

import "fmt"

// prepare fixe ce que la commerçante n'a pas dit et refuse ce qui n'a pas de sens
// (FR-033, FR-034, D1, D2). Il ne change jamais ce qui a été dit.
//
// La date : sans date, le jour de l'enregistrement ; une date passée, sans limite ; une
// date future, refusée. L'heure du jour est écartée : seule la date compte.
// Erreurs : ErrFutureDate, ErrInvalidDraft.
func (j *Journal) prepare(draft Draft) (Draft, error) {
	today := dayOf(j.sources.Now())
	switch {
	case draft.OccurredOn.IsZero():
		draft.OccurredOn = today
	case dayOf(draft.OccurredOn).After(today):
		return Draft{}, fmt.Errorf("%w : %s", ErrFutureDate, dayOf(draft.OccurredOn).Format("2006-01-02"))
	default:
		draft.OccurredOn = dayOf(draft.OccurredOn)
	}
	if !canBePending(draft) {
		return Draft{}, ErrInvalidDraft
	}
	return draft, nil
}

// canBePending : un état inconnu est refusé, et seul un achat ou une vente peut rester à régler.
func canBePending(d Draft) bool {
	switch d.Payment {
	case Paid:
		return true
	case Pending:
		return d.Kind == Sale || d.Kind == Purchase
	}
	return false
}
