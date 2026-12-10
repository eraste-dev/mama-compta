package reporting

import (
	"time"

	"mamancompta/internal/entries"
	"mamancompta/internal/money"
)

// Balance est le bilan du mois en cours (FR-012).
type Balance struct {
	Sales     money.Amount
	Net       money.Amount
	Remaining money.Amount // gain moins dépenses personnelles ; hypothèse à valider
	HasData   bool
}

// MonthlyBalance calcule le bilan des écritures actives du mois jusqu'à now.
func MonthlyBalance(active []entries.Entry, now time.Time) Balance {
	month := Summarize(active, Month, now)
	balance := Balance{Net: month.Net, Remaining: month.Net, HasData: month.HasData}
	from := startOf(Month, now.UTC())
	for _, entry := range active {
		if entry.RecordedAt.Before(from) || entry.RecordedAt.After(now) {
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
