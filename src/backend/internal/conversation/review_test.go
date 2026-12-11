package conversation

import (
	"context"
	"errors"
	"strconv"
	"testing"

	"mamancompta/internal/messages"
	"mamancompta/internal/review"
)

type fakeReviewer struct {
	got []review.Submission
	err error
}

func (f *fakeReviewer) Submit(_ context.Context, s review.Submission) (review.Item, error) {
	if f.err != nil {
		return review.Item{}, f.err
	}
	f.got = append(f.got, s)
	return review.Item{}, nil
}

func reviewed(t *testing.T) (*harness, *fakeReviewer) {
	h := consented(t)
	reviewer := &fakeReviewer{}
	h.engine.UseReviewer(reviewer)
	return h, reviewer
}

func (h *harness) sayDoubtful(text string) string {
	h.t.Helper()
	h.sent++
	reply, err := h.engine.Handle(context.Background(),
		Message{ID: "msg-" + strconv.Itoa(h.sent), MerchantID: "m1", Text: text, Doubtful: true})
	if err != nil {
		h.t.Fatal(err)
	}
	return reply
}

// FR-016 : une transcription douteuse part en revue, rien n'est écrit.
func TestDoubtfulVoiceGoesToReview(t *testing.T) {
	h, reviewer := reviewed(t)

	reply := h.sayDoubtful("j'ai vendu du riz pour cinq mil")

	if reply != messages.HumanReview {
		t.Fatalf("réponse : %q", reply)
	}
	if len(reviewer.got) != 1 || reviewer.got[0].Reason != review.LowConfidence ||
		reviewer.got[0].Text != "j'ai vendu du riz pour cinq mil" || reviewer.got[0].MerchantID != "m1" {
		t.Fatalf("envoyé : %+v", reviewer.got)
	}
	if len(h.journal()) != 0 {
		t.Fatal("aucune écriture sans confirmation")
	}
}

// FR-016 : deux « répétez » de suite rattrapent les phrases inventées avec assurance.
func TestTwoRepeatsInARowGoToReview(t *testing.T) {
	h, reviewer := reviewed(t)

	h.expect("il fait chaud", "répéter")
	reply := h.say("le marché est loin")

	if reply != messages.HumanReview || len(reviewer.got) != 1 ||
		reviewer.got[0].Reason != review.UnclearTwice || reviewer.got[0].Text != "le marché est loin" {
		t.Fatalf("%q %+v", reply, reviewer.got)
	}
	h.expect("il fait chaud", "répéter") // le compteur est reparti de zéro
}

func TestUnderstoodMessageResetsTheRepeatCount(t *testing.T) {
	h, reviewer := reviewed(t)

	h.expect("il fait chaud", "répéter")
	h.expect("j'ai vendu du riz pour 500 francs", "500")
	h.expect("non", "rien noté")
	h.expect("il pleut", "répéter")

	if len(reviewer.got) != 0 {
		t.Fatalf("rien à vérifier : %+v", reviewer.got)
	}
}

// FR-007 : un « oui » douteux ne confirme jamais, la proposition reste en attente.
func TestDoubtfulYesDoesNotConfirm(t *testing.T) {
	h, reviewer := reviewed(t)
	h.expect("j'ai vendu du riz pour 500 francs", "500")

	h.sayDoubtful("oui")

	if len(h.journal()) != 0 || len(reviewer.got) != 1 {
		t.Fatalf("écritures=%d revues=%d", len(h.journal()), len(reviewer.got))
	}
	h.expect("oui", "noté")
	if len(h.journal()) != 1 {
		t.Fatal("le vrai « oui » confirme")
	}
}

// NFR-002 : si la file est indisponible, la commerçante a quand même une réponse.
func TestReviewFailureStillAnswers(t *testing.T) {
	h, reviewer := reviewed(t)
	reviewer.err = errors.New("disque plein")

	reply := h.sayDoubtful("texte")

	if reply != messages.ReviewFailed {
		t.Fatalf("réponse : %q", reply)
	}
	if len(h.journal()) != 0 {
		t.Fatal("aucune écriture")
	}
}

func TestWithoutReviewerADoubtfulVoiceAsksToRepeat(t *testing.T) {
	h := consented(t)

	if reply := h.sayDoubtful("texte"); reply != messages.Repeat {
		t.Fatalf("réponse : %q", reply)
	}
}

// FR-018 : avant le consentement, rien n'est gardé, même pas en revue.
func TestDoubtfulVoiceBeforeConsentIsNotQueued(t *testing.T) {
	h := newHarness(t)
	reviewer := &fakeReviewer{}
	h.engine.UseReviewer(reviewer)

	if reply := h.sayDoubtful("oui"); reply != messages.Repeat || len(reviewer.got) != 0 {
		t.Fatalf("%q %+v", reply, reviewer.got)
	}
}

func TestSameDoubtfulMessageIsQueuedOnce(t *testing.T) {
	h, reviewer := reviewed(t)
	msg := Message{ID: "same", MerchantID: "m1", Text: "texte", Doubtful: true}

	for range 2 {
		if _, err := h.engine.Handle(context.Background(), msg); err != nil {
			t.Fatal(err)
		}
	}

	if len(reviewer.got) != 1 {
		t.Fatalf("envois : %d", len(reviewer.got))
	}
}
