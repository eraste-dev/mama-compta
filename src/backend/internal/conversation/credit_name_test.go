package conversation

import (
	"testing"
	"time"

	"mamancompta/internal/entries"
)

// FR-034 : le nom manquant est demandé une seule fois, puis relu.
func TestMissingNameIsAskedOnceThenReadBack(t *testing.T) {
	h := consented(t)
	h.expect("j'ai vendu 20 000 à crédit", "À qui avez-vous vendu à crédit ?")
	if len(h.journal()) != 0 {
		t.Fatal("écriture avant réponse")
	}
	h.expect("un client du marché", "Vente à crédit de 20 000 francs", ", pour un client du marché", "C'est bien ça")
	h.say("oui")
	if got := h.journal(); len(got) != 1 || got[0].Counterparty != "un client du marché" {
		t.Fatalf("journal : %+v", got)
	}
}

func TestMissingSupplierIsAskedForAPurchase(t *testing.T) {
	h := consented(t)
	h.expect("j'ai pris 40 000 de riz à crédit", "Chez qui avez-vous pris à crédit ?")
	h.expect("mon fournisseur", "Achat à crédit de 40 000 francs", ", chez votre fournisseur")
}

// Le nom reste facultatif : on peut ne pas le donner.
func TestTheNameCanBeSkipped(t *testing.T) {
	for _, answer := range []string{"personne", "non", "pas de nom"} {
		h := consented(t)
		h.say("j'ai vendu 20 000 à crédit")
		reply := h.say(answer)
		if want := "Vente à crédit de 20 000 francs. C'est bien ça"; !contains(reply, want) {
			t.Fatalf("%q → %q ; attendu %q", answer, reply, want)
		}
	}
}

// Une phrase sans montant : le nom d'abord, puis le montant, jamais deux fois la même question.
func TestNameThenMissingAmount(t *testing.T) {
	h := consented(t)
	h.expect("j'ai vendu à crédit", "À qui")
	h.expect("Mariam", "Quel est le montant")
	h.expect("45 000", "Vente à crédit de 45 000 francs", ", pour Mariam")
}

// FR-034, FR-008 : annuler le dernier règlement rétablit le reste à encaisser.
func TestCancellingTheLastSettlementRestoresTheRemainder(t *testing.T) {
	h := consented(t)
	h.owing("Mariam", "45 000")
	h.now = h.now.Add(time.Minute)
	h.say("Mariam m'a payé 15 000")
	h.say("oui")
	h.expect("annulez le dernier", "annuler le règlement de 15 000 francs", "pour Mariam")
	h.expect("oui", "C'est annulé")
	entry, settled := h.books()
	if len(settled) != 0 || h.left(entry.ID) != 45_000 {
		t.Fatalf("règlements : %+v, reste %d", settled, h.left(entry.ID))
	}
}

func TestRefusingToCancelASettlementKeepsIt(t *testing.T) {
	h := consented(t)
	h.owing("Mariam", "45 000")
	h.now = h.now.Add(time.Minute)
	h.say("Mariam m'a payé 15 000")
	h.say("oui")
	h.say("annulez le dernier")
	h.expect("non", "rien noté")
	if _, settled := h.books(); len(settled) != 1 {
		t.Fatalf("règlements : %+v", settled)
	}
}

// Le dernier noté est une vente : l'annulation vise la vente, comme avant.
func TestCancelTargetsTheLatestThingNoted(t *testing.T) {
	h := consented(t)
	h.owing("Mariam", "45 000")
	h.now = h.now.Add(time.Minute)
	h.say("Mariam m'a payé 15 000")
	h.say("oui")
	h.now = h.now.Add(time.Minute)
	h.say("j'ai vendu pour 5 000 de riz")
	h.say("oui")
	h.expect("annulez le dernier", "5 000 francs")
	h.say("oui")
	if _, settled := h.books(); len(settled) != 1 {
		t.Fatalf("règlements : %+v", settled)
	}
	if got := h.journal(); got[len(got)-1].Kind != entries.Sale {
		t.Fatalf("journal : %+v", got)
	}
}
