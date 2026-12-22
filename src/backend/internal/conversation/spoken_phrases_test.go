package conversation

import (
	"strings"
	"testing"
)

// Phrases du test vocal (docs/assets/speach.txt) : chacune doit être comprise par les règles,
// sans modèle (FR-003, FR-004, FR-034). Régression du banc du 18/12.

// Une dépense dite sans verbe de paiement (« m'a pris ») reste une dépense du commerce.
func TestAnExpenseSaidWithoutPayVerbIsUnderstood(t *testing.T) {
	for _, phrase := range []string{
		"Le transport m'a pris sept cents francs",
		"le taxi m'a coûté 1500 francs",
	} {
		h := consented(t)
		reply := h.say(phrase)
		if !strings.Contains(reply, "Dépense du commerce") {
			t.Errorf("%q → %q", phrase, reply)
		}
	}
}

// Quelqu'un qui « m'a pris » de la marchandise est une vente, pas une dépense.
func TestSomeoneTakingGoodsIsStillASale(t *testing.T) {
	h := consented(t)
	if reply := h.say("la cliente m'a pris trois sacs de riz pour 20000 francs"); strings.Contains(reply, "Dépense") {
		t.Fatalf("lu comme une dépense : %q", reply)
	}
}

// « pour vingt mille francs » est un montant, jamais le nom du client.
func TestAnAmountIsNeverTakenForTheCustomerName(t *testing.T) {
	h := consented(t)
	h.expect("J'ai vendu à crédit pour vingt mille francs", "À qui avez-vous vendu à crédit")
	reply := h.say("personne")
	if strings.Contains(reply, "pour vingt") || !strings.Contains(reply, "20 000") {
		t.Fatalf("→ %q", reply)
	}
}

// « Il me doit encore 3 000 » note une vente à crédit, relue avant toute écriture.
func TestAnIOUSaidInPresentTenseIsACreditSale(t *testing.T) {
	h := consented(t)
	h.expect("Il me doit encore trois mille francs", "À qui avez-vous vendu à crédit")
	reply := h.say("personne")
	if !strings.Contains(reply, "Vente à crédit de 3 000 francs") {
		t.Fatalf("→ %q", reply)
	}
	if len(h.journal()) != 0 {
		t.Fatal("écriture avant confirmation")
	}
}

// « Combien on me doit ? » donne le reste à encaisser, sans rien écrire.
func TestHowMuchIsOwedToMeIsAnswered(t *testing.T) {
	h := consented(t)
	h.say("j'ai vendu 20 000 à crédit à Mariam")
	h.say("oui")
	for _, phrase := range []string{"Combien on me doit ?", "qui me doit de l'argent"} {
		reply := h.say(phrase)
		if !strings.Contains(reply, "20 000 francs restent à encaisser") {
			t.Errorf("%q → %q", phrase, reply)
		}
	}
}

func TestNothingOwedIsSaidPlainly(t *testing.T) {
	h := consented(t)
	reply := h.say("Combien on me doit ?")
	if !strings.Contains(reply, "Personne ne vous doit rien") {
		t.Fatalf("→ %q", reply)
	}
}

// « Le bilan de la semaine » répond sur la semaine, pas sur le mois.
func TestAWeeklyBalanceIsNotAnsweredWithTheMonth(t *testing.T) {
	h := consented(t)
	reply := h.say("Faites-moi le bilan de la semaine")
	if strings.Contains(reply, "ce mois") || !strings.Contains(reply, "semaine") {
		t.Fatalf("→ %q", reply)
	}
}

// Le règlement d'une dette dite comme « la cliente m'a payé … de sa dette » règle le crédit ouvert.
func TestAPaymentOfADebtSettlesTheOpenCredit(t *testing.T) {
	h := consented(t)
	h.say("j'ai vendu 20 000 à crédit à Mariam")
	h.say("oui")
	reply := h.say("La cliente m'a payé dix mille francs de sa dette")
	if !strings.Contains(reply, "10 000") || strings.Contains(reply, "comptant") {
		t.Fatalf("→ %q", reply)
	}
}
