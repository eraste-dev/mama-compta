package conversation

import (
	"context"
	"strconv"
	"strings"
	"testing"
	"time"

	"mamancompta/internal/entries"
)

type harness struct {
	t      *testing.T
	engine *Engine
	now    time.Time
	sent   int
}

func newHarness(t *testing.T) *harness {
	h := &harness{t: t, now: time.Date(2026, 12, 10, 8, 0, 0, 0, time.UTC)}
	next := 0
	sources := entries.Sources{
		Now:   func() time.Time { return h.now },
		NewID: func() string { next++; return strconv.Itoa(next) },
	}
	h.engine = NewEngine(entries.NewJournal(entries.NewMemoryRepository(), sources), sources.Now)
	return h
}

func consented(t *testing.T) *harness {
	h := newHarness(t)
	h.say("bonjour")
	h.say("oui, je suis d'accord")
	return h
}

func (h *harness) send(id, text string) string {
	h.t.Helper()
	reply, err := h.engine.Handle(context.Background(), Message{ID: id, MerchantID: "m1", Text: text})
	if err != nil {
		h.t.Fatal(err)
	}
	return reply
}

func (h *harness) say(text string) string {
	h.sent++
	return h.send("msg-"+strconv.Itoa(h.sent), text)
}

func (h *harness) expect(text string, fragments ...string) {
	h.t.Helper()
	reply := h.say(text)
	for _, fragment := range fragments {
		if !strings.Contains(reply, fragment) {
			h.t.Fatalf("%q → %q ; attendu %q", text, reply, fragment)
		}
	}
}

func (h *harness) journal() []entries.Entry {
	h.t.Helper()
	list, err := h.engine.Journal(context.Background(), "m1")
	if err != nil {
		h.t.Fatal(err)
	}
	return list
}

// FR-018 : pas de consentement, pas de traitement.
func TestNothingIsProcessedWithoutConsent(t *testing.T) {
	h := newHarness(t)
	h.expect("j'ai vendu 3 sacs de riz à 75 000", "d'accord")
	h.expect("non", "rien noté")
	h.expect("oui", "d'accord")
	if len(h.journal()) != 0 {
		t.Fatal("écriture sans consentement")
	}
}

func TestConsentIsTraced(t *testing.T) {
	h := consented(t)
	consent, ok := h.engine.ConsentOf("m1")
	if !ok || consent.TextVersion == "" || consent.MessageID != "msg-2" || consent.At.IsZero() {
		t.Fatalf("consentement : %+v", consent)
	}
}

// FR-006, FR-007, FR-009.
func TestSaleIsRecordedOnlyAfterYes(t *testing.T) {
	h := consented(t)
	h.expect("j'ai vendu 3 sacs de riz à 75 000", "Vente", "75 000 francs")
	if len(h.journal()) != 0 {
		t.Fatal("écriture avant confirmation")
	}
	h.expect("oui", "C'est noté")
	got := h.journal()
	if len(got) != 1 || got[0].Amount != 75_000 || got[0].Label != "3 sacs de riz" || got[0].Kind != entries.Sale {
		t.Fatalf("journal : %+v", got)
	}
}

func TestSameMessageTwiceHasOneEffect(t *testing.T) {
	h := consented(t)
	h.say("j'ai vendu pour 65 000 de poisson")
	first := h.send("dup", "oui")
	if again := h.send("dup", "oui"); again != first || len(h.journal()) != 1 {
		t.Fatalf("doublon : %q puis %q", first, again)
	}
}

func TestCorrectionRefusalAndExpiry(t *testing.T) {
	h := consented(t)
	h.say("j'ai vendu 3 sacs de riz à 75 000")
	h.expect("non, c'est 57 000", "57 000 francs")
	h.expect("non", "rien noté")
	h.say("j'ai acheté du riz à 20 000")
	h.now = h.now.Add(time.Hour)
	h.expect("oui", "répéter")
	if len(h.journal()) != 0 {
		t.Fatalf("journal : %+v", h.journal())
	}
}

// FR-005.
func TestAmbiguousAmountIsClarified(t *testing.T) {
	for answer, want := range map[string]string{"mille": "75 000 francs", "75 francs": "75 francs"} {
		h := consented(t)
		h.expect("j'ai vendu 75", "75 mille ou 75 francs ?")
		h.expect(answer, want)
	}
}

func TestNewOperationReplacesThePendingOne(t *testing.T) {
	h := consented(t)
	h.say("j'ai vendu du riz à 75 000")
	h.expect("j'ai acheté du poisson à 20 000", "Achat", "20 000")
	h.say("oui")
	if got := h.journal(); len(got) != 1 || got[0].Kind != entries.Purchase {
		t.Fatalf("journal : %+v", got)
	}
}

// FR-011, NFR-015.
func TestResultQuestion(t *testing.T) {
	h := consented(t)
	h.expect("j'ai gagné combien aujourd'hui ?", "rien noté")
	for _, text := range []string{"j'ai vendu pour 65 000 de riz", "oui", "j'ai acheté pour 40 000 de riz", "oui"} {
		h.say(text)
	}
	h.expect("j'ai gagné combien aujourd'hui ?", "environ 25 000 francs")
	h.expect("et cette semaine, mon bénéfice ?", "cette semaine")
}

// FR-008 : annuler la dernière écriture demande aussi une confirmation.
func TestCancelLastEntry(t *testing.T) {
	h := consented(t)
	h.expect("annulez la dernière", "rien à annuler")
	h.say("j'ai vendu pour 65 000 de riz")
	h.say("oui")
	h.expect("annulez la dernière", "annuler", "65 000")
	if len(h.journal()) != 1 {
		t.Fatal("annulée sans confirmation")
	}
	h.expect("oui", "annulé")
	if len(h.journal()) != 0 {
		t.Fatalf("journal : %+v", h.journal())
	}
}

func TestUnknownMessageAsksToRepeat(t *testing.T) {
	h := consented(t)
	h.expect("il fait chaud", "répéter")
	h.expect("j'ai vendu du riz", "Quel est le montant") // opération comprise : on demande le montant
}
