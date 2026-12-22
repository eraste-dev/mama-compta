package conversation

import (
	"context"
	"strings"
	"testing"
	"time"
)

// fakeConsents garde les accords en mémoire, comme le ferait la base.
type fakeConsents struct{ saved map[string]Consent }

func newFakeConsents() *fakeConsents { return &fakeConsents{saved: map[string]Consent{}} }

func (f *fakeConsents) Find(_ context.Context, merchantID string) (Consent, bool, error) {
	c, ok := f.saved[merchantID]
	return c, ok, nil
}

func (f *fakeConsents) Save(_ context.Context, merchantID string, c Consent) error {
	f.saved[merchantID] = c
	return nil
}

func (f *fakeConsents) Erase(_ context.Context, merchantID string) error {
	delete(f.saved, merchantID)
	return nil
}

// restarted simule un redémarrage : un nouveau moteur, le même journal et les mêmes accords.
func restarted(h *harness, consents Consents) *harness {
	engine := NewEngine(h.engine.journal, func() time.Time { return h.now })
	engine.UseConsents(consents)
	return &harness{t: h.t, engine: engine, now: h.now}
}

// FR-018 : l'accord survit au redémarrage, la commerçante ne redit pas « oui, je suis d'accord ».
func TestConsentSurvivesARestart(t *testing.T) {
	consents := newFakeConsents()
	first := newHarness(t)
	first.engine.UseConsents(consents)
	first.say("bonjour")
	first.say("oui, je suis d'accord")

	second := restarted(first, consents)
	reply := second.say("j'ai vendu du riz à 3000 francs")

	if !strings.Contains(reply, "3 000") {
		t.Fatalf("l'accord a été redemandé : %q", reply)
	}
}

// FR-019 : l'effacement retire aussi l'accord conservé.
func TestErasureAlsoRemovesTheStoredConsent(t *testing.T) {
	consents := newFakeConsents()
	h := newHarness(t)
	h.engine.UseConsents(consents)
	h.say("bonjour")
	h.say("oui, je suis d'accord")
	h.say("effacez mes données")
	h.say("oui")

	if len(consents.saved) != 0 {
		t.Fatalf("accord resté : %+v", consents.saved)
	}
}
