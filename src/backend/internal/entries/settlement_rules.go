package entries

import (
	"context"
	"slices"
	"time"

	"mamancompta/internal/money"
)

// validRequest vérifie ce qui ne dépend d'aucun journal : qui, par qui, et un montant admissible.
func validRequest(req SettleRequest) bool {
	return req.MerchantID != "" && req.Author != "" && req.Amount > 0 && req.Amount <= money.Max
}

// bySource retrouve le règlement déjà enregistré pour un message : un message rejoué ne règle pas deux fois.
func bySource(history []Settlement, sourceID string) (Settlement, bool) {
	if sourceID == "" {
		return Settlement{}, false
	}
	i := slices.IndexFunc(history, func(s Settlement) bool { return s.SourceID == sourceID })
	if i < 0 {
		return Settlement{}, false
	}
	return history[i], true
}

// pendingEntry retrouve l'opération à crédit en vigueur d'une commerçante.
// Erreurs : ErrNotActive (inconnue, remplacée ou d'une autre), ErrNotPending (déjà réglée comptant).
func (j *Journal) pendingEntry(ctx context.Context, merchantID, entryID string) (Entry, error) {
	active, err := j.Active(ctx, merchantID)
	if err != nil {
		return Entry{}, err
	}
	i := slices.IndexFunc(active, func(e Entry) bool { return e.ID == entryID })
	if i < 0 {
		return Entry{}, ErrNotActive
	}
	if active[i].Payment != Pending {
		return Entry{}, ErrNotPending
	}
	return active[i], nil
}

// settlementDay fixe le jour du règlement : aujourd'hui par défaut, jamais futur, jamais
// avant l'opération qu'il règle (FR-033, D2). Erreurs : ErrFutureDate, ErrInvalidDraft.
func (j *Journal) settlementDay(req SettleRequest, entry Entry) (time.Time, error) {
	today := dayOf(j.sources.Now())
	if req.OccurredOn.IsZero() {
		return today, nil
	}
	day := dayOf(req.OccurredOn)
	switch {
	case day.After(today):
		return time.Time{}, ErrFutureDate
	case day.Before(entry.Day()):
		return time.Time{}, ErrInvalidDraft
	}
	return day, nil
}

// activeSettlements écarte les règlements annulés et ceux qu'une ligne a remplacés.
func activeSettlements(history []Settlement) []Settlement {
	replaced := map[string]bool{}
	for _, s := range history {
		replaced[s.Replaces] = true
	}
	return slices.DeleteFunc(slices.Clone(history), func(s Settlement) bool {
		return s.Cancelled || replaced[s.ID]
	})
}

// LeftToSettle retourne ce qui reste dû sur une opération, les règlements en vigueur étant connus.
func LeftToSettle(entry Entry, active []Settlement) Amount { return remainingOf(entry, active) }

// remainingOf est le montant de l'opération moins ses règlements en vigueur.
func remainingOf(entry Entry, active []Settlement) Amount {
	left := entry.Amount
	for _, s := range active {
		if s.EntryID == entry.ID {
			left -= s.Amount
		}
	}
	return left
}
