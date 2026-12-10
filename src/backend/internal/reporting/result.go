package reporting

import (
	"time"

	"mamancompta/internal/entries"
)

// effect donne le signe de chaque nature ; les natures absentes sont hors résultat.
var effect = map[entries.Kind]entries.Amount{
	entries.Sale: 1, entries.Purchase: -1, entries.BusinessExpense: -1,
}

// Summarize calcule le résultat des écritures actives, du début de la période jusqu'à now.
// Les dates sont en UTC, qui est l'heure d'Abidjan.
func Summarize(active []entries.Entry, period Period, now time.Time) Summary {
	summary := Summary{Period: period}
	from := startOf(period, now.UTC())
	for _, entry := range active {
		sign := effect[entry.Kind]
		if sign == 0 || entry.RecordedAt.Before(from) || entry.RecordedAt.After(now) {
			continue
		}
		summary.Net += sign * entry.Amount
		summary.HasData = true
	}
	return summary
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
