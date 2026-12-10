package reporting

import (
	"testing"
	"time"

	"mamancompta/internal/entries"
)

// FR-012 : le mois précédent est ignoré.
func TestMonthlyBalanceIgnoresLastMonth(t *testing.T) {
	now := time.Date(2026, 12, 10, 8, 0, 0, 0, time.UTC)
	entry := func(kind entries.Kind, amount entries.Amount, at time.Time) entries.Entry {
		return entries.Entry{Draft: entries.Draft{Kind: kind, Amount: amount}, RecordedAt: at}
	}
	got := MonthlyBalance([]entries.Entry{
		entry(entries.Sale, 900, now.AddDate(0, -1, 0)),
		entry(entries.Sale, 1_000, now),
		entry(entries.PersonalExpense, 300, now),
	}, now)
	want := Balance{Sales: 1_000, Net: 1_000, Remaining: 700, HasData: true}
	if got != want {
		t.Fatalf("%+v ; voulu %+v", got, want)
	}
}
