package conversation

import "testing"

// FR-005, FR-007 : « non » ferme la question « mille ou francs ? » sans rien noter.
func TestRefusingTheScaleQuestionCancelsTheProposal(t *testing.T) {
	for _, refusal := range []string{"non", "annule", "non merci"} {
		h := consented(t)
		h.expect("j'ai vendu 75", "75 mille ou 75 francs ?")
		h.expect(refusal, "rien noté")
		if got := h.engine.Expectation("m1"); got != (Expectation{}) {
			t.Fatalf("%q : attente = %+v ; voulu aucune", refusal, got)
		}
		h.expect("bonjour", "Bonjour")
		if len(h.journal()) != 0 {
			t.Fatalf("%q : journal = %+v", refusal, h.journal())
		}
	}
}

func TestUnclearAnswerToTheScaleQuestionAsksAgain(t *testing.T) {
	h := consented(t)
	h.expect("j'ai vendu 75", "75 mille ou 75 francs ?")
	h.expect("peut-être", "75 mille ou 75 francs ?")
}
