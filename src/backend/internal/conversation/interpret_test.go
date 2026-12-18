package conversation

import (
	"context"
	"errors"
	"testing"

	"mamancompta/internal/messages"
	"mamancompta/internal/reporting"
	"mamancompta/internal/understanding"
)

// fakeInterpreter remplace le modèle : il compte les appels et rend une réponse fixée.
type fakeInterpreter struct {
	result understanding.Interpretation
	err    error
	calls  int
}

func (f *fakeInterpreter) Interpret(context.Context, string) (understanding.Interpretation, error) {
	f.calls++
	return f.result, f.err
}

func interpreted(t *testing.T, fake *fakeInterpreter) *harness {
	h := consented(t)
	h.engine.UseInterpreter(fake)
	return h
}

func TestUnknownPhrasingIsReadBackBeforeAnyEntry(t *testing.T) {
	h := interpreted(t, &fakeInterpreter{result: understanding.Interpretation{
		Intent: understanding.Sale, Product: "poisson"}})

	h.expect("j'ai écoulé du poisson pour 2500 francs", "2 500")

	if entries := h.journal(); len(entries) != 0 {
		t.Fatalf("écriture sans confirmation : %v", entries)
	}
	h.say("oui")
	if entries := h.journal(); len(entries) != 1 || entries[0].Amount != 2500 {
		t.Fatalf("journal inattendu : %v", entries)
	}
}

// Un « oui » ou un simple bonjour n'ont pas besoin du modèle : seule une nouvelle phrase le consulte.
func TestConfirmationAndGreetingAnswerWithoutCallingTheModel(t *testing.T) {
	fake := &fakeInterpreter{result: understanding.Interpretation{Intent: understanding.Sale, AmountText: "3000 francs"}}
	h := interpreted(t, fake)

	h.say("j'ai vendu du riz à 3000 francs")
	h.say("oui")
	h.say("bonjour")

	if fake.calls != 1 {
		t.Fatalf("%d appels au modèle, un seul attendu (la phrase de vente)", fake.calls)
	}
}

func TestNothingIsSentToTheModelBeforeConsent(t *testing.T) {
	fake := &fakeInterpreter{}
	h := newHarness(t)
	h.engine.UseInterpreter(fake)

	h.say("j'ai écoulé du poisson pour 2500 francs")

	if fake.calls != 0 {
		t.Fatal("phrase envoyée au modèle sans accord")
	}
}

func TestModelFailureOrDoubtAsksToRepeat(t *testing.T) {
	for name, fake := range map[string]*fakeInterpreter{
		"panne":           {err: errors.New("indisponible")},
		"hors sujet":      {result: understanding.Interpretation{Intent: understanding.Other}},
		"valeur inconnue": {result: understanding.Interpretation{Intent: "erase"}},
	} {
		t.Run(name, func(t *testing.T) {
			interpreted(t, fake).expect("le marché était calme", messages.Repeat)
		})
	}
}

func TestInventedProductIsNotKept(t *testing.T) {
	h := interpreted(t, &fakeInterpreter{result: understanding.Interpretation{
		Intent: understanding.Sale, Product: "diamants"}})

	h.say("j'ai écoulé pour 2500 francs")
	h.say("oui")

	if label := h.journal()[0].Label; label != "" {
		t.Fatalf("libellé inventé : %q", label)
	}
}

func TestModelCanRecogniseAQuestion(t *testing.T) {
	h := interpreted(t, &fakeInterpreter{result: understanding.Interpretation{Intent: understanding.Balance}})

	h.expect("comment va mon commerce", messages.Balance(h.emptyBalance()))
}

func (h *harness) emptyBalance() reporting.Balance {
	return reporting.MonthlyBalance(reporting.Books{}, h.now)
}

// FR-028 : retirer le modèle à chaud ramène aux règles seules.
func TestRemovingTheInterpreterFallsBackToRules(t *testing.T) {
	h := consented(t)
	h.engine.UseInterpreter(&fakeInterpreter{})
	h.engine.UseInterpreter(nil)
	h.expect("blabla incompréhensible", "répéter")
}

// Le modèle peut aussi répondre « ce qu'on me doit » : le code calcule, sans rien écrire (FR-034).
func TestTheModelCanAskWhatIsOwed(t *testing.T) {
	h := interpreted(t, &fakeInterpreter{result: understanding.Interpretation{Intent: understanding.Owed}})

	h.expect("dis-moi les gens qui n'ont pas encore réglé", "Personne ne vous doit rien")

	if len(h.journal()) != 0 {
		t.Fatal("une question ne doit rien écrire")
	}
}
