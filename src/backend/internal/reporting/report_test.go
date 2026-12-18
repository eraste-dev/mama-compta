package reporting

import (
	"testing"
	"time"

	"mamancompta/internal/entries"
)

var reportNow = time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)

func line(kind entries.Kind, label string, amount int64, day int) entries.Entry {
	e := entries.Entry{ID: label + string(rune('a'+day)), RecordedAt: time.Date(2026, 12, day, 9, 0, 0, 0, time.UTC)}
	e.Kind, e.Label, e.Amount = kind, label, entries.Amount(amount)
	return e
}

// monthBooks reprend le journal fictif de la spec rapport_export.feature.
func monthBooks() Books {
	return Books{Entries: []entries.Entry{
		line(entries.Sale, "riz", 75_000, 2), line(entries.Sale, "riz", 25_000, 3), line(entries.Purchase, "riz", 60_000, 1),
		line(entries.Sale, "poisson", 20_000, 4), line(entries.Purchase, "poisson", 24_000, 4),
		line(entries.BusinessExpense, "transport", 5_000, 5),
	}}
}

func productOf(r Report, label string) ProductLine {
	for _, p := range r.Products {
		if p.Label == label {
			return p
		}
	}
	return ProductLine{}
}

func TestReportGivesTheFiguresComputedByTheCode(t *testing.T) {
	r := BuildReport(monthBooks(), Month, reportNow)
	if r.Sales != 120_000 || r.Purchases != 84_000 || r.Expenses != 5_000 || r.Result != 31_000 || !r.HasData {
		t.Fatalf("rapport : %+v", r)
	}
}

func TestReportShowsTheMarginPerProduct(t *testing.T) {
	r := BuildReport(monthBooks(), Month, reportNow)
	rice, fish := productOf(r, "riz"), productOf(r, "poisson")
	if rice.Sales != 100_000 || rice.Purchases != 60_000 || rice.Margin != 40_000 || !rice.MarginKnown {
		t.Errorf("riz : %+v", rice)
	}
	if fish.Sales != 20_000 || fish.Purchases != 24_000 || fish.Margin != -4_000 || !fish.MarginKnown {
		t.Errorf("poisson : %+v", fish)
	}
}

func TestAProductWithoutPurchaseHasNoMargin(t *testing.T) {
	books := Books{Entries: []entries.Entry{line(entries.Sale, "piment", 3_000, 6)}}
	p := productOf(BuildReport(books, Month, reportNow), "piment")
	if p.Sales != 3_000 || p.MarginKnown || p.Margin != 0 {
		t.Fatalf("piment : %+v", p)
	}
}

func TestProductsAreSortedByMarginThenName(t *testing.T) {
	r := BuildReport(monthBooks(), Month, reportNow)
	if r.Products[0].Label != "riz" || r.Products[1].Label != "poisson" {
		t.Fatalf("ordre : %+v", r.Products)
	}
}

func TestLabelsAreGroupedWhateverTheCase(t *testing.T) {
	books := Books{Entries: []entries.Entry{line(entries.Sale, "Riz ", 1_000, 2), line(entries.Sale, "riz", 2_000, 3)}}
	r := BuildReport(books, Month, reportNow)
	if len(r.Products) != 1 || r.Products[0].Sales != 3_000 {
		t.Fatalf("produits : %+v", r.Products)
	}
}

func TestAnEmptyJournalHasNoData(t *testing.T) {
	r := BuildReport(Books{}, Month, reportNow)
	if r.HasData || r.Result != 0 || len(r.Products) != 0 {
		t.Fatalf("rapport : %+v", r)
	}
}

func TestOnlyThePeriodIsCounted(t *testing.T) {
	books := Books{Entries: []entries.Entry{line(entries.Sale, "riz", 9_000, 2)}}
	books.Entries[0].OccurredOn = time.Date(2026, 11, 28, 0, 0, 0, 0, time.UTC)
	if r := BuildReport(books, Month, reportNow); r.HasData {
		t.Fatalf("rapport : %+v", r)
	}
}

func TestPersonalEntriesStayOutOfTheReport(t *testing.T) {
	books := Books{Entries: []entries.Entry{line(entries.PersonalExpense, "école", 9_000, 2), line(entries.Savings, "épargne", 1_000, 2)}}
	if r := BuildReport(books, Month, reportNow); r.HasData {
		t.Fatalf("rapport : %+v", r)
	}
}
