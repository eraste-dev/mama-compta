package reporting

import (
	"testing"
	"time"

	"mamancompta/internal/entries"
)

func has(list []Observation, rule Rule) (Observation, bool) {
	for _, o := range list {
		if o.Rule == rule {
			return o, true
		}
	}
	return Observation{}, false
}

func TestObserveSaysAProductSoldAtALoss(t *testing.T) {
	books := monthBooks()
	got, ok := has(Observe(books, BuildReport(books, Month, reportNow), reportNow), SoldAtLoss)
	if !ok || got.Label != "poisson" {
		t.Fatalf("observations : %+v", got)
	}
}

func TestObserveRemindsALongPendingCredit(t *testing.T) {
	books := monthBooks()
	credit := line(entries.Sale, "riz", 15_000, 1)
	credit.Payment, credit.Counterparty = entries.Pending, "cliente fictive"
	credit.RecordedAt = reportNow.AddDate(0, 0, -20)
	books.Entries = append(books.Entries, credit)
	got, ok := has(Observe(books, BuildReport(books, Month, reportNow), reportNow), LateCredit)
	if !ok || got.Amount != 15_000 {
		t.Fatalf("observations : %+v", got)
	}
}

func TestAShortCreditIsNotReminded(t *testing.T) {
	books := monthBooks()
	credit := line(entries.Sale, "riz", 15_000, 18)
	credit.Payment = entries.Pending
	books.Entries = append(books.Entries, credit)
	if _, ok := has(Observe(books, BuildReport(books, Month, reportNow), reportNow), LateCredit); ok {
		t.Fatal("un crédit récent ne se rappelle pas")
	}
}

func TestObserveSaysTheBestProduct(t *testing.T) {
	books := monthBooks()
	got, ok := has(Observe(books, BuildReport(books, Month, reportNow), reportNow), BestProduct)
	if !ok || got.Label != "riz" || got.Amount != 40_000 {
		t.Fatalf("observation : %+v", got)
	}
}

func TestObserveSaysRisingExpenses(t *testing.T) {
	books := monthBooks()
	old := line(entries.BusinessExpense, "transport", 2_000, 1)
	old.OccurredOn = time.Date(2026, 11, 10, 0, 0, 0, 0, time.UTC)
	books.Entries = append(books.Entries, old)
	if _, ok := has(Observe(books, BuildReport(books, Month, reportNow), reportNow), RisingExpenses); !ok {
		t.Fatal("dépenses passées de 2 000 à 5 000 : à dire")
	}
}

func TestObserveKeepsThreeAtMostMostUsefulFirst(t *testing.T) {
	books := monthBooks()
	credit := line(entries.Sale, "riz", 15_000, 1)
	credit.Payment, credit.RecordedAt = entries.Pending, reportNow.AddDate(0, 0, -20)
	old := line(entries.BusinessExpense, "transport", 2_000, 1)
	old.OccurredOn = time.Date(2026, 11, 10, 0, 0, 0, 0, time.UTC)
	books.Entries = append(books.Entries, credit, old)
	got := Observe(books, BuildReport(books, Month, reportNow), reportNow)
	if len(got) != 3 || got[0].Rule != SoldAtLoss || got[1].Rule != LateCredit || got[2].Rule != RisingExpenses {
		t.Fatalf("observations : %+v", got)
	}
}

func TestObserveSaysNothingWithoutData(t *testing.T) {
	if got := Observe(Books{}, BuildReport(Books{}, Month, reportNow), reportNow); len(got) != 0 {
		t.Fatalf("observations : %+v", got)
	}
}
