package conversation

import (
	"testing"
	"time"

	"mamancompta/internal/entries"
)

func TestExpectationFollowsTheDialogue(t *testing.T) {
	h := newHarness(t)
	check := func(want Expectation) {
		t.Helper()
		if got := h.engine.Expectation("m1"); got != want {
			t.Fatalf("attente = %+v ; voulu %+v", got, want)
		}
	}
	check(Expectation{})
	h.say("bonjour")
	check(Expectation{Answer: AnswerYesNo})
	h.say("oui")
	check(Expectation{})
	h.say("j'ai vendu 75")
	check(Expectation{Answer: AnswerScale, Kind: entries.Sale, Amount: 75})
	h.say("mille")
	check(Expectation{Answer: AnswerYesNo, Kind: entries.Sale, Amount: 75_000})
	h.now = h.now.Add(time.Hour)
	check(Expectation{})
}
