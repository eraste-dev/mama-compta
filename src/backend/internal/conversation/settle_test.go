package conversation

import (
	"context"
	"testing"

	"mamancompta/internal/entries"
	"mamancompta/internal/money"
)

// owing ouvre un crédit de vente, confirmé, pour les tests de règlement.
func (h *harness) owing(who string, amount string) {
	h.t.Helper()
	h.say("j'ai vendu du riz à crédit à " + who + ", " + amount)
	h.expect("oui", "C'est noté")
}

func (h *harness) books() (entries.Entry, []entries.Settlement) {
	h.t.Helper()
	list := h.journal()
	settled, err := h.engine.journal.Settlements(context.Background(), "m1")
	if err != nil {
		h.t.Fatal(err)
	}
	return list[0], settled
}

func (h *harness) left(entryID string) money.Amount {
	h.t.Helper()
	got, err := h.engine.journal.(*entries.Journal).Remaining(context.Background(), "m1", entryID)
	if err != nil {
		h.t.Fatal(err)
	}
	return got
}

// FR-034, FR-007 : un règlement total est relu, puis noté après le « oui ».
func TestFullSettlementIsReadBackThenRecorded(t *testing.T) {
	h := consented(t)
	h.owing("Mariam", "45 000")
	h.expect("Mariam m'a payé", "Mariam vous a payé 45 000 francs", "C'est bien ça")
	if _, settled := h.books(); len(settled) != 0 {
		t.Fatal("règlement avant confirmation")
	}
	h.expect("oui", "C'est noté")
	entry, settled := h.books()
	if len(settled) != 1 || settled[0].Amount != 45_000 || h.left(entry.ID) != 0 {
		t.Fatalf("règlements : %+v", settled)
	}
	h.expect("j'ai gagné combien aujourd'hui ?", "environ 45 000 francs")
}

func TestPartialSettlementSaysWhatIsLeft(t *testing.T) {
	h := consented(t)
	h.owing("Mariam", "45 000")
	h.expect("Mariam m'a donné 15 000", "15 000 francs")
	h.expect("oui", "Il reste 30 000 francs à encaisser pour Mariam")
	if entry, _ := h.books(); h.left(entry.ID) != 30_000 {
		t.Fatalf("reste : %d", h.left(entry.ID))
	}
}

// FR-034 : un règlement ne dépasse jamais ce qui reste ; on propose le solde.
func TestSettlementCannotExceedWhatIsLeft(t *testing.T) {
	h := consented(t)
	h.owing("Mariam", "45 000")
	h.say("Mariam m'a payé 40 000")
	h.say("oui")
	h.expect("Mariam m'a payé 20 000", "Il ne reste que 5 000 francs", "Est-ce bien 5 000 francs")
	h.expect("oui", "C'est noté")
	if entry, _ := h.books(); h.left(entry.ID) != 0 {
		t.Fatalf("reste : %d", h.left(entry.ID))
	}
}

func TestCorrectingTheAmountOfASettlement(t *testing.T) {
	h := consented(t)
	h.owing("Mariam", "45 000")
	h.say("Mariam m'a payé 15 000")
	h.expect("non, c'est 20 000", "20 000 francs")
	h.say("oui")
	if _, settled := h.books(); len(settled) != 1 || settled[0].Amount != 20_000 {
		t.Fatalf("règlements : %+v", settled)
	}
}

func TestRefusingASettlementChangesNothing(t *testing.T) {
	h := consented(t)
	h.owing("Mariam", "45 000")
	h.say("Mariam m'a payé")
	h.expect("non", "rien noté")
	if entry, settled := h.books(); len(settled) != 0 || h.left(entry.ID) != 45_000 {
		t.Fatalf("règlements : %+v", settled)
	}
}

// NFR-002 : un message rejoué ne règle pas deux fois.
func TestReplayedConfirmationSettlesOnce(t *testing.T) {
	h := consented(t)
	h.owing("Mariam", "45 000")
	h.say("Mariam m'a payé 15 000")
	first := h.send("dup", "oui")
	if again := h.send("dup", "oui"); again != first {
		t.Fatalf("%q puis %q", first, again)
	}
	if _, settled := h.books(); len(settled) != 1 {
		t.Fatalf("règlements : %+v", settled)
	}
}

// FR-034 : plusieurs crédits pour la même personne, on demande lequel.
func TestSeveralCreditsForTheSamePersonAskWhichOne(t *testing.T) {
	h := consented(t)
	h.owing("Mariam", "45 000")
	h.owing("Mariam", "12 000")
	h.expect("Mariam m'a payé 12 000", "45 000 ou 12 000")
	h.expect("12 000", "Mariam vous a payé 12 000 francs")
	h.say("oui")
	_, settled := h.books()
	if len(settled) != 1 || settled[0].Amount != 12_000 {
		t.Fatalf("règlements : %+v", settled)
	}
}

func TestWithoutANameAndSeveralPeopleAskWho(t *testing.T) {
	h := consented(t)
	h.owing("Mariam", "45 000")
	h.owing("Koffi", "30 000")
	h.expect("on m'a payé 10 000", "Qui vous a payé ?")
	h.expect("Koffi", "Koffi vous a payé 10 000 francs")
}

// FR-007 : un règlement sans crédit correspondant n'invente rien.
func TestSettlementWithoutAnyCreditInventsNothing(t *testing.T) {
	h := consented(t)
	h.expect("Awa m'a payé 10 000", "aucun crédit noté", "vente de 10 000 francs payée comptant")
	if len(h.journal()) != 0 {
		t.Fatal("écriture avant réponse")
	}
	h.expect("oui", "C'est noté")
	if got := h.journal(); len(got) != 1 || got[0].Payment != entries.Paid || got[0].Kind != entries.Sale {
		t.Fatalf("journal : %+v", got)
	}
}

// FR-034 : payer un achat à crédit compte comme dépense au paiement.
func TestPayingASupplierSettlesThePurchase(t *testing.T) {
	h := consented(t)
	h.say("j'ai pris 40 000 de riz à crédit chez mon fournisseur")
	h.say("oui")
	h.expect("j'ai payé le fournisseur 40 000", "Vous avez payé 40 000 francs", "votre fournisseur")
	h.expect("oui", "C'est noté")
	h.expect("j'ai gagné combien aujourd'hui ?", "dépensé environ 40 000 francs de plus")
}

// Régression : sans achat à crédit ouvert, « j'ai payé … » reste une dépense ordinaire.
func TestAnOrdinaryPaymentIsStillAnExpense(t *testing.T) {
	h := consented(t)
	h.expect("j'ai payé le loyer 5 000", "Dépense", "5 000 francs")
}
