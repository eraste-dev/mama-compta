package conversation

import "testing"

// FR-016 : une hésitation (« un instant ») n'est pas incomprise : on attend, et aucune personne n'est alertée.
func TestAHesitationIsNotSentToHumanReview(t *testing.T) {
	h := consented(t)
	for _, said := range []string{"Un instant", "euh...", "attendez svp", "une seconde"} {
		h.expect(said, "prenez votre temps")
	}
}

// FR-007 : une hésitation en pleine confirmation laisse l'opération en attente, le « oui » lui appartient encore.
func TestAHesitationKeepsThePendingConfirmation(t *testing.T) {
	h := consented(t)
	h.say("j'ai vendu pour 5 000 de savon")
	h.expect("un instant", "prenez votre temps")
	h.expect("oui", "noté")
	if len(h.journal()) != 1 {
		t.Fatalf("journal : %+v", h.journal())
	}
}

// FR-004 : « ma payé » peut dire « m'a payé » ou « j'ai payé » : on demande, on ne devine pas, rien n'est écrit.
func TestAnAmbiguousPaidAsksTheDirection(t *testing.T) {
	h := consented(t)
	h.expect("Mariam ma payé 5000", "qui vous a payé")
	if len(h.journal()) != 0 {
		t.Fatalf("écrit sans réponse : %+v", h.journal())
	}
}
