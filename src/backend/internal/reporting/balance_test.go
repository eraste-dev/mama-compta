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
	got := MonthlyBalance(Books{Entries: []entries.Entry{
		entry(entries.Sale, 900, now.AddDate(0, -1, 0)),
		entry(entries.Sale, 1_000, now),
		entry(entries.PersonalExpense, 300, now),
	}}, now)
	want := Balance{Sales: 1_000, Net: 1_000, Remaining: 700, HasData: true}
	if got != want {
		t.Fatalf("%+v ; voulu %+v", got, want)
	}
}

// FR-012, FR-034 : les ventes dites comptent aussi à crédit, mais le gain seulement ce qui est encaissé.
func TestMonthlyBalanceSeparatesSalesFromCollectedGain(t *testing.T) {
	books := Books{
		Entries:     []entries.Entry{at(entries.Sale, 100_000, 10), creditEntry("c1", entries.Sale, 45_000, 10)},
		Settlements: []entries.Settlement{paidOn("c1", 15_000, 10)},
	}
	got := MonthlyBalance(books, now)
	want := Balance{Sales: 145_000, Net: 115_000, Remaining: 115_000, ToCollect: 30_000, HasData: true}
	if got != want {
		t.Fatalf("%+v ; voulu %+v", got, want)
	}
}
