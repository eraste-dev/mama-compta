package conversation

import (
	"testing"

	"mamancompta/internal/entries"
)

// FR-004, FR-006 : « sortie de 200 000 » ne dit pas pour quoi l'argent est sorti. On le demande avant de
// relire, puis on fait confirmer : rien n'est écrit avant le « oui ».
func TestOutflowAsksTheNatureThenReadsBack(t *testing.T) {
	cases := []struct {
		said, answer string
		kind         entries.Kind
	}{
		{"sortie de 200 000", "pour la marchandise", entries.Purchase},
		{"j'ai sorti 75 000 de la caisse", "pour le commerce", entries.BusinessExpense},
		{"Décaissement de 40 000 FCFA", "pour la maison", entries.PersonalExpense},
		{"25mille sorti caisse", "pour moi", entries.PersonalExpense},
	}
	for _, c := range cases {
		h := consented(t)
		h.expect(c.said, "marchandise", "commerce", "maison")
		if len(h.journal()) != 0 {
			t.Fatalf("%q : écrit avant la réponse", c.said)
		}
		h.expect(c.answer, "C'est bien ça")
		if len(h.journal()) != 0 {
			t.Fatalf("%q : écrit avant le oui", c.said)
		}
		h.expect("oui", "noté")
		got := h.journal()
		if len(got) != 1 || got[0].Kind != c.kind {
			t.Fatalf("%q puis %q : journal = %+v ; attendu un seul %v", c.said, c.answer, got, c.kind)
		}
	}
}

// FR-004 : la nature déjà dite dans la phrase n'est pas redemandée ; une dépense « pour moi » est personnelle.
func TestOutflowWithItsNatureSaidIsReadBackDirectly(t *testing.T) {
	cases := map[string]entries.Kind{
		"Décaissement 25 000 FCFA pour l'électricité du commerce": entries.BusinessExpense,
		"sortie de 10 000 pour la marchandise":                    entries.Purchase,
		"j'ai dépensé 5 000 pour moi":                             entries.PersonalExpense,
	}
	for said, kind := range cases {
		h := consented(t)
		h.expect(said, "C'est bien ça")
		h.expect("oui", "noté")
		if got := h.journal(); len(got) != 1 || got[0].Kind != kind {
			t.Fatalf("%q : journal = %+v ; attendu un seul %v", said, got, kind)
		}
	}
}

// Une sortie sans montant n'est pas traitée ici : les règles habituelles redemandent.
func TestOutflowWithoutAmountIsNotCaught(t *testing.T) {
	if isOutflow("j'ai sorti de l'argent") {
		t.Fatal("pas de montant : ce n'est pas une sortie à relire")
	}
	if isOutflow("j'ai vendu pour 65 000") {
		t.Fatal("une vente n'est pas une sortie")
	}
}
