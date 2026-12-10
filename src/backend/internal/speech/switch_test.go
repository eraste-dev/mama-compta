package speech

import (
	"context"
	"errors"
	"testing"
)

type fixed string

func (f fixed) Transcribe(context.Context, Audio) (string, error) { return string(f), nil }

// FR-028 : on change de fournisseur sans redémarrer.
func TestSwitchDelegatesToTheCurrentTranscriber(t *testing.T) {
	var s Switch
	s.Set(fixed("un"))
	if got, _ := s.Transcribe(context.Background(), Audio{}); got != "un" {
		t.Fatalf("%q", got)
	}
	s.Set(fixed("deux"))
	if got, _ := s.Transcribe(context.Background(), Audio{}); got != "deux" {
		t.Fatalf("%q", got)
	}
}

func TestSwitchWithoutTranscriberIsDisabled(t *testing.T) {
	var s Switch
	if _, err := s.Transcribe(context.Background(), Audio{}); !errors.Is(err, ErrDisabled) {
		t.Fatalf("%v", err)
	}
	s.Set(fixed("x"))
	s.Set(nil)
	if _, err := s.Transcribe(context.Background(), Audio{}); !errors.Is(err, ErrDisabled) {
		t.Fatalf("%v", err)
	}
}
