package compbench

import (
	"context"
	"errors"
	"testing"
	"time"
)

// fakeSubject rend une observation par texte de phrase.
type fakeSubject struct {
	answers map[string]Observed
	failOn  string
}

func (f fakeSubject) Understand(_ context.Context, text string) (Observed, error) {
	if text == f.failOn {
		return Observed{}, errors.New("réseau coupé")
	}
	return f.answers[text], nil
}

func phrase(id, text string, expect Expect) Phrase {
	return Phrase{ID: id, Group: "vente", Text: text, Expect: expect}
}

func TestJudgeRightIntentAndAmount(t *testing.T) {
	p := phrase("v1", "vendu", Expect{Intent: Sale, Amount: 3000})
	r := Judge(p, Observed{Intent: Sale, Amount: 3000})
	if !r.Understood() || r.WrongWrite || r.Repeated {
		t.Fatalf("%+v", r)
	}
}

func TestJudgeWrongAmountIsNotUnderstood(t *testing.T) {
	r := Judge(phrase("v1", "vendu", Expect{Intent: Sale, Amount: 3000}), Observed{Intent: Sale, Amount: 300})
	if r.Understood() || !r.IntentOK || r.AmountOK {
		t.Fatalf("%+v", r)
	}
}

func TestJudgeAnOperationProposedForANonOperationIsAWrongWrite(t *testing.T) {
	for _, expect := range []Expect{{Intent: None}, {Intent: Unclear}, {Intent: ResultDay}, {Intent: Owed}} {
		if r := Judge(phrase("p", "x", expect), Observed{Intent: Sale, Amount: 1000}); !r.WrongWrite {
			t.Errorf("%s : écriture à tort non vue", expect.Intent)
		}
	}
}

func TestJudgeAskingToRepeatAClearPhraseCountsAsRepetition(t *testing.T) {
	r := Judge(phrase("v1", "vendu", Expect{Intent: Sale, Amount: 3000}), Observed{Intent: Repeat})
	if !r.Repeated || r.Understood() || r.WrongWrite {
		t.Fatalf("%+v", r)
	}
}

func TestJudgeAcceptsHarmlessAnswersForNoOperation(t *testing.T) {
	for _, intent := range []string{Greeting, Repeat, Review, Other} {
		r := Judge(phrase("p", "x", Expect{Intent: None}), Observed{Intent: intent})
		if !r.IntentOK || r.Repeated {
			t.Errorf("%s : %+v", intent, r)
		}
	}
	if r := Judge(phrase("p", "x", Expect{Intent: None}), Observed{Intent: Unclear}); r.IntentOK {
		t.Fatal("une question posée pour une phrase sans opération n'est pas juste")
	}
}

func TestJudgeMonthResultAndBalanceAreInterchangeable(t *testing.T) {
	if !Judge(phrase("q", "x", Expect{Intent: Balance}), Observed{Intent: ResultMonth}).IntentOK ||
		!Judge(phrase("q", "x", Expect{Intent: ResultMonth}), Observed{Intent: Balance}).IntentOK {
		t.Fatal("sans écriture, les deux réponses sont identiques : elles ne se distinguent pas")
	}
}

func TestJudgeAcceptsAQuestionForTheNameOfACreditWithoutName(t *testing.T) {
	r := Judge(phrase("c1", "x", Expect{Intent: Sale, Amount: 20000, Credit: true}), Observed{Intent: Unclear})
	if !r.Understood() {
		t.Fatalf("%+v", r)
	}
	named := Judge(phrase("c2", "x", Expect{Intent: Sale, Amount: 20000, Credit: true, Who: "Awa"}), Observed{Intent: Unclear})
	if named.Understood() {
		t.Fatal("le nom était dit : demander « à qui ? » n'est plus juste")
	}
}

func TestRunKeepsOrderAndRecordsTechnicalFailuresApart(t *testing.T) {
	phrases := []Phrase{phrase("a", "un", Expect{Intent: Sale, Amount: 1}), phrase("b", "deux", Expect{Intent: Sale, Amount: 2})}
	subject := fakeSubject{answers: map[string]Observed{"un": {Intent: Sale, Amount: 1, Elapsed: time.Second}}, failOn: "deux"}
	results := Run(context.Background(), subject, phrases)
	if len(results) != 2 || results[0].Phrase.ID != "a" || !results[0].Understood() {
		t.Fatalf("résultats : %+v", results)
	}
	if results[1].Err == "" || results[1].Understood() {
		t.Fatalf("l'échec technique devait être noté à part : %+v", results[1])
	}
}

func TestSummarizeComputesTheMeasuresAndSkipsTechnicalFailures(t *testing.T) {
	results := []Result{
		{Phrase: phrase("a", "", Expect{Intent: Sale, Amount: 1}), IntentOK: true, AmountOK: true, Observed: Observed{Elapsed: time.Second}},
		{Phrase: phrase("b", "", Expect{Intent: Sale, Amount: 2}), IntentOK: true, Observed: Observed{Elapsed: 3 * time.Second}},
		{Phrase: phrase("c", "", Expect{Intent: None}), IntentOK: true, WrongWrite: false, Observed: Observed{Elapsed: 2 * time.Second}},
		{Phrase: phrase("d", "", Expect{Intent: None}), WrongWrite: true, Observed: Observed{Elapsed: 2 * time.Second}},
		{Phrase: phrase("e", "", Expect{Intent: Sale, Amount: 5}), Repeated: true, Observed: Observed{Elapsed: time.Second}},
		{Phrase: phrase("f", "", Expect{Intent: Sale, Amount: 5}), Err: "réseau"},
	}
	s := Summarize(results)
	if s.Total != 6 || s.Measured != 5 || s.Understood != 2 {
		t.Fatalf("comptes : %+v", s)
	}
	if s.Intent != (Ratio{3, 5}) || s.Amount != (Ratio{1, 3}) || s.WrongWrite != (Ratio{1, 2}) || s.Repeated != (Ratio{1, 3}) {
		t.Fatalf("mesures : %+v", s)
	}
	if s.P90 != 3*time.Second {
		t.Fatalf("p90 : %v", s.P90)
	}
}

func TestRatioPercentOfNothingIsZero(t *testing.T) {
	if (Ratio{}).Percent() != 0 || (Ratio{1, 4}).Percent() != 25 {
		t.Fatal("pourcentage faux")
	}
}
