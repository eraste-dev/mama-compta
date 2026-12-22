package reporting

import "mamancompta/internal/entries"

// outstanding calcule ce qui reste à encaisser (ventes à crédit) et à payer (achats à crédit)
// en retranchant les règlements en vigueur (FR-034, D1). C'est un stock : aucune date n'entre en jeu.
func outstanding(books Books) (toCollect, toPay entries.Amount) {
	settled := make(map[string]entries.Amount, len(books.Settlements))
	for _, s := range books.Settlements {
		settled[s.EntryID] += s.Amount
	}
	for _, e := range books.Entries {
		if e.Payment != entries.Pending {
			continue
		}
		left := e.Amount - settled[e.ID]
		switch e.Kind {
		case entries.Sale:
			toCollect += left
		case entries.Purchase:
			toPay += left
		}
	}
	return toCollect, toPay
}
