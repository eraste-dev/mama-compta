package export

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"mamancompta/internal/entries"
	"mamancompta/internal/reporting"
)

var now = time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)

func entry(kind entries.Kind, label string, amount int64, day int) entries.Entry {
	e := entries.Entry{ID: "SECRET-ID-" + label, RecordedAt: time.Date(2026, 12, day, 9, 0, 0, 0, time.UTC)}
	e.MerchantID, e.Kind, e.Label, e.Amount = "MERCHANT-SECRET", kind, label, entries.Amount(amount)
	return e
}

func export(t *testing.T, books reporting.Books) string {
	t.Helper()
	var out bytes.Buffer
	if err := WriteCSV(&out, books, reporting.Month, now); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

func TestCSVHasOneLineByEntryWithIntegerAmounts(t *testing.T) {
	credit := entry(entries.Sale, "riz", 15_000, 3)
	credit.Payment, credit.Counterparty = entries.Pending, "cliente fictive"
	got := export(t, reporting.Books{Entries: []entries.Entry{entry(entries.Sale, "riz", 75_000, 2), credit}})
	lines := strings.Split(strings.TrimSpace(got), "\n")
	if len(lines) != 3 {
		t.Fatalf("lignes : %q", got)
	}
	if !strings.Contains(lines[0], "montant") || !strings.Contains(lines[1], "2026-12-02;vente;riz;75000;;réglée") ||
		!strings.Contains(lines[2], ";15000;cliente fictive;à régler") {
		t.Fatalf("csv : %q", got)
	}
}

func TestCSVNeverContainsInternalReferences(t *testing.T) {
	got := export(t, reporting.Books{Entries: []entries.Entry{entry(entries.Sale, "riz", 1_000, 2)}})
	if strings.Contains(got, "SECRET") {
		t.Fatalf("référence interne dans l'export : %q", got)
	}
}

func TestCSVNeutralisesFormulas(t *testing.T) {
	got := export(t, reporting.Books{Entries: []entries.Entry{entry(entries.Sale, "=HYPERLINK(\"x\")", 1_000, 2)}})
	if strings.Contains(got, ";=") || !strings.Contains(got, "'=") {
		t.Fatalf("formule non neutralisée : %q", got)
	}
}

func TestCSVOnlyHoldsThePeriodAndTheBusinessKinds(t *testing.T) {
	old := entry(entries.Sale, "vieux", 1_000, 2)
	old.OccurredOn = time.Date(2026, 11, 2, 0, 0, 0, 0, time.UTC)
	got := export(t, reporting.Books{Entries: []entries.Entry{old, entry(entries.PersonalExpense, "école", 500, 3)}})
	if strings.Contains(got, "vieux") || !strings.Contains(got, "école") {
		t.Fatalf("csv : %q", got)
	}
}
