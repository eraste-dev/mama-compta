package reporting

import (
	"time"

	"mamancompta/internal/entries"
	"mamancompta/internal/money"
)

// Balance est le bilan du mois en cours (FR-012).
type Balance struct {
	// Sales : tout ce qui a été vendu ce mois, à crédit compris (le chiffre d'affaires).
	Sales money.Amount
	// Net : le gain, compté à l'encaissement et au paiement (FR-034, D1).
	Net       money.Amount
	Remaining money.Amount // gain moins dépenses personnelles ; hypothèse à valider
	ToCollect money.Amount // reste à encaisser, toutes dates confondues
	ToPay     money.Amount // reste à payer, toutes dates confondues
	HasData   bool
}

// MonthlyBalance calcule le bilan du mois jusqu'à now, à la date de l'opération (FR-033).
func MonthlyBalance(books Books, now time.Time) Balance {
	month := Summarize(books, Month, now)
	balance := Balance{
		Net: month.Net, Remaining: month.Net, HasData: month.HasData,
		ToCollect: month.ToCollect, ToPay: month.ToPay,
	}
	from := startOf(Month, now.UTC())
	for _, entry := range books.Entries {
		if day := entry.Day(); day.Before(from) || day.After(now) {
			continue
		}
		switch entry.Kind {
		case entries.Sale:
			balance.Sales += entry.Amount
		case entries.PersonalExpense:
			balance.Remaining -= entry.Amount
			balance.HasData = true
		}
	}
	return balance
}
