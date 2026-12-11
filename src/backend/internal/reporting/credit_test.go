package reporting

import (
	"testing"
	"time"

	"mamancompta/internal/entries"
)

func creditEntry(id string, kind entries.Kind, amount int64, day int) entries.Entry {
	e := at(kind, amount, day)
	e.ID, e.Payment = id, entries.Pending
	return e
}

func paidOn(entryID string, amount int64, day int) entries.Settlement {
	return entries.Settlement{
		ID: "s-" + entryID, EntryID: entryID, Amount: entries.Amount(amount),
		OccurredOn: time.Date(2026, 12, day, 0, 0, 0, 0, time.UTC),
	}
}

// FR-034, D1 : une vente à crédit n'entre pas dans le gain, mais n'est pas « rien noté ».
func TestSummarizeLeavesAnUnpaidCreditOutOfTheGain(t *testing.T) {
	books := Books{Entries: []entries.Entry{
		at(entries.Sale, 50_000, 10), at(entries.Purchase, 20_000, 10), creditEntry("c1", entries.Sale, 45_000, 10),
	}}
	got := Summarize(books, Day, now)
	if got.Net != 30_000 || !got.HasData || got.ToCollect != 45_000 || got.ToPay != 0 {
		t.Fatalf("résultat : %+v", got)
	}
}

func TestSummarizeWithOnlyAnUnpaidCreditHasDataButNoGain(t *testing.T) {
	books := Books{Entries: []entries.Entry{creditEntry("c1", entries.Sale, 45_000, 10)}}
	got := Summarize(books, Day, now)
	if got.Net != 0 || !got.HasData || got.ToCollect != 45_000 {
		t.Fatalf("crédit seul : %+v", got)
	}
}

// FR-034, D1 : le règlement compte à sa propre date, pas à celle de la vente.
func TestSummarizeCountsASettlementOnItsOwnDay(t *testing.T) {
	books := Books{
		Entries:     []entries.Entry{creditEntry("c1", entries.Sale, 45_000, 3)},
		Settlements: []entries.Settlement{paidOn("c1", 15_000, 10)},
	}
	today, lastWeek := Summarize(books, Day, now), Summarize(books, Week, now.AddDate(0, 0, -5))
	if today.Net != 15_000 || today.ToCollect != 30_000 {
		t.Fatalf("aujourd'hui : %+v", today)
	}
	if lastWeek.Net != 0 {
		t.Fatalf("la semaine du 3 ne doit rien compter : %+v", lastWeek)
	}
}

func TestSummarizeSettledCreditHasNothingLeftToCollect(t *testing.T) {
	books := Books{
		Entries:     []entries.Entry{creditEntry("c1", entries.Sale, 45_000, 3)},
		Settlements: []entries.Settlement{paidOn("c1", 45_000, 10)},
	}
	if got := Summarize(books, Month, now); got.Net != 45_000 || got.ToCollect != 0 {
		t.Fatalf("crédit soldé : %+v", got)
	}
}

// FR-034 : un achat à crédit est une somme à payer, comptée comme dépense au paiement.
func TestSummarizeTreatsAPurchaseOnCreditAsToPay(t *testing.T) {
	books := Books{
		Entries:     []entries.Entry{at(entries.Sale, 50_000, 10), creditEntry("c1", entries.Purchase, 40_000, 10)},
		Settlements: []entries.Settlement{paidOn("c1", 10_000, 10)},
	}
	got := Summarize(books, Day, now)
	if got.Net != 40_000 || got.ToPay != 30_000 || got.ToCollect != 0 {
		t.Fatalf("achat à crédit : %+v", got)
	}
}

// Ce qui reste dû se compte à vie, pas seulement sur la période demandée.
func TestSummarizeCountsWhatIsOwedWhateverThePeriod(t *testing.T) {
	books := Books{Entries: []entries.Entry{creditEntry("c1", entries.Sale, 45_000, 1)}}
	if got := Summarize(books, Day, now); got.ToCollect != 45_000 {
		t.Fatalf("reste à encaisser : %+v", got)
	}
}

// FR-033, D2 : une écriture enregistrée aujourd'hui pour hier compte pour hier.
func TestSummarizeUsesTheDayOfTheOperation(t *testing.T) {
	entry := at(entries.Sale, 40_000, 10)
	entry.OccurredOn = time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC)
	books := Books{Entries: []entries.Entry{entry}}
	if got := Summarize(books, Day, now); got.HasData || got.Net != 0 {
		t.Fatalf("aujourd'hui : %+v", got)
	}
	if got := Summarize(books, Day, now.AddDate(0, 0, -1)); got.Net != 40_000 {
		t.Fatalf("hier : %+v", got)
	}
}

// FR-033, D3 : une estimation compte comme une écriture exacte.
func TestSummarizeCountsEstimates(t *testing.T) {
	entry := at(entries.Sale, 25_000, 10)
	entry.Estimated = true
	if got := Summarize(Books{Entries: []entries.Entry{entry}}, Day, now); got.Net != 25_000 {
		t.Fatalf("estimation : %+v", got)
	}
}
