package conversation

import "testing"

// FR-003 : un salut après l'accord reçoit un salut, pas « je n'ai pas compris ».
func TestGreetingAfterConsentIsUnderstood(t *testing.T) {
	h := consented(t)
	h.expect("Bonjour", "Bonjour", "aider")
	h.expect("bonsoir madame", "Bonjour")
}

// Un salut ne répond pas à une question en attente et ne la fait pas disparaître.
func TestGreetingKeepsThePendingEntry(t *testing.T) {
	h := consented(t)
	h.say("j'ai vendu pour 65 000")
	h.say("bonjour")
	h.expect("oui", "noté")
}

// FR-004 : l'unité dite reste dans le libellé.
func TestLabelKeepsTheUnit(t *testing.T) {
	cases := map[string]string{
		"j'ai vendu 3 sacs de riz à 75 000":    "3 sacs de riz",
		"j'ai acheté 2 bidons d'huile à 9 000": "2 bidons d'huile",
		"j'ai vendu du riz à 75 000":           "riz",
	}
	for text, want := range cases {
		if got := labelOf(normalize(text)); got != want {
			t.Errorf("%q → %q ; voulu %q", text, got, want)
		}
	}
}

// FR-012 : ventes, gain et reste après les dépenses personnelles.
func TestMonthlyBalance(t *testing.T) {
	h := consented(t)
	h.expect("faites-moi le bilan", "rien noté ce mois")
	for _, text := range []string{
		"j'ai vendu pour 200 000", "j'ai acheté pour 50 000", "j'ai payé 20 000 pour la maison",
	} {
		h.say(text)
		h.say("oui")
	}
	h.expect("faites-moi le bilan", "200 000", "150 000", "130 000")
}

// FR-019 : rien n'est effacé sans « oui » ; ensuite tout l'est, consentement compris.
func TestErasureNeedsConfirmation(t *testing.T) {
	h := consented(t)
	h.say("j'ai vendu pour 65 000")
	h.say("oui")
	h.expect("effacez mes données", "effacer")
	h.expect("non", "garde")
	if len(h.journal()) != 1 {
		t.Fatal("effacé sans accord")
	}
	h.say("supprimez toutes mes données")
	if got := h.engine.Expectation("m1"); got.Answer != AnswerYesNo || got.Kind != 0 {
		t.Fatalf("attente = %+v", got)
	}
	h.expect("oui", "effacées")
	if _, ok := h.engine.ConsentOf("m1"); ok || len(h.journal()) != 0 {
		t.Fatal("des données restent")
	}
	h.expect("j'ai vendu pour 1 000", "d'accord")
}

// FR-019 : une question sur l'effacement répond sans lancer l'effacement ni perdre l'opération en attente.
func TestErasureQuestionStartsNothing(t *testing.T) {
	for _, question := range []string{
		"Peut-on effacer mes données ?",
		"Est-ce que je peux supprimer mes informations ?",
		"Comment effacer mes données ?",
	} {
		h := consented(t)
		h.say("j'ai vendu pour 65 000")
		h.expect(question, "effacez mes données", "confirmer")
		// Le « oui » d'après répond à la vente, pas à un effacement.
		h.expect("oui", "noté")
		if len(h.journal()) != 1 {
			t.Fatalf("%q : la vente en attente est perdue ou effacée", question)
		}
	}
}
