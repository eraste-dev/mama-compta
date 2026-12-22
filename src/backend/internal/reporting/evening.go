package reporting

import (
	"time"

	"mamancompta/internal/entries"
)

// EveningSummary est le bilan du soir : ce qui a été noté et encaissé ou payé aujourd'hui (FR-032).
// Les dépenses personnelles sont à part et hors du reste (D7) ; le crédit n'y entre qu'à l'encaissement (D1).
type EveningSummary struct {
	Sales, Expenses, Net, Personal entries.Amount
	// ToCollect et ToPay sont des restes dus, toutes dates confondues.
	ToCollect, ToPay entries.Amount
	// Estimated : une écriture du jour est approximative, tout le bilan se dit « environ » (D3).
	Estimated bool
	// HasData faux : ne communiquer aucun montant (NFR-015).
	HasData bool
}

// Evening calcule le bilan du jour de now (UTC, heure d'Abidjan) : écritures et règlements en vigueur.
func Evening(books Books, now time.Time) EveningSummary {
	today := dayStart(now)
	summary := EveningSummary{}
	summary.ToCollect, summary.ToPay = outstanding(books)
	known := make(map[string]entries.Entry, len(books.Entries))
	for _, e := range books.Entries {
		known[e.ID] = e
		if e.Day().Equal(today) {
			summary.add(e, e.Amount, e.Payment == entries.Pending)
		}
	}
	for _, s := range books.Settlements {
		if e, ok := known[s.EntryID]; ok && s.Day().Equal(today) {
			summary.add(e, s.Amount, false)
		}
	}
	summary.Net = summary.Sales - summary.Expenses
	return summary
}

// add range un mouvement du jour. Un crédit non réglé prouve qu'on a noté, sans entrer dans les montants.
func (s *EveningSummary) add(e entries.Entry, amount entries.Amount, unpaid bool) {
	s.HasData = true
	s.Estimated = s.Estimated || e.Estimated
	if unpaid {
		return
	}
	switch e.Kind {
	case entries.Sale:
		s.Sales += amount
	case entries.Purchase, entries.BusinessExpense:
		s.Expenses += amount
	case entries.PersonalExpense:
		s.Personal += amount
	}
}

func dayStart(t time.Time) time.Time {
	year, month, day := t.UTC().Date()
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}
