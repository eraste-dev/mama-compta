package messages

import (
	"strings"
	"testing"
	"time"

	"mamancompta/internal/entries"
	"mamancompta/internal/reporting"
)

func mustContain(t *testing.T, got string, wants ...string) {
	t.Helper()
	for _, want := range wants {
		if !strings.Contains(got, want) {
			t.Errorf("%q ne contient pas %q", got, want)
		}
	}
}

// FR-034 : la relecture dit « à crédit » et, si on le sait, pour qui.
func TestReadBackSaysCreditAndWho(t *testing.T) {
	sale := ReadBack(Reading{Kind: entries.Sale, Amount: 45_000, Pending: true, Who: "Mariam"})
	mustContain(t, sale, "Vente à crédit de 45 000 francs", ", pour Mariam", "C'est bien ça ?")
	purchase := ReadBack(Reading{Kind: entries.Purchase, Amount: 40_000, Pending: true, Who: "votre fournisseur"})
	mustContain(t, purchase, "Achat à crédit de 40 000 francs", ", chez votre fournisseur")
	if cash := ReadBack(Reading{Kind: entries.Sale, Amount: 500}); strings.Contains(cash, "crédit") {
		t.Fatalf("une vente comptant ne parle pas de crédit : %q", cash)
	}
}

// FR-033 : la relecture dit le jour quand ce n'est pas aujourd'hui.
func TestReadBackSaysADifferentDay(t *testing.T) {
	got := ReadBack(Reading{Kind: entries.Sale, Amount: 500, When: "hier, mercredi 9 décembre"})
	mustContain(t, got, "Vente de 500 francs, hier, mercredi 9 décembre.")
}

func TestDayPhrase(t *testing.T) {
	today := time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)
	day := func(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 0, 0, 0, 0, time.UTC) }
	cases := []struct {
		day  time.Time
		want string
	}{
		{today, ""},
		{day(2026, 12, 9), "hier, mercredi 9 décembre"},
		{day(2026, 12, 8), "avant-hier, mardi 8 décembre"},
		{day(2026, 12, 7), "lundi 7 décembre"},
		{day(2025, 12, 25), "jeudi 25 décembre 2025"},
	}
	for _, c := range cases {
		if got := DayPhrase(c.day, today); got != c.want {
			t.Errorf("DayPhrase(%v) = %q ; attendu %q", c.day, got, c.want)
		}
	}
}

// FR-034 : après un crédit, on dit ce qui reste à encaisser ou à payer.
func TestNotedCredit(t *testing.T) {
	mustContain(t, NotedCredit(entries.Sale, 45_000), "C'est noté", "45 000 francs restent à encaisser")
	mustContain(t, NotedCredit(entries.Purchase, 40_000), "40 000 francs restent à payer")
}

// FR-034 : le résultat dit à part ce qui reste dû, sans jugement.
func TestResultSaysWhatIsOwed(t *testing.T) {
	got := Result(reporting.Summary{Period: reporting.Day, Net: 30_000, HasData: true, ToCollect: 45_000, ToPay: 40_000})
	mustContain(t, got, "environ 30 000 francs", "45 000 francs restent à encaisser", "40 000 francs restent à payer")
	if none := Result(reporting.Summary{Period: reporting.Day, HasData: true, Net: 1}); strings.Contains(none, "restent") {
		t.Fatalf("rien n'est dû : %q", none)
	}
}

func TestResultWithNothingNotedStillSaysWhatIsOwed(t *testing.T) {
	got := Result(reporting.Summary{Period: reporting.Day, ToCollect: 45_000})
	mustContain(t, got, "rien noté aujourd'hui", "45 000 francs restent à encaisser")
}

func TestBalanceSaysWhatIsOwed(t *testing.T) {
	got := Balance(reporting.Balance{Sales: 145_000, Net: 100_000, Remaining: 100_000, ToCollect: 30_000, HasData: true})
	mustContain(t, got, "30 000 francs restent à encaisser")
}

func TestCreditNotAllowedAndOnlyPast(t *testing.T) {
	mustContain(t, CreditNotAllowed, "ventes et les achats")
	mustContain(t, OnlyPast, "déjà passé")
}

// FR-033, D3 : une estimation est relue « environ », un total de journée aussi.
func TestEstimatedMessages(t *testing.T) {
	mustContain(t, ReadBack(Reading{Kind: entries.Sale, Amount: 20_000, Estimated: true}), "Vente d'environ 20 000 francs")
	mustContain(t, ReadBack(Reading{Kind: entries.Sale, Amount: 25_000, Estimated: true, DayTotal: true}),
		"Ventes de la journée, environ 25 000 francs. C'est bien ça ?")
	mustContain(t, ReadBack(Reading{Kind: entries.Purchase, Amount: 1, DayTotal: true}), "Achats de la journée")
	mustContain(t, NotedEstimated(25_000), "C'est noté, environ 25 000 francs")
	mustContain(t, AlreadyNoted(60_000, ""), "déjà noté 60 000 francs aujourd'hui")
	mustContain(t, AlreadyNoted(60_000, "hier, mercredi 9 décembre"), "hier, mercredi 9 décembre")
	mustContain(t, AddDifference(60_000, 5_000), "déjà noté 60 000", "environ 5 000 francs pour le reste")
	mustContain(t, AskShape, "seule vente ou le total de la journée")
	mustContain(t, AskNature, "marchandise", "commerce", "maison")
	mustContain(t, TotalNoCredit, "crédit")
}
