package conversation

import "testing"

// FR-009 : « c'est quoi ma dernière opération ? » reçoit une réponse du journal, jamais de l'assistant,
// et ne touche pas à l'opération en attente.
func TestJournalQuestionsAreAnsweredFromTheJournal(t *testing.T) {
	talker := &fakeAssistant{answer: "Je ne peux pas voir vos comptes."}
	h := talking(t, talker)
	h.expect("qu'est-ce qui est déjà enregistré ?", "rien noté")
	h.say("j'ai vendu pour 5 000 de savon")
	h.say("oui")
	h.expect("c'est quoi ma dernière opération ?", "vente de 5 000 francs")
	if len(talker.asked) != 0 {
		t.Fatalf("l'assistant a été interrogé : %v", talker.asked)
	}
}

// Une question sur le journal posée pendant une confirmation n'écrit rien et laisse le « oui » à l'opération.
func TestJournalQuestionKeepsThePendingConfirmation(t *testing.T) {
	h := consented(t)
	h.say("j'ai vendu pour 5 000 de savon")
	h.expect("quelle est ma dernière opération ?", "rien noté")
	h.expect("oui", "noté")
	if len(h.journal()) != 1 {
		t.Fatalf("journal : %+v", h.journal())
	}
}

// Une phrase qui dit un montant est une opération, pas une question sur le journal.
func TestAStatementWithAnAmountIsNotAJournalQuestion(t *testing.T) {
	if asksJournal("j'ai déjà noté 5 000 de riz") {
		t.Fatal("un montant dit : ce n'est pas une question")
	}
}
