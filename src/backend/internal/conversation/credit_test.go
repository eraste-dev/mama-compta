package conversation

import (
	"testing"
	"time"

	"mamancompta/internal/entries"
	"mamancompta/internal/understanding"
)

// FR-034, FR-006, FR-007 : une vente à crédit est relue comme telle et n'est notée qu'après le « oui ».
func TestCreditSaleIsReadBackThenRecordedAsPending(t *testing.T) {
	h := consented(t)
	h.expect("j'ai vendu 3 sacs de riz à 75 000 à crédit à Awa", "Vente à crédit de 75 000 francs", "C'est bien ça")
	if len(h.journal()) != 0 {
		t.Fatal("écriture avant confirmation")
	}
	h.expect("oui", "C'est noté", "75 000 francs restent à encaisser")
	got := h.journal()
	if len(got) != 1 || got[0].Payment != entries.Pending || got[0].Kind != entries.Sale || got[0].Amount != 75_000 {
		t.Fatalf("journal : %+v", got)
	}
}

// FR-034 : les façons courantes de dire « à crédit » ne sont jamais ignorées (écart E1).
func TestCommonWaysOfSayingCreditAreAllUnderstood(t *testing.T) {
	phrases := []string{
		"j'ai vendu 20 000 à crédit",
		"j'ai vendu 20 000, elle me paiera demain",
		"j'ai vendu 20 000, il paie plus tard",
		"j'ai donné pour 20 000 de marchandise, c'est une dette",
	}
	for _, phrase := range phrases {
		h := consented(t)
		h.say(phrase)
		h.expect("personne", "Vente à crédit de 20 000 francs")
	}
}

func TestAPurchaseOnCreditIsAmountToPay(t *testing.T) {
	h := consented(t)
	h.expect("j'ai pris 40 000 de riz à crédit chez mon fournisseur",
		"Achat à crédit de 40 000 francs", ", chez votre fournisseur")
	h.expect("oui", "40 000 francs restent à payer")
	got := h.journal()
	if len(got) != 1 || got[0].Kind != entries.Purchase || got[0].Payment != entries.Pending ||
		got[0].Counterparty != "votre fournisseur" {
		t.Fatalf("journal : %+v", got)
	}
}

// FR-034 : le nom dit est relu et gardé tel que dit, majuscule comprise.
func TestTheNameSaidIsReadBackAndKept(t *testing.T) {
	h := consented(t)
	h.expect("j'ai vendu 3 sacs de riz à crédit à Mariam, 45 000", "Vente à crédit de 45 000 francs", ", pour Mariam")
	h.say("oui")
	if got := h.journal(); len(got) != 1 || got[0].Counterparty != "Mariam" {
		t.Fatalf("journal : %+v", got)
	}
}

func TestACashSaleNeverMentionsCredit(t *testing.T) {
	h := consented(t)
	reply := h.say("j'ai vendu 3 sacs de riz à 75 000")
	if want := "Vente de 75 000 francs. C'est bien ça ?"; reply != want {
		t.Fatalf("%q ; attendu %q", reply, want)
	}
	h.say("oui")
	if got := h.journal(); got[0].Payment != entries.Paid || got[0].Counterparty != "" {
		t.Fatalf("journal : %+v", got)
	}
}

// FR-034 : on ne dit pas « à crédit » pour une dépense, et on ne l'ignore pas non plus.
func TestCreditOnAnExpenseIsRefusedNotIgnored(t *testing.T) {
	h := consented(t)
	h.expect("j'ai dépensé 5000 à crédit pour la maison", "ventes et les achats")
	h.say("oui")
	if len(h.journal()) != 0 {
		t.Fatalf("journal : %+v", h.journal())
	}
}

// FR-008 : corriger le montant garde le crédit.
func TestCorrectingTheAmountKeepsTheCredit(t *testing.T) {
	h := consented(t)
	h.say("j'ai vendu 3 sacs de riz à 75 000 à crédit à Awa")
	h.expect("non, c'est 57 000", "Vente à crédit de 57 000 francs")
	h.expect("oui", "57 000 francs restent à encaisser")
}

// FR-034, FR-011 : le gain ne compte pas le crédit, mais le dit à part.
func TestResultLeavesCreditOutAndSaysWhatIsOwed(t *testing.T) {
	h := consented(t)
	for _, text := range []string{
		"j'ai vendu pour 50 000 de riz", "oui", "j'ai vendu pour 45 000 de poisson à crédit à Awa", "oui",
	} {
		h.say(text)
	}
	h.expect("j'ai gagné combien aujourd'hui ?", "environ 50 000 francs", "45 000 francs restent à encaisser")
	h.expect("faites-moi le bilan", "45 000 francs restent à encaisser")
}

// FR-034 : un crédit seul n'est pas « rien noté ».
func TestACreditAloneIsNotNothing(t *testing.T) {
	h := consented(t)
	h.say("j'ai vendu pour 45 000 de poisson à crédit à Awa")
	h.say("oui")
	reply := h.say("j'ai gagné combien aujourd'hui ?")
	if want := "45 000 francs restent à encaisser"; !contains(reply, want) || contains(reply, "rien noté") {
		t.Fatalf("%q", reply)
	}
}

// Vendre du « crédit » de téléphone est une vente comptant : le mot seul ne dit pas un paiement différé.
func TestPhoneCreditSoldForCashIsNotACredit(t *testing.T) {
	h := consented(t)
	reply := h.say("j'ai vendu du crédit de téléphone à 5 000")
	if contains(reply, "à crédit") || !contains(reply, "Vente de 5 000 francs") {
		t.Fatalf("%q", reply)
	}
}

// FR-034 : « j'ai donné … c'est une dette » est lu comme une dépense par le modèle ; le code recoupe et
// relit une vente à crédit.
func TestAGivenCreditReadAsAnExpenseByTheModelBecomesACreditSale(t *testing.T) {
	h := interpreted(t, &fakeInterpreter{result: fiche(understanding.BusinessExpense, "25000F")})
	h.expect("J'ai donné pour 25000F de riz, c'est une dette", "vendu à crédit")
}

// FR-033 : « yèr », écrit comme on le dit, veut dire hier.
func TestYerMeansYesterday(t *testing.T) {
	today := time.Date(2026, 12, 18, 0, 0, 0, 0, time.UTC)
	for _, word := range []string{"yèr", "yer"} {
		day, future := spokenDay("jé vandu "+word+" banane", today)
		if future || !day.Equal(today.AddDate(0, 0, -1)) {
			t.Errorf("%q : %v %v", word, day, future)
		}
	}
}
