package speech

import (
	"context"
	"errors"
	"testing"
)

type stub struct {
	text  string
	err   error
	calls int
}

func (s *stub) Transcribe(context.Context, Audio) (Transcript, error) {
	s.calls++
	return Transcript{Text: s.text}, s.err
}

func TestTheNextTranscriberTakesOverOnFailure(t *testing.T) {
	first, second := &stub{err: errors.New("hors service")}, &stub{text: "bonjour"}

	heard, err := Fallback(first, second).Transcribe(context.Background(), Audio{})

	if err != nil || heard.Text != "bonjour" {
		t.Fatalf("%+v %v", heard, err)
	}
}

func TestTheFirstTranscriberIsUsedAlone(t *testing.T) {
	first, second := &stub{text: "oui"}, &stub{}

	_, _ = Fallback(first, second).Transcribe(context.Background(), Audio{})

	if second.calls != 0 {
		t.Fatal("le suivant n'aurait pas dû être appelé")
	}
}

func TestAnEmptyListGivesNoTranscriber(t *testing.T) {
	if Fallback() != nil {
		t.Fatal("une liste vide ne doit rien retourner")
	}
}
