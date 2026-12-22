package reporting

import (
	"testing"
	"time"

	"mamancompta/internal/entries"
)

var now = time.Date(2026, 12, 10, 15, 0, 0, 0, time.UTC) // un jeudi

func at(kind entries.Kind, amount int64, day int) entries.Entry {
	e := entries.Entry{RecordedAt: time.Date(2026, 12, day, 9, 0, 0, 0, time.UTC)}
	e.Kind, e.Amount = kind, entries.Amount(amount)
	return e
}

func TestSummarizeSubtractsPurchasesAndBusinessExpenses(t *testing.T) {
	list := []entries.Entry{
		at(entries.Sale, 65_000, 10), at(entries.Purchase, 40_000, 10),
		at(entries.BusinessExpense, 1_000, 10), at(entries.PersonalExpense, 9_000, 10),
		at(entries.Savings, 5_000, 10), at(entries.Sale, 7_000, 7),
		at(entries.Sale, 3_000, 1), at(entries.Sale, 999, 11),
	}
	cases := map[Period]int64{Day: 24_000, Week: 31_000, Month: 34_000}
	for period, want := range cases {
		if got := Summarize(Books{Entries: list}, period, now); int64(got.Net) != want || !got.HasData {
			t.Errorf("période %v : %+v ; attendu %d", period, got, want)
		}
	}
}

func TestSummarizeWithoutBusinessEntriesHasNoData(t *testing.T) {
	list := []entries.Entry{at(entries.PersonalExpense, 9_000, 10), at(entries.Sale, 100, 9)}
	if got := Summarize(Books{Entries: list}, Day, now); got.HasData || got.Net != 0 {
		t.Fatalf("résultat : %+v", got)
	}
}
