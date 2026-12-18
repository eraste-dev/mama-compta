package understanding

import (
	"context"
	"errors"
	"testing"
)

type stub struct {
	result Interpretation
	err    error
	calls  int
}

func (s *stub) Interpret(context.Context, string) (Interpretation, error) {
	s.calls++
	return s.result, s.err
}

// FR-043 : le premier fournisseur sert ; le suivant n'est pas appelé tant que le premier répond.
func TestTheFirstProviderIsUsedAlone(t *testing.T) {
	first, second := &stub{result: Interpretation{Intent: Sale}}, &stub{}

	found, err := Fallback(first, second).Interpret(context.Background(), "x")

	if err != nil || found.Intent != Sale || second.calls != 0 {
		t.Fatalf("%+v %v appels du second : %d", found, err, second.calls)
	}
}

// FR-043 : le suivant prend le relais si le premier échoue.
func TestTheNextProviderTakesOverOnFailure(t *testing.T) {
	first, second := &stub{err: errors.New("hors service")}, &stub{result: Interpretation{Intent: Purchase}}

	found, err := Fallback(first, second).Interpret(context.Background(), "x")

	if err != nil || found.Intent != Purchase || first.calls != 1 {
		t.Fatalf("%+v %v", found, err)
	}
}

func TestAllFailuresAreReported(t *testing.T) {
	_, err := Fallback(&stub{err: errors.New("a")}, &stub{err: errors.New("b")}).Interpret(context.Background(), "x")

	if err == nil {
		t.Fatal("une erreur était attendue")
	}
}

func TestAnEmptyListGivesNoInterpreter(t *testing.T) {
	if Fallback() != nil {
		t.Fatal("une liste vide ne doit rien retourner")
	}
}

// Une demande annulée ne passe pas au suivant : on ne multiplie pas les appels.
func TestACancelledRequestDoesNotTryTheNext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	first, second := &stub{err: context.Canceled}, &stub{}

	_, _ = Fallback(first, second).Interpret(ctx, "x")

	if second.calls != 0 {
		t.Fatal("le suivant a été appelé après annulation")
	}
}
