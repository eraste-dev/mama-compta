package reporting

import (
	"testing"

	"mamancompta/internal/entries"
)

// FR-032 : ventes, dépenses (achats et dépenses pro) et reste du jour.
func TestEveningSumsTheDay(t *testing.T) {
	books := Books{Entries: []entries.Entry{
		at(entries.Sale, 65_000, 10), at(entries.Purchase, 40_000, 10), at(entries.BusinessExpense, 5_000, 10),
		at(entries.Sale, 99_000, 9), // la veille : hors bilan
	}}
	got := Evening(books, now)
	if got.Sales != 65_000 || got.Expenses != 45_000 || got.Net != 20_000 || !got.HasData || got.Estimated {
		t.Fatalf("bilan : %+v", got)
	}
}

// FR-032, NFR-015 : rien noté aujourd'hui, aucun montant.
func TestEveningWithNothingTodayHasNoData(t *testing.T) {
	got := Evening(Books{Entries: []entries.Entry{at(entries.Sale, 50_000, 9)}}, now)
	if got.HasData {
		t.Fatalf("bilan : %+v", got)
	}
}

// FR-032, FR-033 : une estimation rend le bilan approximatif.
func TestEveningIsEstimatedWhenAnEntryIs(t *testing.T) {
	est := at(entries.Sale, 25_000, 10)
	est.Estimated = true
	if got := Evening(Books{Entries: []entries.Entry{est}}, now); !got.Estimated || got.Sales != 25_000 {
		t.Fatalf("bilan : %+v", got)
	}
}

// FR-032, FR-034 : le crédit n'entre pas dans le reste, il est dit comme reste à encaisser.
func TestEveningLeavesCreditOutOfTheNet(t *testing.T) {
	books := Books{Entries: []entries.Entry{at(entries.Sale, 40_000, 10), creditEntry("c1", entries.Sale, 15_000, 10)}}
	got := Evening(books, now)
	if got.Sales != 40_000 || got.Net != 40_000 || got.ToCollect != 15_000 {
		t.Fatalf("bilan : %+v", got)
	}
}

// Un règlement encaissé aujourd'hui compte aujourd'hui, même si la vente est plus ancienne.
func TestEveningCountsASettlementCollectedToday(t *testing.T) {
	books := Books{
		Entries:     []entries.Entry{creditEntry("c1", entries.Sale, 45_000, 8)},
		Settlements: []entries.Settlement{paidOn("c1", 15_000, 10)},
	}
	got := Evening(books, now)
	if got.Sales != 15_000 || got.ToCollect != 30_000 || !got.HasData {
		t.Fatalf("bilan : %+v", got)
	}
}

// FR-014, D7 : la dépense personnelle est dite à part, hors du reste.
func TestEveningKeepsPersonalExpensesApart(t *testing.T) {
	books := Books{Entries: []entries.Entry{at(entries.Sale, 50_000, 10), at(entries.PersonalExpense, 45_000, 10)}}
	got := Evening(books, now)
	if got.Net != 50_000 || got.Personal != 45_000 || got.Expenses != 0 {
		t.Fatalf("bilan : %+v", got)
	}
}
