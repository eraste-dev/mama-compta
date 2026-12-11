package reporting

import (
	"time"

	"mamancompta/internal/entries"
)

// effect donne le signe de chaque nature ; les natures absentes sont hors résultat.
var effect = map[entries.Kind]entries.Amount{
	entries.Sale: 1, entries.Purchase: -1, entries.BusinessExpense: -1,
}

// flow est un mouvement d'argent daté. Un crédit non réglé est un mouvement de montant nul :
// il prouve que quelque chose a été noté, sans entrer dans le gain.
type flow struct {
	day    time.Time
	amount entries.Amount
}

// Summarize calcule le résultat des écritures et règlements en vigueur, du début de la
// période jusqu'à now, à la date de l'opération (FR-033, D2) et à l'encaissement (D1).
// Les dates sont en UTC, qui est l'heure d'Abidjan.
func Summarize(books Books, period Period, now time.Time) Summary {
	summary := Summary{Period: period}
	summary.ToCollect, summary.ToPay = outstanding(books)
	from := startOf(period, now.UTC())
	for _, f := range flowsOf(books) {
		if f.day.Before(from) || f.day.After(now) {
			continue
		}
		summary.Net += f.amount
		summary.HasData = true
	}
	return summary
}

// flowsOf transforme les écritures et les règlements en mouvements d'argent.
func flowsOf(books Books) []flow {
	known := make(map[string]entries.Entry, len(books.Entries))
	flows := make([]flow, 0, len(books.Entries)+len(books.Settlements))
	for _, e := range books.Entries {
		sign := effect[e.Kind]
		if sign == 0 {
			continue
		}
		known[e.ID] = e
		amount := sign * e.Amount
		if e.Payment == entries.Pending {
			amount = 0 // il comptera au règlement
		}
		flows = append(flows, flow{day: e.Day(), amount: amount})
	}
	for _, s := range books.Settlements {
		if e, ok := known[s.EntryID]; ok {
			flows = append(flows, flow{day: s.Day(), amount: effect[e.Kind] * s.Amount})
		}
	}
	return flows
}

func startOf(period Period, now time.Time) time.Time {
	year, month, day := now.Date()
	switch period {
	case Week:
		day -= (int(now.Weekday()) + 6) % 7
	case Month:
		day = 1
	}
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}
