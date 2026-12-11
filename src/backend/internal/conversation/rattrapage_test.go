package conversation

import (
	"testing"

	"mamancompta/internal/entries"
)

// sold note deux ventes exactes confirmées d'aujourd'hui (60 000 en tout).
func (h *harness) sold() {
	h.t.Helper()
	for _, text := range []string{"j'ai vendu pour 30 000 de riz", "oui", "j'ai vendu pour 30 000 de poisson", "oui"} {
		h.say(text)
	}
}

// FR-033, D3 : un total de journée est relu « environ » et noté comme estimé.
func TestDayTotalIsReadBackAsApproximateThenRecorded(t *testing.T) {
	h := consented(t)
	h.expect("aujourd'hui j'ai vendu environ 25 000 en tout", "Ventes de la journée, environ 25 000 francs", "C'est bien ça")
	if len(h.journal()) != 0 {
		t.Fatal("écriture avant confirmation")
	}
	h.expect("oui", "C'est noté, environ 25 000 francs")
	got := h.journal()
	if len(got) != 1 || !got[0].Estimated || got[0].Kind != entries.Sale || got[0].Amount != 25_000 ||
		got[0].Label != totalLabel || !got[0].OccurredOn.Equal(dayAt(2026, 12, 10)) {
		t.Fatalf("journal : %+v", got)
	}
	h.expect("j'ai gagné combien aujourd'hui ?", "environ 25 000 francs")
}

func TestWaysOfGivingADayTotal(t *testing.T) {
	phrases := []string{
		"aujourd'hui j'ai vendu environ 25 000",
		"en tout j'ai vendu 25 000 aujourd'hui",
		"ma journée fait à peu près 25 000",
		"j'ai fait 25 000 de vente dans la journée",
	}
	for _, phrase := range phrases {
		h := consented(t)
		h.expect(phrase, "Ventes de la journée, environ 25 000 francs")
	}
}

// Une vente approximative n'est pas un total de journée.
func TestAnApproximateSingleSaleIsNotADayTotal(t *testing.T) {
	h := consented(t)
	h.expect("j'ai vendu environ 20 000 de poisson", "Vente d'environ 20 000 francs")
	h.expect("oui", "C'est noté, environ 20 000 francs")
	if got := h.journal(); len(got) != 1 || !got[0].Estimated || got[0].Label != "poisson" {
		t.Fatalf("journal : %+v", got)
	}
}

// FR-033 : « j'ai fait 25 000 » est ambigu, on demande.
func TestHavingMadeAnAmountAsksWhichShape(t *testing.T) {
	h := consented(t)
	h.expect("j'ai fait 25 000", "seule vente ou le total de la journée")
	if len(h.journal()) != 0 {
		t.Fatal("écriture avant réponse")
	}
	h.expect("le total", "Ventes de la journée, environ 25 000 francs")
}

func TestHavingMadeAnAmountCanBeASingleSale(t *testing.T) {
	h := consented(t)
	h.say("j'ai fait 25 000")
	h.expect("une seule vente", "Vente de 25 000 francs. C'est bien ça ?")
	h.say("oui")
	if got := h.journal(); len(got) != 1 || got[0].Estimated {
		t.Fatalf("journal : %+v", got)
	}
}

// FR-033, FR-004 : un total de dépenses demande la nature.
func TestAnExpenseTotalAsksTheNature(t *testing.T) {
	h := consented(t)
	h.expect("aujourd'hui j'ai dépensé environ 10 000 en tout", "marchandise", "commerce", "maison")
	h.expect("la marchandise", "Achats de la journée, environ 10 000 francs")
	h.say("oui")
	if got := h.journal(); len(got) != 1 || got[0].Kind != entries.Purchase || !got[0].Estimated {
		t.Fatalf("journal : %+v", got)
	}
}

func TestExpenseTotalNatureMustBeUnderstood(t *testing.T) {
	h := consented(t)
	h.say("aujourd'hui j'ai dépensé environ 10 000 en tout")
	h.expect("euh", "marchandise")
	h.expect("pour la maison", "Dépenses de la maison de la journée")
}

// FR-005 : un total ambigu demande l'échelle.
func TestAnAmbiguousTotalAsksTheScale(t *testing.T) {
	h := consented(t)
	h.expect("aujourd'hui j'ai vendu environ 25 en tout", "25 mille ou 25 francs ?")
	h.expect("mille", "Ventes de la journée, environ 25 000 francs")
}

func TestARefusedTotalIsNotRecorded(t *testing.T) {
	h := consented(t)
	h.say("aujourd'hui j'ai vendu environ 25 000 en tout")
	h.expect("non", "rien noté")
	if len(h.journal()) != 0 {
		t.Fatalf("journal : %+v", h.journal())
	}
}

// FR-033, D3 : un total plus grand que ce qui est noté n'ajoute que la différence.
func TestABiggerTotalAddsOnlyTheDifference(t *testing.T) {
	h := consented(t)
	h.sold()
	h.expect("aujourd'hui j'ai vendu 65 000 en tout", "déjà noté 60 000 francs", "environ 5 000 francs")
	if len(h.journal()) != 2 {
		t.Fatal("écriture avant confirmation")
	}
	h.expect("oui", "C'est noté, environ 5 000 francs")
	got := h.journal()
	if len(got) != 3 || got[2].Amount != 5_000 || !got[2].Estimated {
		t.Fatalf("journal : %+v", got)
	}
	h.expect("j'ai gagné combien aujourd'hui ?", "environ 65 000 francs")
}

// FR-033 : un total inférieur ou égal n'ajoute rien.
func TestASmallerOrEqualTotalAddsNothing(t *testing.T) {
	for _, text := range []string{"aujourd'hui j'ai vendu 50 000 en tout", "aujourd'hui j'ai vendu 60 000 en tout"} {
		h := consented(t)
		h.sold()
		h.expect(text, "déjà noté 60 000 francs aujourd'hui")
		h.say("oui")
		if len(h.journal()) != 2 {
			t.Fatalf("%q : journal %+v", text, h.journal())
		}
	}
}

// La différence est calculée : une correction de montant ne la déforme pas.
func TestTheDifferenceCannotBeCorrectedByAnAmount(t *testing.T) {
	h := consented(t)
	h.sold()
	h.say("aujourd'hui j'ai vendu 65 000 en tout")
	h.expect("non, c'est 70 000", "répéter")
	h.say("oui")
	if got := h.journal(); len(got) != 3 || got[2].Amount != 5_000 {
		t.Fatalf("journal : %+v", got)
	}
}

// Le double compte se vérifie aussi après une question sur l'échelle.
func TestTheDoubleCountCheckAlsoFollowsAScaleQuestion(t *testing.T) {
	h := consented(t)
	h.sold()
	h.say("aujourd'hui j'ai vendu 65 en tout")
	h.expect("mille", "déjà noté 60 000 francs", "environ 5 000 francs")
}

// FR-033, D2 : un total pour hier est daté d'hier et ne compte pas pour aujourd'hui.
func TestAYesterdayTotalIsDatedYesterday(t *testing.T) {
	h := consented(t)
	h.expect("hier j'ai vendu environ 40 000 en tout", "Ventes de la journée, environ 40 000 francs", "hier, mercredi 9 décembre")
	h.say("oui")
	if got := h.journal(); len(got) != 1 || !got[0].OccurredOn.Equal(dayAt(2026, 12, 9)) {
		t.Fatalf("journal : %+v", got)
	}
	h.expect("j'ai gagné combien aujourd'hui ?", "rien noté")
}

// Hier : ce qui est noté pour aujourd'hui ne compte pas dans le total d'hier.
func TestOnlyTheSameDayCountsAsAlreadyNoted(t *testing.T) {
	h := consented(t)
	h.sold() // aujourd'hui
	h.expect("hier j'ai vendu 40 000 en tout", "Ventes de la journée, environ 40 000 francs")
}

// FR-034 : on ne dit pas un total à crédit, et on ne l'ignore pas.
func TestADayTotalOnCreditIsRefusedNotIgnored(t *testing.T) {
	h := consented(t)
	h.expect("j'ai vendu 25 000 à crédit en tout", "chaque crédit à part")
	h.say("oui")
	if len(h.journal()) != 0 {
		t.Fatalf("journal : %+v", h.journal())
	}
}

// FR-033 : remplacer une estimation par le montant exact se fait par annulation puis nouvelle écriture.
func TestAnEstimateCanBeReplacedByTheExactAmount(t *testing.T) {
	h := consented(t)
	h.say("aujourd'hui j'ai vendu environ 25 000 en tout")
	h.say("oui")
	h.say("annulez la dernière")
	h.say("oui")
	h.say("j'ai vendu pour 27 000 de riz")
	h.say("oui")
	if got := h.journal(); len(got) != 1 || got[0].Amount != 27_000 || got[0].Estimated {
		t.Fatalf("journal : %+v", got)
	}
}
