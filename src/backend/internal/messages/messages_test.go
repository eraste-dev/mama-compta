package messages

import (
	"strings"
	"testing"

	"mamancompta/internal/entries"
	"mamancompta/internal/reporting"
)

func TestMessages(t *testing.T) {
	cases := []struct{ got, want string }{
		{ReadBack(Reading{Kind: entries.Sale, Amount: 75_000}), "Vente de 75 000 francs"},
		{ConfirmCancel(entries.Purchase, 500), "annuler : Achat de 500"},
		{ClarifyAmount(75), "75 mille ou 75 francs ?"},
		{Result(reporting.Summary{Period: reporting.Day, Net: 25_000, HasData: true}), "environ 25 000 francs"},
		{Result(reporting.Summary{Period: reporting.Week, Net: -4_000, HasData: true}), "4 000 francs de plus"},
		{Result(reporting.Summary{Period: reporting.Day}), "rien noté aujourd'hui"},
		{Noted, "C'est noté"},
	}
	for _, c := range cases {
		if !strings.Contains(c.got, c.want) {
			t.Errorf("%q ne contient pas %q", c.got, c.want)
		}
	}
}

func TestNoDataGivesNoAmount(t *testing.T) {
	if got := Result(reporting.Summary{Period: reporting.Month}); strings.ContainsAny(got, "0123456789") {
		t.Fatalf("montant communiqué sans donnée : %q", got)
	}
}
