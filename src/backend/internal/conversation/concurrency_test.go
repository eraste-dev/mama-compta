package conversation

import (
	"context"
	"testing"
	"time"

	"mamancompta/internal/understanding"
)

// blockingInterpreter reste bloqué dans l'appel au modèle jusqu'à ce qu'on le libère.
type blockingInterpreter struct {
	entered chan struct{}
	release chan struct{}
}

func (b *blockingInterpreter) Interpret(context.Context, string) (understanding.Interpretation, error) {
	close(b.entered)
	<-b.release
	return understanding.Interpretation{Intent: understanding.Sale, Product: "poisson"}, nil
}

// NFR (performance) : l'appel lent au modèle d'une commerçante ne doit pas faire attendre les autres.
func TestASlowModelCallDoesNotBlockAnotherMerchant(t *testing.T) {
	h := consented(t)
	slow := &blockingInterpreter{entered: make(chan struct{}), release: make(chan struct{})}
	h.engine.UseInterpreter(slow)
	done := make(chan struct{})
	go func() {
		defer close(done)
		_, _ = h.engine.Handle(context.Background(),
			Message{ID: "slow-1", MerchantID: "m1", Text: "j'ai écoulé du poisson pour 2500 francs"})
	}()
	<-slow.entered

	other := make(chan error, 1)
	go func() {
		_, err := h.engine.Handle(context.Background(), Message{ID: "fast-1", MerchantID: "m2", Text: "bonjour"})
		other <- err
	}()

	select {
	case err := <-other:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("m2 attend la réponse du modèle de m1")
	}
	close(slow.release)
	<-done
}

// Une même commerçante reste servie message par message : l'état d'une confirmation ne se croise pas.
func TestTheSameMerchantIsStillServedOneMessageAtATime(t *testing.T) {
	h := consented(t)
	slow := &blockingInterpreter{entered: make(chan struct{}), release: make(chan struct{})}
	h.engine.UseInterpreter(slow)
	go func() {
		_, _ = h.engine.Handle(context.Background(),
			Message{ID: "slow-1", MerchantID: "m1", Text: "j'ai écoulé du poisson pour 2500 francs"})
	}()
	<-slow.entered

	second := make(chan struct{})
	go func() {
		_, _ = h.engine.Handle(context.Background(), Message{ID: "next-1", MerchantID: "m1", Text: "bonjour"})
		close(second)
	}()

	select {
	case <-second:
		t.Fatal("deux messages de la même commerçante se sont croisés")
	case <-time.After(200 * time.Millisecond):
	}
	close(slow.release)
	<-second
}
