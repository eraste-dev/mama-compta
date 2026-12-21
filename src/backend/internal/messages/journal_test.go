package messages

import (
	"strings"
	"testing"

	"mamancompta/internal/entries"
)

func TestLastEntriesWithNothingSaysSo(t *testing.T) {
	if got := LastEntries(nil); !strings.Contains(got, "rien noté") {
		t.Fatalf("réponse : %q", got)
	}
}

func TestLastEntriesListsKindAmountAndCredit(t *testing.T) {
	sale := entries.Entry{Draft: entries.Draft{Kind: entries.Sale, Amount: 5_000, Payment: entries.Pending}}
	purchase := entries.Entry{Draft: entries.Draft{Kind: entries.Purchase, Amount: 2_000}}
	got := LastEntries([]entries.Entry{sale, purchase})
	for _, want := range []string{"vente de 5 000 francs, à crédit", "achat de 2 000 francs"} {
		if !strings.Contains(got, want) {
			t.Errorf("%q absent de %q", want, got)
		}
	}
}
