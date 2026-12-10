package conversation

import (
	"context"
	"errors"
	"strconv"
	"testing"
)

// La mémoire d'une session est bornée : les plus anciennes réponses sont oubliées.
func TestOldRepliesAreForgottenBeyondTheLimit(t *testing.T) {
	h := consented(t)
	for i := 0; i < maxRepliesPerSession+10; i++ {
		h.send("id-"+strconv.Itoa(i), "bonjour")
	}
	if got := len(h.engine.sessions["m1"].replies); got > maxRepliesPerSession {
		t.Fatalf("réponses gardées : %d ; plafond %d", got, maxRepliesPerSession)
	}
}

func TestRecentRepliesStayIdempotent(t *testing.T) {
	h := consented(t)
	first := h.send("same", "j'ai vendu pour 5000")
	if again := h.send("same", "j'ai vendu pour 5000"); again != first {
		t.Fatalf("réponse rejouée : %q ; voulu %q", again, first)
	}
}

func TestTooManyMerchantsAreRefused(t *testing.T) {
	h := newHarness(t)
	for i := 0; i < maxSessions; i++ {
		msg := Message{ID: "a", MerchantID: "m" + strconv.Itoa(i), Text: "bonjour"}
		if _, err := h.engine.Handle(context.Background(), msg); err != nil {
			t.Fatal(err)
		}
	}
	_, err := h.engine.Handle(context.Background(), Message{ID: "a", MerchantID: "one-more", Text: "bonjour"})
	if !errors.Is(err, ErrTooManySessions) {
		t.Fatalf("erreur : %v", err)
	}
}
